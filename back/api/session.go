package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
	"voice-agent-6/appContext"
	"voice-agent-6/handler/handleLLM"
	"voice-agent-6/model"
	"voice-agent-6/result"
	"voice-agent-6/utils"
)

//func CreateSession(c *gin.Context) {
//	var session model.Session
//	if err := c.ShouldBindJSON(&session); err != nil {
//		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
//		return
//	}
//	if session.Status != "calling" {
//		session.Status = "calling"
//	}
//	if session.RobotAssistantId < 0 {
//		result.Failed(c, int(result.ApiCode.ChooseAssistant), result.ApiCode.GetMessage(result.ApiCode.ChooseAssistant))
//		return
//	}
//	session.StartTime = utils.HTime{Time: time.Now()}
//	if err := .DB.Create(&session).Error; err != nil {
//		result.Failed(c, int(result.ApiCode.Failed), "创建会话失败")
//		return
//	}
//	result.Success(c, session)
//}

// 创建一个会话
func CreateSession(robotAssistantId int, appCtx *appContext.AppContext) model.Session {
	var session model.Session

	if robotAssistantId < 1 {
		appCtx.Log.Infof("robotAssistantId is error: %d", robotAssistantId)
		return model.Session{}
	}
	session = model.Session{
		RobotAssistantId: robotAssistantId,
		Status:           "calling",
		IsError:          1,
		StartTime:        utils.HTime{Time: time.Now()},
	}
	if err := appCtx.DB.Omit("end_time").Create(&session).Error; err != nil {
		appCtx.Log.Errorf("Failed to create session: %v", err)
		return model.Session{}
	}
	return session
}

// 保存通话记录
//func SaveConversation(content []map[string]string) error {
//	var conversations []model.Conversation
//	for _, conversation := range content {
//		conversations = append(conversations, model.Conversation{
//			SessionId: "",
//			Role:      conversation["speaker"],
//			Content:   conversation["content"],
//			CreatedAt: utils.HTime{Time: time.Now()},
//		})
//	}
//	if err := .DB.Create(&conversations).Error; err != nil {
//		return err
//	}
//	return nil
//}

func SaveConversation(appCtx *appContext.AppContext, llmHandler *handleLLM.LLMHandler, sessionConversation []map[string]string, sessionId int) error {
	var conversations []model.Conversation

	for _, conversation := range sessionConversation {
		if conversation["speaker"] == "" || conversation["content"] == "" {
			continue
		}
		conversations = append(conversations, model.Conversation{
			SessionId: sessionId,
			MessageId: conversation["messageId"],
			Role:      conversation["speaker"],
			Content:   conversation["content"],
			CreatedAt: utils.HTime{Time: time.Now()},
		})
	}
	if err := appCtx.DB.Create(&conversations).Error; err != nil {
		return err
	}

	sessionTittle, err := llmHandler.GenerateTitleFromDialog(appCtx.Config.LLM.OpenaiModel)
	if err != nil {
		appCtx.Log.Error("Failed to generate session title")
		return err
	}

	if sessionTittle == "" {
		return fmt.Errorf("session title is empty")
	}

	if err := UpdateSession(appCtx, sessionId, sessionTittle, 0); err != nil {
		return err
	}

	return nil
}

// 根据robotId获取sessionList
func GetSessionList(c *gin.Context, appCtx *appContext.AppContext) {
	robotAssistantId, err := strconv.Atoi(c.Query("robotAssistantId"))
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	var sessionList []model.Session
	if err := appCtx.DB.Order("start_time desc").Where("robot_assistant_id = ?", robotAssistantId).Find(&sessionList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取sessionList失败")
		return
	}
	result.Success(c, sessionList)
}

// 根据sessionId获取 conservation
func GetConversationList(c *gin.Context, appCtx *appContext.AppContext) {
	sessionId, err := strconv.Atoi(c.Query("sessionId"))
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	var conversationList []model.Conversation
	if err := appCtx.DB.Where("session_id = ?", sessionId).Find(&conversationList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取conversationList失败")
		return
	}
	result.Success(c, conversationList)
}

// 删除会话以及会话记录
func DeleteSession(c *gin.Context, appCtx *appContext.AppContext) {
	sessionId, err := strconv.Atoi(c.Param("sessionId"))
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	//删除session
	if err := appCtx.DB.Delete(&model.Session{}, sessionId).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "删除session失败")
		return
	}
	//删除conversation
	if err := appCtx.DB.Where("session_id = ?", sessionId).Delete(&model.Conversation{}).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "删除conversation失败")
		return
	}
	result.Success(c, true)
}

// 更新session状态
func UpdateSession(appCtx *appContext.AppContext, sessionId int, sessionTittle string, isError int) error {
	session := model.Session{
		SessionTittle: sessionTittle,
		Status:        "end",
		IsError:       isError,
		EndTime:       utils.HTime{Time: time.Now()},
	}
	if err := appCtx.DB.Select("session_tittle", "status", "is_error", "end_time").Where("id = ?", sessionId).Updates(&session).Error; err != nil {
		appCtx.Log.Error("更新session失败")
		return err
	}
	appCtx.Log.Info("更新session成功")
	return nil
}

func GetConversation(appCtx *appContext.AppContext, sessionId int) (conversationMap []map[string]string, err error) {
	if sessionId < 1 {
		appCtx.Log.Info("sessionId is 0")
		return conversationMap, fmt.Errorf("sessionId is 0")
	}

	var conversationList []model.Conversation
	if err := appCtx.DB.Where("session_id = ?", sessionId).Find(&conversationList).Error; err != nil {
		appCtx.Log.Info("查询对话列表失败")
		return conversationMap, fmt.Errorf("查询对话列表失败")
	}

	for _, conversation := range conversationList {
		conversationMap = append(conversationMap, map[string]string{
			"speaker": conversation.Role,
			"content": conversation.Content,
		})
	}

	return conversationMap, nil
}
