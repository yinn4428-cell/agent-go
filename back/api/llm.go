package api

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"github.com/gen2brain/malgo"
	"github.com/gin-gonic/gin"
	"sync"
	"time"
	"voice-agent-6/appContext"
	"voice-agent-6/core"
	"voice-agent-6/handler/handleAudio"
	"voice-agent-6/handler/handleLLM"
	"voice-agent-6/internal"
	"voice-agent-6/model"
	"voice-agent-6/model/llm"
	"voice-agent-6/result"
)

type LLMClient struct {
	LLM *handleLLM.LLMHandler
}

// 知识库查询缓存
type KnowledgeCache struct {
	mu    sync.RWMutex
	cache map[string]CacheItem
}

type CacheItem struct {
	Content   string
	Timestamp time.Time
	TTL       time.Duration
}

// 全局缓存实例
var knowledgeCache = &KnowledgeCache{
	cache: make(map[string]CacheItem),
}

var client LLMClient

// 获取缓存键
func getCacheKey(robotId int, query string) string {
	hash := md5.Sum([]byte(query))
	return fmt.Sprintf("%d:%s", robotId, hex.EncodeToString(hash[:]))
}

// 从缓存获取
func (kc *KnowledgeCache) Get(key string) (string, bool) {
	kc.mu.RLock()
	defer kc.mu.RUnlock()

	item, exists := kc.cache[key]
	if !exists {
		return "", false
	}

	// 检查是否过期
	if time.Since(item.Timestamp) > item.TTL {
		delete(kc.cache, key)
		return "", false
	}

	return item.Content, true
}

// 设置缓存
func (kc *KnowledgeCache) Set(key string, content string) {
	kc.mu.Lock()
	defer kc.mu.Unlock()

	kc.cache[key] = CacheItem{
		Content:   content,
		Timestamp: time.Now(),
		TTL:       10 * time.Minute, // 10分钟缓存
	}
}

// 清理过期缓存
func (kc *KnowledgeCache) Cleanup() {
	kc.mu.Lock()
	defer kc.mu.Unlock()

	now := time.Now()
	for key, item := range kc.cache {
		if now.Sub(item.Timestamp) > item.TTL {
			delete(kc.cache, key)
		}
	}
}

// 音频播放器
type AudioPlayer struct {
	audio   *malgo.Device
	stopped bool
}

func NewAudioPlayer(audioPath string) *AudioPlayer {
	return &AudioPlayer{
		audio: handleAudio.PlayAudio(audioPath),
	}
}

func (a *AudioPlayer) Stop() {
	if !a.stopped && a.audio != nil {
		a.audio.Uninit()
		a.stopped = true
	}
}

func searchKnowledgeOptimized(appCtx *appContext.AppContext, robotId int, text string, onPlayHint func()) (string, error) {
	// 判断是否绑定知识库
	count, err := IsBindKnowledge(robotId, appCtx)
	if err != nil {
		appCtx.Log.Errorf("查询机器人知识库失败,IsBindKnowledge error: %v", err)
		return "", err
	}
	if count == 0 {
		return text, nil
	}

	// 缓存逻辑
	cacheKey := getCacheKey(robotId, text)
	if cached, exists := knowledgeCache.Get(cacheKey); exists {
		appCtx.Log.Infof("缓存命中，返回结果，缓存键: %s", cacheKey)
		appCtx.Log.Infof("命中的缓存为：%s", cached)
		return cached, nil
	}

	// 启动异步查询
	resultChan := make(chan string)
	errChan := make(chan error)
	go internal.SearchKnowledge(appCtx, robotId, text, &resultChan, &errChan)

	playAudioTime := time.After(500 * time.Millisecond)
	timeout := time.After(15 * time.Second)
	audioPlayed := false

	for {
		select {
		case content := <-resultChan:
			knowledgeCache.Set(cacheKey, content)
			appCtx.Log.Infof("知识库查询结果缓存成功，键: %s", cacheKey)
			return content, nil

		case err := <-errChan:
			appCtx.Log.Errorf("知识库查询失败: %v", err)
			return "", err

		case <-playAudioTime:
			if !audioPlayed && onPlayHint != nil {
				appCtx.Log.Info("触发播放提示音")
				onPlayHint()
				audioPlayed = true
			}

		case <-timeout:
			appCtx.Log.Error("知识库查询超时")
			return "", fmt.Errorf("查询超时")
		}
	}
}

//func searchKnowledgeOptimized(appCtx *appContext.AppContext, robotId int, text string) (string, error) {
//	// 判断该机器人是否绑定了知识库
//	count, err := IsBindKnowledge(robotId, appCtx)
//	if err != nil {
//		appCtx.Log.Errorf("查询机器人知识库失败,IsBindKnowledge error: %v", err)
//		return "", err
//	}
//
//	if count == 0 {
//		// 没有绑定知识库，直接返回原文本
//		return text, nil
//	}
//
//	// 尝试从缓存获取
//	cacheKey := getCacheKey(robotId, text)
//	appCtx.Log.Infof("尝试从缓存获取，缓存键: %s", cacheKey)
//	if cached, exists := knowledgeCache.Get(cacheKey); exists {
//		appCtx.Log.Infof("缓存命中！从缓存获取知识库查询结果，缓存键: %s", cacheKey)
//		return cached, nil
//	}
//
//	// 缓存未命中，执行实际查询
//	appCtx.Log.Infof("缓存未命中，执行知识库查询，缓存键: %s", cacheKey)
//
//	// 创建查询通道
//	resultChan := make(chan string)
//	errChan := make(chan error)
//
//	// 启动知识库查询
//	go internal.SearchKnowledge(appCtx, robotId, text, &resultChan, &errChan)
//
//	//设置阈值时间，如果超过阈值再去响应提示音
//	//playAudioTime := time.After(500 * time.Millisecond)
//
//	// 设置超时时间
//	timeout := time.After(15 * time.Second)
//
//	// 等待结果
//	select {
//	case content := <-resultChan:
//		// 将结果存入缓存
//		knowledgeCache.Set(cacheKey, content)
//		appCtx.Log.Infof("知识库查询结果已缓存，缓存键: %s", cacheKey)
//		return content, nil
//
//	case err := <-errChan:
//		appCtx.Log.Errorf("知识库查询失败: %v", err)
//		return "", err
//
//	case <-timeout:
//		appCtx.Log.Error("知识库查询超时")
//		return "", fmt.Errorf("查询超时")
//	}
//}

func LLMInit(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId int `json:"robotId"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	robotId := request.RobotId
	var robotAssistant model.RobotAssistant
	if err := appCtx.DB.Where("id = ?", robotId).First(&robotAssistant).Error; err != nil {
		result.Failed(c, int(result.ApiCode.RobotAssistantNotExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantNotExist))
		return
	}
	systemPrompt := robotAssistant.Character
	// 创建LLM处理器
	LLMHandler := core.NewLLMHandler(appCtx.Ctx, appCtx.Config.LLM.OpenaiKey, appCtx.Config.LLM.OpenaiEndpoint, systemPrompt)
	client.LLM = LLMHandler
	result.Success(c, true)
}

func LLMAnswer(c *gin.Context, appCtx *appContext.AppContext) {
	var debugLLMDto llm.DebugLLMDto
	if err := c.ShouldBindJSON(&debugLLMDto); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	robotId := debugLLMDto.RobotId
	text := debugLLMDto.Text

	var audioPlayer *AudioPlayer = nil
	// 知识库查询，传入播放提示音回调
	searchKnowledge, err := searchKnowledgeOptimized(appCtx, robotId, text, func() {
		audioPlayer = NewAudioPlayer("./handler/handleAudio/knowledgeAudio.wav")
	})
	if err != nil {
		appCtx.Log.Errorf("知识库查询失败: %v", err)
		result.Failed(c, int(result.ApiCode.Failed), "知识库查询失败")
		return
	}

	if searchKnowledge == "" {
		searchKnowledge = text
	}

	var response struct {
		Text   string `json:"text"`
		Remark string `json:"remark"`
	}

	text, remark, err := client.LLM.DebugLLM(appCtx, appCtx.Config.LLM.OpenaiModel, searchKnowledge)
	if err != nil {
		appCtx.Log.Infof("LLM测试错误: %s", err)
		result.Failed(c, int(result.ApiCode.Failed), "大模型测试错误")
		return
	}

	// 查询结束后关闭音频
	if audioPlayer != nil {
		appCtx.Log.Info("大模型调用完成，停止提示音")
		audioPlayer.Stop()
	}

	response.Text = text
	response.Remark = remark
	result.Success(c, response)
}

//func LLMAnswer(c *gin.Context, appCtx *appContext.AppContext) {
//	var debugLLMDto llm.DebugLLMDto
//	if err := c.ShouldBindJSON(&debugLLMDto); err != nil {
//		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
//		return
//	}
//
//	robotId := debugLLMDto.RobotId
//	//var robotAssistant model.RobotAssistant
//	//if err := appCtx.DB.Where("id = ?", robotId).First(&robotAssistant).Error; err != nil {
//	//	result.Failed(c, int(result.ApiCode.RobotAssistantNotExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantNotExist))
//	//	return
//	//}
//
//	//systemPrompt := robotAssistant.Character
//	text := debugLLMDto.Text
//
//	//// 创建LLM处理器
//	//LLMHandler := core.NewLLMHandler(appCtx.Ctx, appCtx.Config.LLM.OpenaiKey, appCtx.Config.LLM.OpenaiEndpoint, systemPrompt)
//
//	// 直接使用前端传递的上下文消息，构建大模型的对话历史
//	//contextList := debugLLMDto.Context
//	//for _, context := range contextList {
//	//	if context["sender"] == "user" {
//	//		LLMHandler.Messages = append(LLMHandler.Messages, openai.ChatCompletionMessage{
//	//			Role:    openai.ChatMessageRoleUser,
//	//			Content: context["text"],
//	//		})
//	//	}
//	//
//	//	if context["sender"] == "assistant" {
//	//		LLMHandler.Messages = append(LLMHandler.Messages, openai.ChatCompletionMessage{
//	//			Role:    openai.ChatMessageRoleAssistant,
//	//			Content: context["text"],
//	//		})
//	//	}
//	//}
//
//	// 知识库查询
//	searchKnowledge, err := searchKnowledgeOptimized(appCtx, robotId, text)
//	if err != nil {
//		appCtx.Log.Errorf("知识库查询失败: %v", err)
//		result.Failed(c, int(result.ApiCode.Failed), "知识库查询失败")
//		return
//	}
//
//	if searchKnowledge == "" {
//		searchKnowledge = text
//	}
//
//	// 创建音频播放器
//	var audioPlayer *AudioPlayer = nil
//	if count, _ := IsBindKnowledge(robotId, appCtx); count > 0 {
//		appCtx.Log.Info("知识库查询完成，开始播放提示音")
//		audioPlayer = NewAudioPlayer("./handler/handleAudio/knowledgeAudio.wav")
//		defer audioPlayer.Stop()
//	}
//
//	//appCtx.Log.Infof("当前LLM上下文消息数量: %d", len(LLMHandler.Messages))
//
//	var response struct {
//		Text   string `json:"text"`
//		Remark string `json:"remark"`
//	}
//
//	text, remark, err := client.LLM.DebugLLM(appCtx, appCtx.Config.LLM.OpenaiModel, searchKnowledge)
//	if err != nil {
//		appCtx.Log.Infof("LLM测试错误: %s", err)
//		result.Failed(c, int(result.ApiCode.Failed), "大模型测试错误")
//		return
//	}
//
//	// 大模型调用完成后停止音频
//	if audioPlayer != nil {
//		appCtx.Log.Info("大模型调用完成，停止音频播放")
//		audioPlayer.Stop()
//	}
//
//	response.Text = text
//	response.Remark = remark
//	result.Success(c, response)
//}

// 定期清理缓存
func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			knowledgeCache.Cleanup()
		}
	}()
}
