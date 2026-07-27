package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
	"voice-agent-6/api"
	"voice-agent-6/appContext"
	"voice-agent-6/handler/handleConnect"
)

func InitRouter(appCtx *appContext.AppContext) *gin.Engine {
	//设置启动模式
	//gin.SetMode(appCtx.Config.System.Env)
	gin.SetMode("debug")
	router := gin.Default()
	// 使用 cors 中间件
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://127.0.0.1:3000", "http://localhost:3000"}, // 只允许特定域名
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	register(router, appCtx)

	return router
}

func register(router *gin.Engine, appCtx *appContext.AppContext) {

	router.GET("/ws", func(c *gin.Context) {
		handleConnect.HandleWS(c, appCtx)
	})

	apiRobotAssRouterGroup := router.Group("/api/robotAssistant")
	{
		apiRobotAssRouterGroup.GET("/list", func(c *gin.Context) {
			api.GetRobotAssList(c, appCtx)
		})
		apiRobotAssRouterGroup.POST("/add", func(c *gin.Context) {
			api.AddRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.PUT("/update", func(c *gin.Context) {
			api.UpdateRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.GET("/info", func(c *gin.Context) {
			api.GetRobotAssById(c, appCtx)
		})
		apiRobotAssRouterGroup.DELETE("/delete/:id", func(c *gin.Context) {
			api.DeleteRobotAss(c, appCtx)
		})
		apiRobotAssRouterGroup.PUT("/update/voice", func(c *gin.Context) {
			api.UpdateAssistantVoice(c, appCtx)
		})
	}

	apiKnowledgeGroup := router.Group("/api/knowledge")
	{
		apiKnowledgeGroup.POST("/uploadFile", func(c *gin.Context) {
			api.UploadFileHandler(c, appCtx)
		})
		apiKnowledgeGroup.POST("/create", func(c *gin.Context) {
			api.CreateKnowledgeHandler(c, appCtx)
		})
		apiKnowledgeGroup.PUT("/updateFile", func(c *gin.Context) {
			api.UpdateFile(c, appCtx)
		})
		apiKnowledgeGroup.PUT("/updateKnowledge", func(c *gin.Context) {
			api.UpdateKnowledge(c, appCtx)
		})
		apiKnowledgeGroup.POST("/selectById/withFile", func(c *gin.Context) {
			api.SelectKnowledgeByRobotIdWithFile(c, appCtx)
		})
		apiKnowledgeGroup.GET("/list/withFile", func(c *gin.Context) {
			api.SelectKnowledgeListWithFiles(c, appCtx)
		})
		apiKnowledgeGroup.DELETE("/deleteFile", func(c *gin.Context) {
			api.DeleteFile(c, appCtx)
		})
		apiKnowledgeGroup.DELETE("/deleteKnowledge", func(c *gin.Context) {
			api.DeleteKnowledge(c, appCtx)
		})
		apiKnowledgeGroup.POST("/bind", func(c *gin.Context) {
			api.BindKnowledge(c, appCtx)
		})
		apiKnowledgeGroup.POST("/unbind", func(c *gin.Context) {
			api.UnbindKnowledge(c, appCtx)
		})
		apiKnowledgeGroup.POST("/select/fileList", func(c *gin.Context) {
			api.SelectFileListByKnowledgeId(c, appCtx)
		})
		apiKnowledgeGroup.GET("/updateRemoteKnowledge", func(c *gin.Context) {
			api.UpdateRemoteKnowledge(c, appCtx)
		})
		apiKnowledgeGroup.POST("/updateRobotKnowledge", func(c *gin.Context) {
			api.UpdateRobotKnowledge(c, appCtx)
		})

		apiKnowledgeGroup.PUT("/update/knowledgeInfo", func(c *gin.Context) {
			api.UpdateKnowledgeInfo(c, appCtx)
		})
	}

	apiSessionRouterGroup := router.Group("/api/session")
	{
		apiSessionRouterGroup.GET("/list", func(c *gin.Context) {
			api.GetSessionList(c, appCtx)
		})
		apiSessionRouterGroup.GET("/info", func(c *gin.Context) {
			api.GetConversationList(c, appCtx)
		})
		apiSessionRouterGroup.DELETE("/delete/:sessionId", func(c *gin.Context) {
			api.DeleteSession(c, appCtx)
		})
	}

	apiLLMRouterGroup := router.Group("/api/llm")
	{
		apiLLMRouterGroup.POST("/init", func(c *gin.Context) {
			api.LLMInit(c, appCtx)
		})
		apiLLMRouterGroup.POST("/debug", func(c *gin.Context) {
			api.LLMAnswer(c, appCtx)
		})
	}

}
