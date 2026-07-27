package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"voice-agent-6/model/llm"
	"voice-agent-6/result"

	"voice-agent-6/model"
	"voice-agent-6/utils"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

var mockDebugLLMDto = &llm.DebugLLMDto{
	RobotId: 1,
	Text:    "你好，你是好人吗？",
}

func TestLLMAnswer_Success(t *testing.T) {

	r, appCtx := SetupTestRouter(t)
	defer cleanupDB(appCtx.DB)

	robotAssistant := &model.RobotAssistant{
		Id:          1,
		AvatarIndex: 1,
		Character:   "我是一个热心博学的助手",
		Description: "这是一个测试机器人",
		Name:        "测试机器人",
		UpdatedAt:   utils.HTime{Time: time.Now()},
		CreatedAt:   utils.HTime{Time: time.Now()},
	}

	assert.NoError(t, appCtx.DB.Create(robotAssistant).Error)

	requestBody, _ := json.Marshal(mockDebugLLMDto)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/llm/debug",
		bytes.NewBuffer(requestBody),
	)
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var response struct {
		Code    int    `json:"code"`
		Data    any    `json:"data"`
		Message string `json:"message"`
	}
	assert.NoError(t, json.Unmarshal(resp.Body.Bytes(), &response))

	assert.Equal(t, int(result.ApiCode.Success), response.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.Success), response.Message)
	assert.NotEmpty(t, response.Data)
}

func TestLLMAnswer_InvalidRequest(t *testing.T) {
	r, _ := SetupTestRouter(t)

	// 创建无效的请求（空body）
	req := httptest.NewRequest(http.MethodPost, "/api/llm/debug", nil)
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	assert.Equal(t, int(result.ApiCode.RequestFailed), resp.Code)
}

func TestLLMAnswer_RobotNotFound(t *testing.T) {
	r, appCtx := SetupTestRouter(t)
	defer cleanupDB(appCtx.DB)

	// 不创建机器人数据，直接请求
	requestBody, _ := json.Marshal(mockDebugLLMDto)
	req := httptest.NewRequest(http.MethodPost, "/api/llm/debug", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	assert.Equal(t, int(result.ApiCode.RobotAssistantNotExist), resp.Code)
}

// 清理测试数据库
func cleanupDB(db *gorm.DB) {
	db.Exec("DELETE FROM robot_assistants")
	db.Exec("DELETE FROM sessions")
	db.Exec("DELETE FROM conversations")
	db.Exec("DELETE FROM assistant_sessions")
	db.Exec("DELETE FROM robot_knowledges")
	// db.Exec("Delete FROM users")
	// db.Exec("DELETE FROM verifications")

	db.Exec("drop table robot_assistants")
	db.Exec("drop table sessions")
	db.Exec("drop table conversations")
	db.Exec("drop table assistant_sessions")
	db.Exec("drop table robot_knowledges")
	// db.Exec("drop table users")
	// db.Exec("drop table verifications")

}
