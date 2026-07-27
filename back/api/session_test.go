package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"voice-agent-6/core"
	"voice-agent-6/model"
	"voice-agent-6/result"
	"voice-agent-6/utils"

	"github.com/stretchr/testify/assert"
)

var mockSession = []model.Session{
	{
		Id:               1,
		SessionTittle:    "test1",
		Status:           "ended",
		IsError:          0,
		RobotAssistantId: 1,
		StartTime:        utils.HTime{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
		EndTime:          utils.HTime{Time: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
	},
	{
		Id:               2,
		SessionTittle:    "test2",
		Status:           "active",
		IsError:          0,
		RobotAssistantId: 1,
		StartTime:        utils.HTime{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
		EndTime:          utils.HTime{},
	},
	{
		Id:               3,
		SessionTittle:    "test3",
		Status:           "ended",
		IsError:          0,
		RobotAssistantId: 2,
		StartTime:        utils.HTime{Time: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
		EndTime:          utils.HTime{Time: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
	},
	{
		Id:               4,
		SessionTittle:    "test4",
		Status:           "ended",
		IsError:          1,
		RobotAssistantId: 3,
		StartTime:        utils.HTime{Time: time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC)},
		EndTime:          utils.HTime{Time: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
	},
}

func Test_CreateSession(t *testing.T) {
	_, appCtx := SetupTestRouter(t)
	result1 := CreateSession(0, appCtx)
	assert.Empty(t, result1)

	result2 := CreateSession(1, appCtx)
	assert.Equal(t, 1, result2.Id)

	cleanupDB(appCtx.DB)
	result3 := CreateSession(1, appCtx)
	assert.Empty(t, result3)
}

func Test_SaveConversation(t *testing.T) {
	_, appCtx := SetupTestRouter(t)
	defer cleanupDB(appCtx.DB)
	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)
	llmHandler := core.NewLLMHandler(appCtx.Ctx, appCtx.Config.LLM.OpenaiKey, appCtx.Config.LLM.OpenaiEndpoint, "You are a helpful assistant.")
	// appCtx.Option.LLMHandler = llmHandler
	var content []map[string]string
	content = append(content, map[string]string{
		"speaker": "user",
		"content": "",
	})
	err := SaveConversation(appCtx, llmHandler, content, 1)
	assert.Equal(t, fmt.Errorf("empty slice found"), err)

	content1 := []map[string]string{{
		"speaker": "user",
		"content": "你好",
	}}

	err1 := SaveConversation(appCtx, llmHandler, content1, 1)
	assert.Nil(t, err1)
}

func Test_GetSessionList(t *testing.T) {
	r, appCtx := SetupTestRouter(t)
	// defer cleanupDB(db)

	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)

	req := httptest.NewRequest(http.MethodGet, "/api/session/list?robotAssistantId=1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	response := result.Result{}
	assert.NoError(t, json.Unmarshal(resp.Body.Bytes(), &response))
	assert.Equal(t, int(result.ApiCode.Success), response.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.Success), response.Message)

	req1 := httptest.NewRequest(http.MethodGet, "/api/session/list?robotAssistantId=1ds", nil)
	resp1 := httptest.NewRecorder()
	r.ServeHTTP(resp1, req1)
	assert.Equal(t, int(result.ApiCode.RequestFailed), resp1.Code)
	response1 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp1.Body.Bytes(), &response1))
	assert.Equal(t, int(result.ApiCode.RequestFailed), response1.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RequestFailed), response1.Message)

	cleanupDB(appCtx.DB)
	req2 := httptest.NewRequest(http.MethodGet, "/api/session/list?robotAssistantId=1", nil)
	resp2 := httptest.NewRecorder()
	r.ServeHTTP(resp2, req2)
	assert.Equal(t, int(result.ApiCode.Failed), resp2.Code)
	response2 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp2.Body.Bytes(), &response2))
	assert.Equal(t, int(result.ApiCode.Failed), response2.Code)
	assert.Equal(t, "获取sessionList失败", response2.Message)

}

func Test_GetConversationList(t *testing.T) {

	r, appCtx := SetupTestRouter(t)
	// defer cleanupDB(db)

	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)

	req := httptest.NewRequest(http.MethodGet, "/api/session/info?sessionId=1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	response := result.Result{}
	assert.NoError(t, json.Unmarshal(resp.Body.Bytes(), &response))
	assert.Equal(t, int(result.ApiCode.Success), response.Code)
	assert.Empty(t, response.Data)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.Success), response.Message)

	req1 := httptest.NewRequest(http.MethodGet, "/api/session/info?sessionId=1ds", nil)
	resp1 := httptest.NewRecorder()
	r.ServeHTTP(resp1, req1)
	assert.Equal(t, int(result.ApiCode.RequestFailed), resp1.Code)
	response1 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp1.Body.Bytes(), &response1))
	assert.Equal(t, int(result.ApiCode.RequestFailed), response1.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RequestFailed), response1.Message)

	cleanupDB(appCtx.DB)
	req2 := httptest.NewRequest(http.MethodGet, "/api/session/info?sessionId=1", nil)
	resp2 := httptest.NewRecorder()
	r.ServeHTTP(resp2, req2)
	assert.Equal(t, int(result.ApiCode.Failed), resp2.Code)
	response2 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp2.Body.Bytes(), &response2))
	assert.Equal(t, int(result.ApiCode.Failed), response2.Code)
	assert.Equal(t, "获取conversationList失败", response2.Message)
}

func Test_DeleteSession(t *testing.T) {

	r, appCtx := SetupTestRouter(t)
	// defer cleanupDB(db)

	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)

	req := httptest.NewRequest(http.MethodDelete, "/api/session/delete/1", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
	response := result.Result{}
	assert.NoError(t, json.Unmarshal(resp.Body.Bytes(), &response))
	assert.Equal(t, int(result.ApiCode.Success), response.Code)
	assert.Equal(t, true, response.Data)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.Success), response.Message)

	req1 := httptest.NewRequest(http.MethodDelete, "/api/session/delete/11ds", nil)
	resp1 := httptest.NewRecorder()
	r.ServeHTTP(resp1, req1)
	assert.Equal(t, int(result.ApiCode.RequestFailed), resp1.Code)
	response1 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp1.Body.Bytes(), &response1))
	assert.Equal(t, int(result.ApiCode.RequestFailed), response1.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RequestFailed), response1.Message)

	cleanupDB(appCtx.DB)
	req2 := httptest.NewRequest(http.MethodDelete, "/api/session/delete/3", nil)
	resp2 := httptest.NewRecorder()
	r.ServeHTTP(resp2, req2)
	assert.Equal(t, int(result.ApiCode.Failed), resp2.Code)
	response2 := result.Result{}
	assert.NoError(t, json.Unmarshal(resp2.Body.Bytes(), &response2))
	assert.Equal(t, int(result.ApiCode.Failed), response2.Code)
	assert.Equal(t, "删除session失败", response2.Message)

}

func Test_UpdateSession(t *testing.T) {

	_, appCtx := SetupTestRouter(t)
	// defer cleanupDB(db)

	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)
	err := UpdateSession(appCtx, 1, "修改", 0)
	assert.Empty(t, err)

	cleanupDB(appCtx.DB)
	err1 := UpdateSession(appCtx, 2, "修改", 0)
	assert.NotEmpty(t, err1)
}

func TestGetConversation(t *testing.T) {

	_, appCtx := SetupTestRouter(t)
	assert.NoError(t, appCtx.DB.Create(&mockSession).Error)

	result, err := GetConversation(appCtx, 0)
	assert.Empty(t, result)
	assert.Equal(t, fmt.Errorf("sessionId is 0"), err)

	mockConversation := []model.Conversation{
		{
			Id:        1,
			SessionId: 1,
			Content:   "你好",
			Role:      "user",
		},
		{
			Id:        2,
			SessionId: 1,
			Content:   "你好，请问有什么可以帮您",
			Role:      "assistant",
		},
	}
	assert.NoError(t, appCtx.DB.Create(&mockConversation).Error)
	result, err = GetConversation(appCtx, 1)
	assert.NoError(t, err)
	assert.Equal(t, []map[string]string{
		{
			"speaker": "user",
			"content": "你好",
		},
		{
			"speaker": "assistant",
			"content": "你好，请问有什么可以帮您",
		},
	}, result)

	cleanupDB(appCtx.DB)
	result, err = GetConversation(appCtx, 1)
	assert.Equal(t, fmt.Errorf("查询对话列表失败"), err)
	assert.Empty(t, result)
}
