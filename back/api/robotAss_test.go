package api

import (
	"bytes"
	"context"
	"encoding/json"

	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"voice-agent-6/appContext"
	"voice-agent-6/config"
	"voice-agent-6/model"
	"voice-agent-6/result"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type CommonResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

var mock_robotAssistant = []model.RobotAssistant{
	{
		Name:        "RobotA",
		AvatarIndex: 1,
		Description: "我是文本小助手，每句话的后面都要加一个喵~",
		Character:   "活泼",
	},
	{
		Name:        "RobotB",
		AvatarIndex: 2,
		Description: "我是文本小助手，阳光开朗",
		Character:   "开朗",
	},
	{
		Name:        "RobotC",
		AvatarIndex: 3,
		Description: "我是文本小助手，我尽力解答问题",
		Character:   "忧郁",
	},
	{
		Name:        "RobotD",
		AvatarIndex: 4,
		Description: "我是文本小助手，别惹我",
		Character:   "疯子",
	},
}

func SetupTestRouter(t *testing.T) (*gin.Engine, *appContext.AppContext) {
	// 使用 SQLite 内存数据库
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("数据库初始化失败: %v", err)
	}
	//config初始化
	configInit, err := config.ConfigInit("../config.yaml")
	if err != nil {
		t.Fatalf("配置初始化失败: %v", err)
	}
	//初始化log
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	// 自动迁移表（根据你的模型来，比如 RobotAssistant）
	// &model.User{},&model.VerificationCode{}
	err = db.AutoMigrate(&model.RobotAssistant{}, &model.Session{}, &model.Conversation{}, &model.RobotKnowledge{}, &model.Knowledge{})
	if err != nil {
		t.Fatalf("自动迁移失败: %v", err)
	}
	//初始化context
	ctx, _ := context.WithCancel(context.Background())
	// 构造 AppContext
	appCtx := &appContext.AppContext{
		DB:     db,
		Log:    logger,
		Ctx:    ctx,
		Config: configInit,
	}
	//设置启动模式
	gin.SetMode(gin.DebugMode) // 直接设置为 test 模式
	router := gin.Default()
	apiRobotAssRouterGroup := router.Group("/api/robotAssistant")
	{
		apiRobotAssRouterGroup.GET("/list", func(c *gin.Context) {
			GetRobotAssList(c, appCtx)
		})
		apiRobotAssRouterGroup.POST("/add", func(c *gin.Context) {
			AddRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.PUT("/update", func(c *gin.Context) {
			UpdateRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.GET("/info", func(c *gin.Context) {
			GetRobotAssById(c, appCtx)
		})
		apiRobotAssRouterGroup.DELETE("/delete/:id", func(c *gin.Context) {
			DeleteRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.PUT("/update/voice", func(c *gin.Context) {
			UpdateAssistantVoice(c, appCtx)
		})
	}

	apiSessionRouterGroup := router.Group("/api/session")
	{
		apiSessionRouterGroup.GET("/list", func(c *gin.Context) {
			GetSessionList(c, appCtx)
		})
		apiSessionRouterGroup.GET("/info", func(c *gin.Context) {
			GetConversationList(c, appCtx)
		})
		apiSessionRouterGroup.DELETE("/delete/:sessionId", func(c *gin.Context) {
			DeleteSession(c, appCtx)
		})
	}

	apiLLMRouterGroup := router.Group("/api/llm")
	{
		apiLLMRouterGroup.POST("/debug", func(c *gin.Context) {
			LLMAnswer(c, appCtx)
		})
	}

	return router, appCtx
}

func TestAddRobotAss(t *testing.T) {
	r, c := SetupTestRouter(t)

	payload := map[string]interface{}{
		"name":        "RobotA",
		"avatarIndex": 2,
		"description": "我是文本小助手，每句话的后面都要加一个喵~",
		"character":   "活泼开朗",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/robotAssistant/add", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var res CommonResponse[model.RobotAssistant]
	err := json.Unmarshal(w.Body.Bytes(), &res)
	t.Log("response body", res.Data)
	assert.NoError(t, err)
	assert.Equal(t, "RobotA", res.Data.Name)
	assert.Equal(t, 2, res.Data.AvatarIndex)
	assert.Equal(t, int(result.ApiCode.Success), res.Code)

	req1 := httptest.NewRequest("POST", "/api/robotAssistant/add", nil)
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	var res1 CommonResponse[model.RobotAssistant]
	err1 := json.Unmarshal(w1.Body.Bytes(), &res1)
	t.Log("response body", res1.Data)
	assert.NoError(t, err1)
	assert.Equal(t, int(result.ApiCode.RequestFailed), res1.Code)

	req3 := httptest.NewRequest("POST", "/api/robotAssistant/add", bytes.NewBuffer(body))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	assert.Equal(t, int(result.ApiCode.RobotAssistantIsExist), w3.Code)

	var res3 CommonResponse[model.RobotAssistant]
	err3 := json.Unmarshal(w3.Body.Bytes(), &res3)
	t.Log("response body", res3.Data)
	assert.NoError(t, err3)
	assert.Equal(t, int(result.ApiCode.RobotAssistantIsExist), res3.Code)

	cleanupDB(c.DB)
	req4 := httptest.NewRequest("POST", "/api/robotAssistant/add", bytes.NewBuffer(body))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)

	assert.Equal(t, int(result.ApiCode.Failed), w4.Code)

	var res4 CommonResponse[model.RobotAssistant]
	err4 := json.Unmarshal(w4.Body.Bytes(), &res4)
	t.Log("response body", res4.Data)
	assert.NoError(t, err4)
	assert.Equal(t, int(result.ApiCode.Failed), res4.Code)

}

func TestDeleteRobotAss(t *testing.T) {
	r, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	assert.NoError(t, err)

	//发送参数错误delete请求
	req := httptest.NewRequest("DELETE", "/api/robotAssistant/delete/12a", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var res CommonResponse[model.RobotAssistant]
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, int(result.ApiCode.RequestFailed), w.Code)

	//发送参数正常的delete请求
	req1 := httptest.NewRequest("DELETE", "/api/robotAssistant/delete/1", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	var res1 CommonResponse[model.RobotAssistant]
	json.Unmarshal(w1.Body.Bytes(), &res1)
	assert.Equal(t, http.StatusOK, w1.Code)
	assert.Equal(t, int(result.ApiCode.Success), res1.Code)
	//验证数据库里已经删掉了
	var count int64
	appCtx.DB.Model(&model.RobotAssistant{}).Where("id = ?", 1).Count(&count)
	assert.Equal(t, int64(0), count)

	cleanupDB(appCtx.DB)
	req2 := httptest.NewRequest("DELETE", "/api/robotAssistant/delete/2", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	var res2 CommonResponse[model.RobotAssistant]
	json.Unmarshal(w2.Body.Bytes(), &res2)
	assert.Equal(t, int(result.ApiCode.Failed), w2.Code)
	assert.Equal(t, int(result.ApiCode.Failed), res2.Code)
}

func TestGetCharacterById(t *testing.T) {
	_, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	defer cleanupDB(appCtx.DB)
	assert.NoError(t, err)

	res := GetCharacterById(1, appCtx)
	assert.Equal(t, mock_robotAssistant[0].Character, res)

	res = GetCharacterById(5, appCtx)
	assert.Equal(t, "", res)
}

func TestGetRobotAssById(t *testing.T) {
	r, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	defer cleanupDB(appCtx.DB)
	assert.NoError(t, err)

	params := url.Values{}
	params.Add("id", strconv.Itoa(1))

	req := httptest.NewRequest("GET", "/api/robotAssistant/info?"+params.Encode(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var res CommonResponse[model.RobotAssistant]
	err = json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.Equal(t, mock_robotAssistant[0].Name, res.Data.Name)

	req1 := httptest.NewRequest("GET", "/api/robotAssistant/info", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	assert.Equal(t, int(result.ApiCode.RequestFailed), w1.Code)
	var res1 CommonResponse[model.RobotAssistant]
	err = json.Unmarshal(w1.Body.Bytes(), &res1)
	assert.NoError(t, err)
	assert.Equal(t, int(result.ApiCode.RequestFailed), res1.Code)

	req2 := httptest.NewRequest("GET", "/api/robotAssistant/info?id=5", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, int(result.ApiCode.RobotAssistantNotExist), w2.Code)
	var res2 CommonResponse[model.RobotAssistant]
	err = json.Unmarshal(w2.Body.Bytes(), &res2)
	assert.NoError(t, err)
	assert.Equal(t, int(result.ApiCode.RobotAssistantNotExist), res2.Code)
}

func TestGetRobotAssByName(t *testing.T) {
	_, appCtx := SetupTestRouter(t)

	robot := model.RobotAssistant{
		Name:        "robotE",
		AvatarIndex: 4,
		Description: "按名字查询",
		Character:   "自信",
	}
	err := appCtx.DB.Create(&robot).Error
	defer cleanupDB(appCtx.DB)
	assert.NoError(t, err)
	res := GetRobotAssByName(robot.Name, appCtx)
	assert.Equal(t, robot.Description, res.Description)

	res = GetRobotAssByName("", appCtx)
	assert.Empty(t, res)

	res = GetRobotAssByName("不存在的机器人", appCtx)
	assert.Empty(t, res)
}

func TestGetRobotAssList(t *testing.T) {
	r, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	assert.NoError(t, err)

	req := httptest.NewRequest("GET", "/api/robotAssistant/list", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var res CommonResponse[[]model.RobotAssistant]
	err = json.Unmarshal(w.Body.Bytes(), &res)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(res.Data), 4)
	assert.Equal(t, int(result.ApiCode.Success), res.Code)

	cleanupDB(appCtx.DB)
	req1 := httptest.NewRequest("GET", "/api/robotAssistant/list", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	assert.Equal(t, int(result.ApiCode.Failed), w1.Code)
	var res1 CommonResponse[[]model.RobotAssistant]
	json.Unmarshal(w1.Body.Bytes(), &res1)
	assert.Equal(t, int(result.ApiCode.Failed), res1.Code)
}

func TestUpdateRobotAss(t *testing.T) {
	r, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	assert.NoError(t, err)

	// 更新内容
	updatePayload := map[string]interface{}{
		"id":          1,
		"name":        "robotZ",
		"avatarIndex": 4,
		"description": "你是一个快乐的小青蛙",
		"character":   "快乐",
	}
	body, _ := json.Marshal(updatePayload)
	req := httptest.NewRequest("PUT", "/api/robotAssistant/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	// 查询确认是否更新
	var updated model.RobotAssistant
	err = appCtx.DB.First(&updated, 1).Error
	assert.NoError(t, err)
	assert.Equal(t, "你是一个快乐的小青蛙", updated.Description)
	assert.Equal(t, 4, updated.AvatarIndex)

	req = httptest.NewRequest("PUT", "/api/robotAssistant/update", nil)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, int(result.ApiCode.RequestFailed), w.Code)
	var res CommonResponse[model.RobotAssistant]
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, int(result.ApiCode.RequestFailed), res.Code)

	updatePayload = map[string]interface{}{
		"id":          123,
		"name":        "robotZ",
		"avatarIndex": 4,
		"description": "你是一个快乐的小青蛙",
		"character":   "快乐",
	}
	body, _ = json.Marshal(updatePayload)
	req = httptest.NewRequest("PUT", "/api/robotAssistant/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, int(result.ApiCode.RobotAssistantNotExist), w.Code)
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, int(result.ApiCode.RobotAssistantNotExist), res.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RobotAssistantNotExist), res.Message)

	updatePayload = map[string]interface{}{
		"id":          4,
		"name":        "RobotC",
		"avatarIndex": 3,
		"description": "我是文本小助手，我尽力解答问题",
		"character":   "忧郁",
	}
	body, _ = json.Marshal(updatePayload)
	req = httptest.NewRequest("PUT", "/api/robotAssistant/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, int(result.ApiCode.RobotAssistantIsExist), w.Code)
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, int(result.ApiCode.RobotAssistantIsExist), res.Code)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RobotAssistantIsExist), res.Message)

	cleanupDB(appCtx.DB)
}

func TestGetRobotAssistantById(t *testing.T) {
	_, appCtx := SetupTestRouter(t)
	err := appCtx.DB.Create(&mock_robotAssistant).Error
	assert.NoError(t, err)
	res := GetRobotAssistantById(1, appCtx)
	assert.Equal(t, res.Description, mock_robotAssistant[0].Description)
	assert.Equal(t, res.Name, mock_robotAssistant[0].Name)
	assert.Equal(t, res.Id, mock_robotAssistant[0].Id)

	res = GetRobotAssistantById(155, appCtx)
	assert.Equal(t, res, model.RobotAssistant{})
}

func TestUpdateRobotAssistantVoice(t *testing.T) {
	r, appCtx := SetupTestRouter(t)

	err := appCtx.DB.Create(&mock_robotAssistant).Error
	assert.NoError(t, err)

	// 更新内容
	updatePayload := map[string]interface{}{
		"assistantId": 1,
		"rate":        1.0,
		"voice":       "mock_voice",
	}
	body, _ := json.Marshal(updatePayload)
	req := httptest.NewRequest("PUT", "/api/robotAssistant/update/voice", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	// 查询确认是否更新
	var updated model.RobotAssistant
	err = appCtx.DB.First(&updated, 1).Error
	assert.NoError(t, err)
	assert.Equal(t, "mock_voice", updated.Voice)
	assert.Equal(t, float32(1.0), updated.Rate)

	var res CommonResponse[bool]
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, true, res.Data)
	assert.Equal(t, int(result.ApiCode.Success), res.Code)

	req = httptest.NewRequest("PUT", "/api/robotAssistant/update/voice", nil)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, int(result.ApiCode.RequestFailed), w.Code)
	// 查询确认是否更新
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, result.ApiCode.GetMessage(result.ApiCode.RequestFailed), res.Message)
	assert.Equal(t, int(result.ApiCode.RequestFailed), res.Code)

	cleanupDB(appCtx.DB)
	req = httptest.NewRequest("PUT", "/api/robotAssistant/update/voice", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, int(result.ApiCode.Failed), w.Code)
	// 查询确认是否更新
	json.Unmarshal(w.Body.Bytes(), &res)
	assert.Equal(t, "更新音色语速失败", res.Message)
	assert.Equal(t, int(result.ApiCode.Failed), res.Code)
}
