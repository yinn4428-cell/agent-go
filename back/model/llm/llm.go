package llm

type DebugLLMDto struct {
	RobotId int                 `json:"robotId"`
	Text    string              `json:"text"`
	Context []map[string]string `json:"context"`
}
