package model

type AssistantSession struct {
	Id          int `json:"id"`
	SessionId   int `json:"session_id"`
	AssistantId int `json:"assistant_id"`
}
