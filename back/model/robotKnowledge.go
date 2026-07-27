package model

import "voice-agent-6/utils"

type Knowledge struct {
	//Id                   int    `json:"id" gorm:"primary_key"`
	IndexId              string      `json:"id" gorm:"primary_key"`
	KnowledgeName        string      `json:"knowledgeName"`
	KnowledgeDescription string      `json:"knowledgeDescription"`
	CreatedAt            utils.HTime `json:"created_at"`
	UpdatedAt            utils.HTime `json:"updated_at"`
}

type RobotKnowledge struct {
	Id          int    `json:"id" gorm:"primary_key"`
	RobotId     int    `json:"robotId"`
	KnowledgeId string `json:"knowledgeId"`
	//KnowledgeName        string `json:"knowledgeName"`
	//KnowledgeDescription string `json:"knowledgeDescription"`
}

//type RobotKnowledge struct {
//	Id                   int    `json:"id" gorm:"primary_key"`
//	RobotId              int    `json:"robotId"`
//	KnowledgeId          string `json:"knowledgeId"`
//	KnowledgeName        string `json:"knowledgeName"`
//	KnowledgeDescription string `json:"knowledgeDescription"`
//}

type FileInfo struct {
	FileId      string      `json:"fileId" gorm:"primary_key"`
	FileName    string      `json:"fileName"`
	FileSize    int64       `json:"fileSize"`
	KnowledgeId string      `json:"knowledgeId"`
	CreatedAt   utils.HTime `json:"created_at"`
	UpdatedAt   utils.HTime `json:"updated_at"`
}

type KnowledgeVO struct {
	RobotIdList          []int      `json:"robotIdList"`
	KnowledgeId          string     `json:"knowledgeId"`
	KnowledgeName        string     `json:"knowledgeName"`
	KnowledgeDescription string     `json:"knowledgeDescription"`
	DocumentInfo         []FileInfo `json:"documentInfo"`
}

//type KnowledgeFile struct {
//	Id          int    `json:"id" gorm:"primary_key"`
//	KnowledgeId string `json:"knowledgeId"`
//	FileId      string `json:"fileId"`
//	FileName    string `json:"fileName"`
//}
