package handleLLM

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
	"github.com/sirupsen/logrus"
	"regexp"
	"strings"
	"sync"
	"time"
	"voice-agent-6/appContext"
	"voice-agent-6/handler/handleAudio"
)

type LLMHandler struct {
	Client         *openai.Client
	SystemMsg      string
	Mutex          sync.Mutex
	Ctx            context.Context
	Messages       []openai.ChatCompletionMessage
	CollectionName string
	HangupChan     chan struct{}
	InterruptCh    chan struct{}
}

type ToolCallState struct {
	FunctionName string
	Arguments    string
}

func (h *LLMHandler) HandleLLM(appCtx *appContext.AppContext, model, text string,
	ttsCallback func(segment string, playID string, autoHangup bool, endOfStream bool) error,
	communicationCallback func(segment, messageId, weather string) error) (string, error) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()
	var log = appCtx.Log

	//var newText string = text
	//if h.CollectionName != "" {
	//	var err error
	//	newText, err = knowledge.RunRAG(appCtx, h.CollectionName, h.SystemMsg, text, 5)
	//	if err != nil {
	//		log.Info("RAG失败: %v", err)
	//	}
	//}

	//Append 新的用户消息（类型安全）
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: safeToString(text),
	})

	//清理非法历史 message 类型（只保留 string 内容）
	validMessages := make([]openai.ChatCompletionMessage, 0, len(h.Messages))
	for i, msg := range h.Messages {
		str, ok := any(msg.Content).(string)
		if !ok {
			log.WithFields(logrus.Fields{
				"index": i,
				"role":  msg.Role,
				"type":  fmt.Sprintf("%T", msg.Content),
			}).Warn("Cleaning invalid message.content — not string")
			// 跳过该条
			continue
		}
		if str == "" {
			continue
		}
		validMessages = append(validMessages, msg)
	}
	h.Messages = validMessages

	//控制 message 长度，最多保留 N 条
	const maxMessages = 100
	if len(h.Messages) > maxMessages {
		h.Messages = h.Messages[len(h.Messages)-maxMessages:]
	}

	hangupFunction := openai.FunctionDefinition{
		Name:        "hangup",
		Description: "End the conversation and hang up the call",
		Parameters: json.RawMessage(`{
		"type": "object",
		"properties": {
			"reason": {
				"type": "string",
				"description": "Reason for hanging up the call"
			}
		},
		"required": []
	}`),
	}

	checkWeatherFunction := openai.FunctionDefinition{
		Name:        "checkWeather",
		Description: "获取某个城市当前的天气信息，例如温度、湿度、天气状况等。",
		Parameters: json.RawMessage(`{
		"type": "object",
		"properties": {
			"city": {
				"type": "string",
				"description": "要查询天气的城市名称，例如：杭州;如果我说查询杭州市余杭区的天气，就给我返回余杭区的名字,多个地名在一起返回以最小行政单位为主返回"
			}
		},
		"required": ["city"]
	}`),
	}

	request := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    h.Messages,
		Temperature: 0.7,
		Stream:      true,
		Tools: []openai.Tool{
			{
				Type:     openai.ToolTypeFunction,
				Function: &hangupFunction,
			},
			{
				Type:     openai.ToolTypeFunction,
				Function: &checkWeatherFunction,
			},
		},
		ToolChoice: "auto",
	}

	playID := fmt.Sprintf("llm-%s", uuid.New().String())
	log.WithField("playID", playID).Info("Starting LLM stream with playID")

	stream, err := h.Client.CreateChatCompletionStream(h.Ctx, request)
	if err != nil {
		return "", fmt.Errorf("error creating chat completion stream: %w", err)
	}
	defer stream.Close()

	// buffer
	var buffer string
	fullResponse := ""
	//自动挂断
	var shouldHangup bool
	//用于标注每次消息的唯一id
	var messageId string
	messageId = fmt.Sprintf("message-id:%s", uuid.New().String())
	//给前端传一个天气提示
	var weatherCallback string = ""
	// 流式分解依据
	punctuationRegex := regexp.MustCompile(`([!?。！？])\s*`)

	// Process the stream of responses
	toolCallStates := map[string]*ToolCallState{}
	var processStream func(stream *openai.ChatCompletionStream) error
	processStream = func(stream *openai.ChatCompletionStream) error {
		var callId string
		for {
			response, err := stream.Recv()
			if err != nil {
				if err.Error() == "EOF" {
					// Stream closed normally
					break
				}
				return fmt.Errorf("error receiving from stream: %w", err)
			}

			// Check for function calls (hangup)
			if len(response.Choices) > 0 && len(response.Choices[0].Delta.ToolCalls) > 0 {
				for _, toolCall := range response.Choices[0].Delta.ToolCalls {
					if toolCall.ID != "" {
						callId = toolCall.ID
					}
					if _, ok := toolCallStates[callId]; !ok {
						toolCallStates[callId] = &ToolCallState{}
					}
					state := toolCallStates[callId]

					//立即处理hangup，无需等待参数完整
					if toolCall.Function.Name == "hangup" {
						log.Info("LLM requested hangup")
						h.Messages = append(h.Messages, openai.ChatCompletionMessage{
							Role:      openai.ChatMessageRoleAssistant,
							ToolCalls: []openai.ToolCall{toolCall},
						})
						shouldHangup = true
						continue
					}

					if toolCall.Function.Name != "" {
						state.FunctionName = toolCall.Function.Name
					}

					if toolCall.Function.Arguments != "" {
						state.Arguments += toolCall.Function.Arguments
					}

					if state.FunctionName != "" && json.Valid([]byte(state.Arguments)) {

						h.Messages = append(h.Messages, openai.ChatCompletionMessage{
							Role:    openai.ChatMessageRoleAssistant,
							Content: "",
							ToolCalls: []openai.ToolCall{{
								ID:   callId,
								Type: "function",
								Function: openai.FunctionCall{
									Name:      state.FunctionName,
									Arguments: state.Arguments,
								},
							}},
						})

						switch state.FunctionName {
						case "checkWeather":
							log.Info("LLM requested checkWeather")
							var args struct {
								City string `json:"city"`
							}
							err := json.Unmarshal([]byte(state.Arguments), &args)
							if err != nil {
								return fmt.Errorf("error parsing arguments for checkWeather: %w", err)
							}

							resultChan := make(chan string)
							errChan := make(chan error)
							go callWeatherApi(args.City, &resultChan, &errChan)
							path := "./handler/handleAudio/weatherAudio.wav"
							audio := handleAudio.PlayAudio(path)
							log.Info("开始播放音频：渔舟唱晚")
							timeout := time.After(8 * time.Second)
							time.Sleep(2 * time.Second)
							select {
							case weather := <-resultChan:
								var body WeatherResponse
								err := json.Unmarshal([]byte(weather), &body)
								if err != nil {
									log.Info("解析天气接口响应失败: %w", err)
									weather = "解析天气出错"
								}
								weatherCallback = body.Weather
								newStream, err := h.callLLMWithToolResult(callId, "checkWeather", args.City, "今天天气"+weather, model)
								if err != nil {
									return fmt.Errorf("error calling LLM with tool result: %w", err)
								}
								audio.Uninit()
								return processStream(newStream)
							case err := <-errChan:
								audio.Uninit()
								return fmt.Errorf("天气查询失败：%v", err)
							case <-timeout:
								log.Info("查询超时")
								audio.Uninit()
								return fmt.Errorf("查询超时")
							}

						}
					}
				}
			}

			// Process content if available
			if len(response.Choices) > 0 && response.Choices[0].Delta.Content != "" {
				content := response.Choices[0].Delta.Content
				buffer += content
				fullResponse += content

				// Check for punctuation in the buffer
				matches := punctuationRegex.FindAllStringSubmatchIndex(buffer, -1)
				if len(matches) > 0 {
					lastIdx := 0
					for _, match := range matches {
						// Extract the segment up to and including the punctuation
						segment := buffer[lastIdx:match[1]]
						if segment != "" {
							// Send this segment to TTS with the same playId
							if err := ttsCallback(segment, playID, false, false); err != nil {
								log.WithError(err).Error("Failed to send TTS segment")
							}
							//推送文本到前端
							if err := communicationCallback(segment, messageId, weatherCallback); err != nil {
								log.WithError(err).Error("Failed to send front segment")
							}

						}
						lastIdx = match[1]
					}
					// Keep the remainder in the buffer
					if lastIdx < len(buffer) {
						buffer = buffer[lastIdx:]
					} else {
						buffer = ""
					}
				}
			}
		}
		return nil
	}

	err = processStream(stream)
	if err != nil {
		return "", nil
	}

	if err := ttsCallback(buffer, playID, shouldHangup, true); err != nil {
		log.WithError(err).Error("Failed to send final TTS segment")
	}

	if err := communicationCallback(buffer, messageId, weatherCallback); err != nil {
		log.WithError(err).Error("Failed ti send final front segment")
	}

	// Add assistant's complete response to conversation history
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleAssistant,
		Content: fullResponse,
	})

	//清除该轮调用的tools缓存记录
	var newMessages []openai.ChatCompletionMessage
	for _, msg := range h.Messages {
		if msg.Role != openai.ChatMessageRoleTool && msg.ToolCalls == nil {
			newMessages = append(newMessages, msg)
		}
	}
	h.Messages = newMessages

	log.WithFields(logrus.Fields{
		"responseLength": len(fullResponse),
	}).Info("LLM stream completed")

	return fullResponse, nil
}

// 处理Tools触发函数的方法
func (h *LLMHandler) callLLMWithToolResult(toolCallID, toolName, toolArgsJSON string, toolOutput, model string) (*openai.ChatCompletionStream, error) {
	// 把工具响应加进上下文
	toolMessage := openai.ChatCompletionMessage{
		Role:       openai.ChatMessageRoleTool,
		ToolCallID: toolCallID,
		Name:       toolName,
		Content:    toolOutput,
	}
	h.Messages = append(h.Messages, toolMessage)

	resp, err := h.Client.CreateChatCompletionStream(h.Ctx, openai.ChatCompletionRequest{
		Model:       model,
		Messages:    h.Messages,
		Temperature: 0.7,
		Stream:      true,
	})
	if err != nil {
		return nil, fmt.Errorf("LLM second call error: %w", err)
	}
	return resp, nil
}

// 生成文本标题
func (h *LLMHandler) GenerateTitleFromDialog(model string) (string, error) {
	systemPrompt := `你是一个智能对话标题助手，请根据以下多轮对话内容，提炼出一个能准确概括核心内容的中文标题：
					- 标题必须简洁明了（最多12个汉字）。
					- 不要加引号，不要加标点。
					- 不要直接重复用户的话。
					- 要准确反映对话的主要意图或主题。
					- 可以使用话题、问题、结论、目标等角度。
					现在请为下面的对话生成一个标题：`

	// 构造 prompt：将最近对话压缩并作为 user 消息
	var dialog string
	for _, msg := range h.Messages {
		role := "user"
		if msg.Role == openai.ChatMessageRoleAssistant {
			role = "assistant"
		}
		dialog += fmt.Sprintf("发言方%s：%s\n", role, msg.Content)
	}

	request := openai.ChatCompletionRequest{
		Model: model, // 或你当前用的模型
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: dialog},
		},
		Temperature: 0.7,
		Stream:      false,
	}

	resp, err := h.Client.CreateChatCompletion(context.Background(), request)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}

// 测试大模型
func (h *LLMHandler) DebugLLM(appCtx *appContext.AppContext, model, text string) (string, string, error) {
	h.Mutex.Lock()
	defer h.Mutex.Unlock()

	var log = appCtx.Log

	//Append 新的用户消息（类型安全）
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: safeToString(text),
	})

	//清理非法历史 message 类型（只保留 string 内容）
	validMessages := make([]openai.ChatCompletionMessage, 0, len(h.Messages))
	for i, msg := range h.Messages {
		str, ok := any(msg.Content).(string)
		if !ok {
			log.WithFields(logrus.Fields{
				"index": i,
				"role":  msg.Role,
				"type":  fmt.Sprintf("%T", msg.Content),
			}).Warn("Cleaning invalid message.content — not string")
			// 跳过该条
			continue
		}
		if str == "" {
			continue
		}
		validMessages = append(validMessages, msg)
	}
	h.Messages = validMessages

	//控制 message 长度，最多保留 N 条
	const maxMessages = 20
	if len(h.Messages) > maxMessages {
		h.Messages = h.Messages[len(h.Messages)-maxMessages:]
	}

	checkWeatherFunction := openai.FunctionDefinition{
		Name:        "checkWeather",
		Description: "获取某个城市当前的天气信息，例如温度、湿度、天气状况等。",
		Parameters: json.RawMessage(`{
		"type": "object",
		"properties": {
			"city": {
				"type": "string",
				"description": "要查询天气的城市名称，例如：杭州;如果我说查询杭州市余杭区的天气，就给我返回余杭区的名字,多个地名在一起返回以最小行政单位为主返回"
			}
		},
		"required": ["city"]
	}`),
	}

	request := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    h.Messages,
		Temperature: 0.7,
		Stream:      true,
		Tools: []openai.Tool{
			{
				Type:     openai.ToolTypeFunction,
				Function: &checkWeatherFunction,
			},
		},
		ToolChoice: "auto",
	}

	// Generate a unique playID for this conversation
	playID := fmt.Sprintf("debug-llm-%s", uuid.New().String())
	log.WithField("playID", playID).Info("Starting LLM stream with playID")

	// Stream for handling responses
	stream, err := h.Client.CreateChatCompletionStream(h.Ctx, request)
	if err != nil {
		return "", "", fmt.Errorf("error creating chat completion stream: %w", err)
	}
	defer stream.Close()

	// Buffer to collect text until punctuation
	var buffer string
	fullResponse := ""

	// Regular expression to detect punctuation followed by space or end of string
	//punctuationRegex := regexp.MustCompile(`([.,;:!?，。！？；：])\s*`)

	// Process the stream of responses
	var weatherCallback string = ""
	toolCallStates := map[string]*ToolCallState{}
	var processStream func(stream *openai.ChatCompletionStream) error
	processStream = func(stream *openai.ChatCompletionStream) error {
		var callId string
		for {
			response, err := stream.Recv()
			if err != nil {
				if err.Error() == "EOF" {
					// Stream closed normally
					break
				}
				return fmt.Errorf("error receiving from stream: %w", err)
			}

			// Check for function calls (hangup)
			if len(response.Choices) > 0 && len(response.Choices[0].Delta.ToolCalls) > 0 {
				for _, toolCall := range response.Choices[0].Delta.ToolCalls {
					if toolCall.ID != "" {
						callId = toolCall.ID
					}
					if _, ok := toolCallStates[callId]; !ok {
						toolCallStates[callId] = &ToolCallState{}
					}
					state := toolCallStates[callId]

					if toolCall.Function.Name != "" {
						state.FunctionName = toolCall.Function.Name
					}
					if toolCall.Function.Arguments != "" {
						state.Arguments += toolCall.Function.Arguments
					}

					if state.FunctionName != "" && json.Valid([]byte(state.Arguments)) {

						h.Messages = append(h.Messages, openai.ChatCompletionMessage{
							Role:    openai.ChatMessageRoleAssistant,
							Content: "",
							ToolCalls: []openai.ToolCall{{
								ID:   callId,
								Type: "function",
								Function: openai.FunctionCall{
									Name:      state.FunctionName,
									Arguments: state.Arguments,
								},
							}},
						})

						switch state.FunctionName {
						case "checkWeather":
							log.Info("LLM requested checkWeather")
							var args struct {
								City string `json:"city"`
							}
							err := json.Unmarshal([]byte(state.Arguments), &args)
							if err != nil {
								return fmt.Errorf("error parsing arguments for checkWeather: %w", err)
							}

							resultChan := make(chan string)
							errChan := make(chan error)
							go callWeatherApi(args.City, &resultChan, &errChan)
							path := "./handler/handleAudio/weatherAudio.wav"
							audio := handleAudio.PlayAudio(path)
							log.Info("开始播放音频：渔舟唱晚")
							timeout := time.After(8 * time.Second)
							time.Sleep(2 * time.Second)
							select {
							case weather := <-resultChan:
								var body WeatherResponse
								err := json.Unmarshal([]byte(weather), &body)
								if err != nil {
									log.Info("解析天气接口响应失败: %w", err)
									weather = "解析天气出错"
								}
								weatherCallback = body.Weather
								newStream, err := h.callLLMWithToolResult(callId, "checkWeather", args.City, "今天天气"+weather, model)
								if err != nil {
									return fmt.Errorf("error calling LLM with tool result: %w", err)
								}
								audio.Uninit()
								return processStream(newStream)
							case err := <-errChan:
								audio.Uninit()
								return fmt.Errorf("天气查询失败：%v", err)
							case <-timeout:
								log.Info("查询超时")
								audio.Uninit()
								return fmt.Errorf("查询超时")
							}

						}
					}
				}
			}

			// Process content if available
			if len(response.Choices) > 0 && response.Choices[0].Delta.Content != "" {
				content := response.Choices[0].Delta.Content
				buffer += content
				fullResponse += content
			}
		}
		return nil
	}

	err = processStream(stream)
	if err != nil {
		return "", "", nil
	}

	// Add assistant's complete response to conversation history
	h.Messages = append(h.Messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleAssistant,
		Content: fullResponse,
	})

	//清除该轮调用的tools缓存记录
	var newMessages []openai.ChatCompletionMessage
	for _, msg := range h.Messages {
		if msg.Role != openai.ChatMessageRoleTool && msg.ToolCalls == nil {
			newMessages = append(newMessages, msg)
		}
	}
	h.Messages = newMessages

	log.WithFields(logrus.Fields{
		"responseLength": len(fullResponse),
	}).Info("LLM stream completed")

	return fullResponse, weatherCallback, nil
}

func safeToString(val interface{}) string {
	if str, ok := val.(string); ok {
		return str
	}
	b, _ := json.Marshal(val)
	return string(b)
}
