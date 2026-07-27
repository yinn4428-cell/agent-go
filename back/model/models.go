package model

import "gorm.io/gorm"

var allModel = []interface{}{
	&RobotAssistant{},
	&Session{},
	&Conversation{},
	&RobotKnowledge{},
	&FileInfo{},
	&Knowledge{},
	&RobotKnowledge{},
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(allModel...)
}
