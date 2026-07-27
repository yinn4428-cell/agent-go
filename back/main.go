package main

import (
	"context"
	"fmt"
	"voice-agent-6/appContext"
	"voice-agent-6/config"
	"voice-agent-6/core"
	"voice-agent-6/knowledgeRAG"
	"voice-agent-6/model"
	"voice-agent-6/router"
)

func main() {
	//config初始化
	configInit, err := config.ConfigInit("./config.yaml")

	//初始化logger
	log := core.InitLogger(configInit.Logger)

	//初始化数据库
	db, err := core.MysqlInit(configInit.Mysql)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	//自动迁移数据库
	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("数据库自动迁移失败: %v", err)
	}

	//初始化context
	ctx, _ := context.WithCancel(context.Background())

	//初始化云百炼客户端
	//初始化客户端
	client, err := knowledgeRAG.CreateClient(configInit.KnowledgeRAG.AccessKeyId, configInit.KnowledgeRAG.AccessKeySecret)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	appCxt := &appContext.AppContext{
		Log:             log,
		DB:              db,
		Config:          configInit,
		Ctx:             ctx,
		KnowledgeClient: client,
		Option:          core.OptionInit(),
	}

	//初始化code信息
	//result.CodeInit()

	//handleAudio.PlayAudio()

	//初始化路由
	router := router.InitRouter(appCxt)
	address := fmt.Sprintf("%s:%d", configInit.System.Host, configInit.System.Port)
	log.Infof("[server]启动服务: %s", address)
	router.Run(address)

	// Create media handler
	//mediaHandler, err := NewMediaHandler(ctx)
	//if err != nil {
	//	global.Log.Fatalf("Failed to create media handler: %v", err)
	//}
	//defer mediaHandler.Stop()
}
