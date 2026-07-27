package model

import "voice-agent-6/utils"

type RobotAssistant struct {
	Id          int         `json:"id" gorm:"primary_key"`
	AvatarIndex int         `json:"avatarIndex"`
	Name        string      `json:"name" gorm:"NOT NULL"`
	Description string      `json:"description"`
	Character   string      `json:"character"`
	Voice       string      `json:"voice"`
	Rate        float32     `json:"rate"`
	CreatedAt   utils.HTime `json:"created_at"`
	UpdatedAt   utils.HTime `json:"updated_at"`
}

type AddRobotAssDto struct {
	AvatarIndex int    `json:"avatarIndex"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Character   string `json:"character"`
}

type UpdateRobotAssDto struct {
	Id          int    `json:"id"`
	AvatarIndex int    `json:"avatarIndex"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Character   string `json:"character"`
}
