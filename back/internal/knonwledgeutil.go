package internal

import (
	"fmt"
	"github.com/alibabacloud-go/tea/tea"
	"strings"
	"voice-agent-6/appContext"
	"voice-agent-6/knowledgeRAG"
	"voice-agent-6/model"
)

func SearchKnowledge(appCtx *appContext.AppContext, robotId int, query string, resultChan *chan string, errChan *chan error) {
	var robotKnowledges []model.RobotKnowledge
	if err := appCtx.DB.Where("robot_id = ?", robotId).Find(&robotKnowledges).Error; err != nil {
		appCtx.Log.Info("查询机器人知识库Id失败", err)
		*resultChan <- ""
		*errChan <- err
		return
		//return "", err
	}
	//if len(robotKnowledges) == 0 {
	//	appCtx.Log.Info("未检索到相关知识库")
	//	//return "", nil
	//	*resultChan <- ""
	//	*errChan <- nil
	//	return
	//}

	var contextFragments []string
	for _, robotKnowledge := range robotKnowledges {
		dataId := robotKnowledge.KnowledgeId
		response, err := knowledgeRAG.RetrieveIndex(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, dataId, query)
		if err != nil {
			appCtx.Log.Error("查询机器人知识库失败", err)
			continue
		}
		if response != nil && response.Body != nil && response.Body.Data != nil {
			for i, node := range response.Body.Data.Nodes {
				// 拼接每一段知识（编号+内容）
				content := fmt.Sprintf("【知识片段%d】：%s", i+1, tea.StringValue(node.Text))
				contextFragments = append(contextFragments, content)
			}
		}
	}

	if len(contextFragments) == 0 {
		appCtx.Log.Info("未检索到相关知识")
		*resultChan <- ""
		*errChan <- nil
		return
		//return "", nil
	}

	// 构建大模型 prompt
	knowledgeContext := strings.Join(contextFragments, "\n\n")
	prompt := fmt.Sprintf(
		"你是一个专业助手，请根据以下知识内容回答用户问题。\n\n%s\n\n用户提问：%s\n\n请基于上述知识给出专业、准确的回复，可以不用那么死板，让自己的话术更多样一点，不要根据给出的参数全部说出来，根据用户的需要着重提供帮助",
		knowledgeContext, query,
	)
	*resultChan <- prompt
	*errChan <- nil
	return
	//return prompt, nil
}
