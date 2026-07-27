package result

type Codes struct {
	Message                map[uint]string
	Success                uint
	Failed                 uint
	RequestFailed          uint
	RobotAssistantIsExist  uint
	RobotAssistantNotExist uint
	ChooseAssistant        uint
	CreateFileFailed       uint
	SaveFiledFailed        uint
	CreateClientFailed     uint
}

// ApiCode 结构
var ApiCode = &Codes{
	Success:                200,
	Failed:                 501,
	RequestFailed:          502,
	RobotAssistantIsExist:  503,
	RobotAssistantNotExist: 504,
	ChooseAssistant:        505,
	CreateFileFailed:       506,
	SaveFiledFailed:        507,
	CreateClientFailed:     508,
}

// 状态信息初始化
func init() {
	ApiCode.Message = map[uint]string{
		ApiCode.Success:                "成功",
		ApiCode.Failed:                 "失败",
		ApiCode.RequestFailed:          "解析请求参数有误",
		ApiCode.RobotAssistantIsExist:  "该机器人助手已存在",
		ApiCode.RobotAssistantNotExist: "该机器人助手不存在",
		ApiCode.ChooseAssistant:        "请先选择机器人助手",
		ApiCode.CreateFileFailed:       "创建临时文件失败",
		ApiCode.SaveFiledFailed:        "保存文件失败",
		ApiCode.CreateClientFailed:     "初始化客户端失败",
	}
}

func (c *Codes) GetMessage(code uint) string {

	message, ok := c.Message[code]
	if !ok {
		return ""
	}
	return message
}
