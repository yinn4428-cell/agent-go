package model

import "voice-agent-6/utils"

type Session struct {
	Id               int         `json:"id" gorm:"primary_key"`
	RobotAssistantId int         `json:"robotAssistantId"`
	Status           string      `json:"status"` //calling(通话中)ended(挂断)
	SessionTittle    string      `json:"sessionTittle"`
	IsError          int         `json:"isError"` //0:正常 1:异常
	StartTime        utils.HTime `json:"start_time"`
	EndTime          utils.HTime `json:"end_time"`
}
