package handleConnect

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sashabaranov/go-openai"
	"github.com/sirupsen/logrus"
	"net/http"
	"time"
	"voice-agent-6/api"
	"voice-agent-6/appContext"
	"voice-agent-6/core"
	"voice-agent-6/handler/handleLLM"
	"voice-agent-6/internal"
	"voice-agent-6/model"
	"voice-agent-6/model/asr"
	"voice-agent-6/model/signaling"
	"voice-agent-6/model/tts"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 开发时允许跨域
	},
}

type WsType struct {
	Type string `json:"type"`
}

type Event struct {
	Event string `json:"event"`
}

type HistoryCommand struct {
	Command string `json:"command"`
	Speaker string `json:"speaker"`
	Text    string `json:"text"`
}

type HangupEvent struct {
	Timestamp uint64 `json:"timestamp"`
	Reason    string `json:"reason"`
	Initiator string `json:"initiator"`
}

type Communication struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	MessageId string `json:"messageId"`
	Weather   string `json:"weather"`
}

type SessionConversation struct {
	Session      *model.Session       `json:"session"`
	Conversation *[]map[string]string `json:"newConversation"`
}

type ErrorEvent struct {
	TrackID   string  `json:"trackId"`
	Timestamp uint64  `json:"timestamp"`
	Sender    string  `json:"sender"`
	Error     string  `json:"error"`
	Code      *uint32 `json:"code,omitempty"`
}

type LLMClient struct {
	LLMHandler *handleLLM.LLMHandler
}

func HandleWS(c *gin.Context, appCtx *appContext.AppContext) {

	////创建会话
	//var session model.Session
	//// 声明历史会话切片
	//var conversation []map[string]string

	var sessionConversation SessionConversation

	var llmClient LLMClient

	var conn *websocket.Conn
	var err error
	//升级为 websocket 连接
	conn, err = upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		appCtx.Log.Infof("Failed to upgrade to WebSocket: %v", err)
		return
	}
	//defer conn.Close()

	var serveConn *websocket.Conn
	//建立 websocket 到服务器上去
	serveConn, _, err = websocket.DefaultDialer.Dial("ws://"+appCtx.Option.Endpoint+"/call/webrtc", nil)
	if err != nil {
		appCtx.Log.Infof("Failed to connect to rustpubx: %v", err)
		return
	}
	//defer serveConn.Close()

	var robotId int
	var sessionId int
	var speaker string
	var speed float32

	go func() {
		for {
			//读取前端的信息
			_, msg, err := conn.ReadMessage()
			if err != nil {
				appCtx.Log.Infof("Failed to read message from frontend: %v", err)
				return
			}

			var wsType WsType
			err = json.Unmarshal(msg, &wsType)
			if err != nil {
				appCtx.Log.Infof("failed to unmarshal signal: %v", err)
				continue
			}

			switch wsType.Type {
			case "offer":
				var signal signaling.OfferEvent
				if err := json.Unmarshal(msg, &signal); err != nil {
					appCtx.Log.Infof("Failed to unmarshal signal: %v", err)
					continue
				}
				appCtx.Log.Info("Receive offer signal from fronted")

				robotId = signal.RobotAssistantId
				if robotId < 1 {
					appCtx.Log.Error("robotId is invalid")
					continue
				}

				sessionId = signal.SessionId

				robotAssistant := api.GetRobotAssistantById(robotId, appCtx)
				speaker = robotAssistant.Voice
				speed = robotAssistant.Rate
				if speaker != "" {
					appCtx.Option.InviteOption.TTS.Speaker = speaker
				}
				if speed != 0 {
					appCtx.Option.InviteOption.TTS.Speed = speed
				}

				appCtx.Option.InviteOption.Offer = signal.SDP

				//发送 invite 命令和 offer 给服务器
				inviteCmd := signaling.InviteCommand{
					Command: "invite",
					Option:  appCtx.Option.InviteOption,
				}
				err = serveConn.WriteJSON(inviteCmd)
				if err != nil {
					appCtx.Log.Infof("Failed to send invite command: %v", err)
					return
				}
			case "textCommunication":
				var communication Communication
				err := json.Unmarshal(msg, &communication)
				if err != nil {
					appCtx.Log.Infof("Failed to unmarshal communication: %v", err)
					return
				}
				text := communication.Text
				if text == "" {
					continue
				}
				//给服务器发送历史记录
				userHistoryCommand := HistoryCommand{
					Command: "history",
					Speaker: "user",
					Text:    text,
				}
				if err := sendCommand(serveConn, userHistoryCommand); err != nil {
					appCtx.Log.Errorf("Failed to send history command: %v", err)
					return
				}

				messageId := fmt.Sprintf("user-id:%s", uuid.New().String())
				*sessionConversation.Conversation = append(*sessionConversation.Conversation, map[string]string{
					"messageId": messageId,
					"speaker":   "user",
					"content":   text,
				})

				Interrupt(serveConn)

				//判断该机器人是否绑定了知识库
				count, err := api.IsBindKnowledge(robotId, appCtx)
				if err != nil {
					appCtx.Log.Errorf("查询机器人知识库失败,IsBindKnowledge error: %v", err)
					return
				}

				var searchKnowledge string = ""
				if count > 0 {
					resultChan := make(chan string)
					errChan := make(chan error)
					go internal.SearchKnowledge(appCtx, robotId, text, &resultChan, &errChan)

					timeout := time.After(10 * time.Second)
					//time.Sleep(5 * time.Second)
					select {
					case searchKnowledge = <-resultChan:

					case <-timeout:
						communication := Communication{
							Text: "查询超时",
							Type: "timeout",
						}
						if err := sendCommand(conn, communication); err != nil {
							appCtx.Log.Error("sendCommand error: ", err)
							return
						}
						return
					case <-errChan:
						errorCommunication := Communication{
							Text: "查询失败",
							Type: "Error",
						}
						if err := sendCommand(conn, errorCommunication); err != nil {
							appCtx.Log.Errorf("Failed to send error to front: %v", err)
							return
						}
					}
				}

				if searchKnowledge == "" {
					searchKnowledge = text
				}

				//调用大模型
				response, err := llmClient.LLMHandler.HandleLLM(appCtx, appCtx.Config.LLM.OpenaiModel, searchKnowledge,
					func(segment string, playID string, autoHangup bool, endOfStream bool) error {
						if autoHangup {
							err := Hangup(serveConn, "用户主动要求挂断通话")
							if err != nil {
								return err
							}
						}
						if len(segment) == 0 {
							return nil
						}
						appCtx.Log.WithFields(logrus.Fields{
							"segment":    segment,
							"playID":     playID,
							"autoHangup": autoHangup,
						}).Info("Sending TTS segment")
						return StreamTTS(serveConn, segment, speaker, speed, playID, autoHangup, endOfStream, nil)
					},
					func(segment, messageId, weather string) error {
						if len(segment) == 0 {
							return nil
						}
						llmAnswer := Communication{
							MessageId: messageId,
							Type:      "LLMAnswer",
							Text:      segment,
						}
						if weather != "" {
							llmAnswer.Weather = weather
						}
						if err := sendCommand(conn, llmAnswer); err != nil {
							appCtx.Log.Errorf("Failed to send LLM answer: %v", err)
							return err
						}
						//把机器人回答推到切片中
						*sessionConversation.Conversation = append(*sessionConversation.Conversation, map[string]string{
							"messageId": messageId,
							"speaker":   "robotAssistant",
							"content":   segment,
						})
						return nil
					})
				if err != nil {
					appCtx.Log.Errorf("Error querying LLM stream: %v", err)
					return
				}

				robotHistoryCommand := HistoryCommand{
					Command: "history",
					Speaker: "robot",
					Text:    response,
				}
				if err := sendCommand(serveConn, robotHistoryCommand); err != nil {
					appCtx.Log.Errorf("Failed to send history command: %v", err)
					return
				}
			case "hangup":
				if err := Hangup(serveConn, "用户主动要求挂断通话"); err != nil {
					appCtx.Log.Errorf("Failed to hangup: %v", err)
					return
				}
			}
		}
	}()

	go func() {
		for {
			_, message, err := serveConn.ReadMessage()
			if err != nil {
				appCtx.Log.Infof("Failed to read message from serve: %v", err)
				return
			}

			var event Event
			err = json.Unmarshal(message, &event)
			if err != nil {
				appCtx.Log.Infof("Failed to unmarshal event: %v", err)
				return
			}

			appCtx.Log.Infof("Received event: %s", event.Event)
			switch event.Event {
			//等待 rustpbx 的 answer
			case "answer":
				var answerResp signaling.AnswerEvent
				err = json.Unmarshal(message, &answerResp)
				if err != nil {
					appCtx.Log.Infof("Failed to unmarshal answer: %v", err)
					continue
				}
				answerSDP := answerResp.SDP
				if answerSDP == "" {
					appCtx.Log.Info("answer sdp is empty")
					return
				}

				answer := signaling.OfferEvent{
					Type: "answer",
					SDP:  answerSDP,
				}
				//appCtx.Log.Infof(string(message))
				err = conn.WriteJSON(answer)
				if err != nil {
					appCtx.Log.Infof("Failed to send answer to frontend: %v", err)
					return
				}

				//初始化会话记录切片
				conversation := make([]map[string]string, 0, 100)

				var session model.Session
				var historyConversation []map[string]string
				if sessionId == 0 {
					//初始化session
					session = api.CreateSession(robotId, appCtx)
					//初始化大模型
					llmClient.LLMHandler = InitLLM(appCtx, robotId, []map[string]string{})
				}

				if sessionId != 0 && sessionId > 0 {
					session.Id = sessionId
					historyConversation, err = api.GetConversation(appCtx, sessionId)
					if err != nil {
						appCtx.Log.Info("继续历史对话时获取对话列表失败")
						return
					}
					llmClient.LLMHandler = InitLLM(appCtx, robotId, historyConversation)
				}

				sessionConversation = SessionConversation{
					Session:      &session,
					Conversation: &conversation,
				}

			case "asrFinal":
				var event asr.AsrFinalEvent
				if err := json.Unmarshal(message, &event); err != nil {
					appCtx.Log.Errorf("Failed to unmarshal asrFinal event: %v", err)
					return
				}
				text := event.Text
				if text == "" {
					appCtx.Log.Info("asrFinal text is empty")
					continue
				}
				appCtx.Log.Infof("ASR Final: %s", text)
				userHistoryCommand := HistoryCommand{
					Command: "history",
					Speaker: "user",
					Text:    text,
				}
				if err := sendCommand(serveConn, userHistoryCommand); err != nil {
					appCtx.Log.Errorf("Failed to send history command: %v", err)
					return
				}

				messageId := fmt.Sprintf("user-id:%s", uuid.New().String())
				userMessage := Communication{
					MessageId: messageId,
					Type:      "userMessage",
					Text:      text,
				}
				if err := sendCommand(conn, userMessage); err != nil {
					appCtx.Log.Errorf("Failed to send ownQuestion to front: %v", err)
					continue
				}

				////把信息推给切片
				//conversation = append(conversation, map[string]string{
				//	"speaker": "user",
				//	"content": text,
				//})
				*sessionConversation.Conversation = append(*sessionConversation.Conversation, map[string]string{
					"messageId": messageId,
					"speaker":   "user",
					"content":   text,
				})
				//if text != "" {
				//	historyCommand := client.HistoryCommand{
				//		Command: "history",
				//		Speaker: "user",
				//		Text:    text,
				//	}
				//	err := sendCommand(serveConn, historyCommand)
				//	if err != nil {
				//		appCtx.Log.Errorf("Failed to send history command: %v", err)
				//	}
				//}
				Interrupt(serveConn)
				startTime := time.UnixMilli(int64(*event.StartTime))
				endTime := time.UnixMilli(int64(*event.EndTime))
				appCtx.Log.Infof("ASR Final: %s startTime: %s endTime: %s", text, startTime.String(), endTime.String())

				//判断该机器人是否绑定了知识库
				count, err := api.IsBindKnowledge(robotId, appCtx)
				if err != nil {
					appCtx.Log.Errorf("查询机器人知识库失败,IsBindKnowledge error: %v", err)
					return
				}

				var searchKnowledge string = ""
				if count > 0 {
					resultChan := make(chan string)
					errChan := make(chan error)
					go internal.SearchKnowledge(appCtx, robotId, text, &resultChan, &errChan)

					timeout := time.After(10 * time.Second)
					//time.Sleep(5 * time.Second)
					select {
					case searchKnowledge = <-resultChan:

					case <-timeout:
						communication := Communication{
							Text: "查询超时",
							Type: "timeout",
						}
						if err := sendCommand(conn, communication); err != nil {
							appCtx.Log.Error("sendCommand error: ", err)
							return
						}
						return
					case <-errChan:
						errorCommunication := Communication{
							Text: "查询失败",
							Type: "Error",
						}
						if err := sendCommand(conn, errorCommunication); err != nil {
							appCtx.Log.Errorf("Failed to send error to front: %v", err)
							return
						}
					}
				}

				if searchKnowledge == "" {
					searchKnowledge = text
				}

				//调用大模型
				response, err := llmClient.LLMHandler.HandleLLM(appCtx, appCtx.Config.LLM.OpenaiModel, searchKnowledge,
					func(segment string, playID string, autoHangup bool, endOfStream bool) error {
						if autoHangup {
							err := Hangup(serveConn, "用户主动要求挂断通话")
							if err != nil {
								return err
							}
						}
						if len(segment) == 0 {
							return nil
						}
						appCtx.Log.WithFields(logrus.Fields{
							"segment":    segment,
							"playID":     playID,
							"autoHangup": autoHangup,
						}).Info("Sending TTS segment")
						return StreamTTS(serveConn, segment, speaker, speed, playID, autoHangup, endOfStream, nil)
					},
					func(segment, messageId, weather string) error {
						if len(segment) == 0 {
							return nil
						}
						llmAnswer := Communication{
							MessageId: messageId,
							Type:      "LLMAnswer",
							Text:      segment,
						}
						if weather != "" {
							llmAnswer.Weather = weather
						}
						if err := sendCommand(conn, llmAnswer); err != nil {
							appCtx.Log.Errorf("Failed to send LLM answer: %v", err)
							return err
						}
						////把机器人回答推到切片中
						//conversation = append(conversation, map[string]string{
						//	"speaker": "robotAssistant",
						//	"content": segment,
						//})
						*sessionConversation.Conversation = append(*sessionConversation.Conversation, map[string]string{
							"messageId": messageId,
							"speaker":   "robotAssistant",
							"content":   segment,
						})
						return nil
					})
				if err != nil {
					appCtx.Log.Errorf("Error querying LLM stream: %v", err)
					return
				}
				appCtx.Log.Infof("LLM streaming response completed in: %s", time.Since(startTime))
				robotHistoryCommand := HistoryCommand{
					Command: "history",
					Speaker: "robot",
					Text:    response,
				}
				if err := sendCommand(serveConn, robotHistoryCommand); err != nil {
					appCtx.Log.Errorf("Failed to send history command: %v", err)
					return
				}
			case "hangup":
				var event HangupEvent
				if err := json.Unmarshal(message, &event); err != nil {
					appCtx.Log.Errorf("Failed to unmarshal hangup event: %v", err)
					return
				}
				appCtx.Log.Infof("Hangup:%s", event.Reason)
				serveConn.Close()

				////保存绘画记录
				//if err := api.SaveConversation(conversation); err != nil {
				//	appCtx.Log.Errorf("Failed to save conversation: %v", err)
				//	return
				//}

				if err := api.SaveConversation(appCtx, llmClient.LLMHandler, *sessionConversation.Conversation, sessionConversation.Session.Id); err != nil {
					appCtx.Log.Errorf("Failed to save conversation: %v", err)
					return
				}

				communication := Communication{
					Type: "trackEnd",
					Text: "通话已关闭",
				}
				if err := sendCommand(conn, communication); err != nil {
					appCtx.Log.Infof("Failed to send trackEnd to front: %v", err)
					return
				}
				conn.Close()
			case "error":
				var errorEvent ErrorEvent
				if err := json.Unmarshal(message, &errorEvent); err != nil {
					appCtx.Log.Errorf("Failed to unmarshal error event: %v", err)
					return
				}
				appCtx.Log.Errorf("Error: %v", errorEvent)
				if sessionConversation.Session == nil {
					appCtx.Log.Info("call is error session is nil: %v", err)
					return
				}
				if err := api.UpdateSession(appCtx, sessionConversation.Session.Id, "通话记录异常关闭", 1); err != nil {
					appCtx.Log.Errorf("Failed to update session: %v", err)
					return
				}
				errorCommunication := Communication{
					Type: "Error",
					Text: errorEvent.Error,
				}
				if err := sendCommand(conn, errorCommunication); err != nil {
					appCtx.Log.Errorf("Failed to send error to front: %v", err)
					return
				}
				appCtx.Log.Info("通话异常挂断")
			}
		}
	}()
}

func sendCommand(conn *websocket.Conn, cmd any) error {
	if conn == nil {
		return errors.New("conn is nil")
	}
	logrus.Infof("Sending command:%s", cmd)
	return conn.WriteJSON(cmd)
}

func Interrupt(conn *websocket.Conn) error {
	cmd := signaling.InterruptCommand{
		Command: "interrupt",
	}
	return sendCommand(conn, cmd)
}

func StreamTTS(conn *websocket.Conn, text string, speaker string, speed float32, playID string, autoHangup bool, endOfStream bool, option *tts.TTSOption) error {
	cmd := tts.TtsCommand{
		Command:     "tts",
		Text:        text,
		PlayID:      playID,
		Speaker:     speaker,
		Speed:       speed,
		AutoHangup:  autoHangup,
		Streaming:   true,
		EndOfStream: endOfStream,
		Option:      option,
	}

	fmt.Println(cmd)

	err := sendCommand(conn, cmd)
	if err != nil {
		logrus.Errorf("Failed to send tts command: %v", err)
		return err
	}
	return nil
}

func Hangup(conn *websocket.Conn, reason string) error {
	cmd := signaling.HangupCommand{
		Command: "hangup",
		Reason:  reason,
	}
	if err := sendCommand(conn, cmd); err != nil {
		logrus.Errorf("Failed to send hangup command: %v", err)
		return err
	}
	return nil
}

func InitLLM(appCtx *appContext.AppContext, robotId int, historyConversation []map[string]string) *handleLLM.LLMHandler {
	var systemPrompt string = "You are a helpful assistant."
	//systemPrompt := api.GetCharacterById(robotId, appCtx)

	robot := api.GetRobotAssistantById(robotId, appCtx)

	if robot.Character != "" {
		systemPrompt = robot.Character
	}

	llmHandler := core.NewLLMHandler(appCtx.Ctx, appCtx.Config.LLM.OpenaiKey, appCtx.Config.LLM.OpenaiEndpoint, systemPrompt)

	if len(historyConversation) != 0 {
		for _, conversation := range historyConversation {
			//if conversation["speaker"] == "user" {
			//	llmHandler.Messages = append(llmHandler.Messages, openai.ChatCompletionMessage{
			//		Role:    openai.ChatMessageRoleUser,
			//		Content: conversation["content"],
			//	})
			//}
			if conversation["speaker"] == "assistant" {
				llmHandler.Messages = append(llmHandler.Messages, openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleAssistant,
					Content: conversation["content"],
				})
			}
		}
	}
	return llmHandler
}
