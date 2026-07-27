package api

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
	"voice-agent-6/appContext"
	"voice-agent-6/model"
	"voice-agent-6/result"
	"voice-agent-6/utils"
)

// AddRobotAss
func AddRobotAss(c *gin.Context, appCtx *appContext.AppContext) {
	var dto model.AddRobotAssDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return

	}

	robotAss := GetRobotAssByName(dto.Name, appCtx)
	if robotAss.Id > 0 && robotAss.Character == dto.Character {
		result.Failed(c, int(result.ApiCode.RobotAssistantIsExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantIsExist))
		return
	}

	robotAss = model.RobotAssistant{
		Name:        dto.Name,
		AvatarIndex: dto.AvatarIndex,
		Description: dto.Description,
		Character:   dto.Character,
		Voice:       "601003",
		Rate:        1,
		CreatedAt:   utils.HTime{Time: time.Now()},
		UpdatedAt:   utils.HTime{Time: time.Now()},
	}

	if err := appCtx.DB.Create(&robotAss).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "添加机器人助手失败")
		return
	}
	result.Success(c, robotAss)
}

// GetRobotAssList
func GetRobotAssList(c *gin.Context, appCtx *appContext.AppContext) {
	var robotAssList []model.RobotAssistant
	if err := appCtx.DB.Model(&model.RobotAssistant{}).Order("created_at desc").Find(&robotAssList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取机器人助手列表失败")
		return
	}
	result.Success(c, robotAssList)
}

// GetRobotAssById
func GetRobotAssById(c *gin.Context, appCtx *appContext.AppContext) {
	Id, err := strconv.Atoi(c.Query("id"))
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	var robotAss model.RobotAssistant
	if err := appCtx.DB.Model(&model.RobotAssistant{}).Where("id = ?", Id).First(&robotAss).Error; err != nil {
		result.Failed(c, int(result.ApiCode.RobotAssistantNotExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantNotExist))
		return
	}
	result.Success(c, robotAss)
}

// UpdateRobotAss
func UpdateRobotAss(c *gin.Context, appCtx *appContext.AppContext) {
	var dto model.UpdateRobotAssDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	if err := appCtx.DB.First(&model.RobotAssistant{Id: dto.Id}).Error; err != nil {
		result.Failed(c, int(result.ApiCode.RobotAssistantNotExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantNotExist))
		return
	}

	robotAss := GetRobotAssByName(dto.Name, appCtx)
	if robotAss.Id > 0 && robotAss.Id != dto.Id && robotAss.Character == dto.Character && robotAss.Description == dto.Description {
		result.Failed(c, int(result.ApiCode.RobotAssistantIsExist), result.ApiCode.GetMessage(result.ApiCode.RobotAssistantIsExist))
		return
	}

	robotAssUpdate := model.RobotAssistant{
		Name:        dto.Name,
		Description: dto.Description,
		Character:   dto.Character,
		AvatarIndex: dto.AvatarIndex,
		UpdatedAt:   utils.HTime{Time: time.Now()},
	}

	err := appCtx.DB.Model(&model.RobotAssistant{}).
		Select("name", "avatar_index", "description", "character", "updated_at").
		Where("id = ?", dto.Id).
		Updates(robotAssUpdate).Error

	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "更新机器人助手失败")
	}

	result.Success(c, true)
}

// UpdateAssistantVoice
func UpdateAssistantVoice(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		Id    int     `json:"assistantId"`
		Rate  float32 `json:"rate"`
		Voice string  `json:"voice"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	robotAss := model.RobotAssistant{
		Voice: request.Voice,
		Rate:  request.Rate,
	}

	err := appCtx.DB.Model(&model.RobotAssistant{}).
		Select("voice", "rate").
		Where("id = ?", request.Id).
		Updates(robotAss).Error
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "更新音色语速失败")
		return
	}
	result.Success(c, true)
}

// DeleteRobotAss
func DeleteRobotAss(c *gin.Context, appCtx *appContext.AppContext) {
	Id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
	}

	if err := appCtx.DB.Delete(&model.RobotAssistant{}, Id).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "删除机器人助手失败")
		return
	}

	var sessionIdList []int
	if err := appCtx.DB.Model(&model.Session{}).Where("robot_assistant_id = ?", Id).Pluck("id", &sessionIdList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取session失败")
		return
	}

	//删除会话记录
	if len(sessionIdList) != 0 {
		if err := appCtx.DB.Where("robot_assistant_id = ?", Id).Delete(&model.Session{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "删除会话失败")
			return
		}

		if err := appCtx.DB.Where("session_id in ?", sessionIdList).Delete(&model.Conversation{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "删除会话记录失败")
			return
		}
	}

	//解绑知识库
	var count int64
	if err := appCtx.DB.Model(&model.RobotKnowledge{}).Where("robot_id = ?", Id).Count(&count).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "查询知识库失败")
		return
	}

	if count > 0 {
		if err := appCtx.DB.Where("robot_id = ?", Id).Delete(&model.RobotKnowledge{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "解绑知识库失败")
			return
		}
	}

	result.Success(c, true)
}

// 根据name获取robotAss
func GetRobotAssByName(name string, appCtx *appContext.AppContext) (robotAss model.RobotAssistant) {
	if name == "" {
		return
	}
	if err := appCtx.DB.Model(&model.RobotAssistant{}).Where("name = ?", name).First(&robotAss).Error; err != nil {
		appCtx.Log.Info("该列表中在暂无该其机器人", err)
	}
	return robotAss
}

// 根据id 查询机器人的人设
func GetCharacterById(robotId int, appCtx *appContext.AppContext) string {
	var robotAssistant model.RobotAssistant
	if err := appCtx.DB.Where("id = ?", robotId).First(&robotAssistant).Error; err != nil {
		appCtx.Log.Info("该列表中在暂无该其机器人", err)
		return ""
	}
	return robotAssistant.Character
}

func GetRobotAssistantById(robotId int, appCtx *appContext.AppContext) model.RobotAssistant {
	var robotAssistant model.RobotAssistant
	if err := appCtx.DB.Where("id = ?", robotId).First(&robotAssistant).Error; err != nil {
		appCtx.Log.Info("该列表中在暂无该其机器人", err)
		return model.RobotAssistant{}
	}
	return robotAssistant
}
