package model

import "voice-agent-6/utils"

type Conversation struct {
	Id        int         `json:"id"`
	SessionId int         `json:"sessionId"`
	MessageId string      `json:"messageId"`
	Role      string      `json:"role"`
	Content   string      `json:"content"`
	CreatedAt utils.HTime `json:"created_at"`
}
