package appContext

import (
	"context"
	bailian20231229 "github.com/alibabacloud-go/bailian-20231229/v2/client"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"voice-agent-6/config"
	"voice-agent-6/model/signaling"
)

type AppContext struct {
	Log             *logrus.Logger
	DB              *gorm.DB
	KnowledgeClient *bailian20231229.Client
	Config          *config.Config
	Ctx             context.Context
	Option          signaling.ClientOption
}
