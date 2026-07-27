package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
	"voice-agent-6/appContext"
	"voice-agent-6/knowledgeRAG"
	"voice-agent-6/model"
	"voice-agent-6/result"
	"voice-agent-6/utils"
)

// 上传文件到阿里云百炼
func UploadFileHandler(c *gin.Context, appCtx *appContext.AppContext) {
	//filename := c.GetHeader("File-Name")
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
	}
	filename := header.Filename
	if filename == "" {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	//file := c.Request.Body

	// 提取文件后缀
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".tmp" // 没有后缀暂定先存默认.tmp
	}
	pattern := fmt.Sprintf("%s-*%s", filename, ext)

	tempFile, err := os.CreateTemp("", pattern)

	tempPath := tempFile.Name()
	out, err := os.Create(tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.CreateFileFailed), result.ApiCode.GetMessage(result.ApiCode.CreateFileFailed))
		return
	}
	//关闭文件
	defer out.Close()
	// 自动删除临时文件
	defer os.Remove(tempPath)
	if _, err := io.Copy(out, file); err != nil {
		result.Failed(c, int(result.ApiCode.SaveFiledFailed), result.ApiCode.GetMessage(result.ApiCode.SaveFiledFailed))
		return
	}

	// 计算 md5
	md5, err := knowledgeRAG.CalculateMD5(tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "生成md5失败")
		return
	}

	fileInfo, err := os.Stat(tempPath)
	if err != nil {
		if os.IsNotExist(err) {
			result.Failed(c, int(result.ApiCode.Failed), "文件不存在")
		} else {
			result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
		}
		return
	}
	fileSize := fileInfo.Size()
	appCtx.Log.Info("文件大小,fileSize: ", fileSize)

	//申请上传租约
	leaseResp, err := knowledgeRAG.ApplyLease(appCtx.KnowledgeClient, "default", filename, md5, strconv.FormatInt(fileInfo.Size(), 10), appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "上传租约失败")
		return
	}

	preSignedUrl := *leaseResp.Body.Data.Param.Url
	headersData := leaseResp.Body.Data.Param.Headers
	jsonStr, err := json.Marshal(headersData)
	if err != nil {
		fmt.Println("序列化失败:", err)
	}
	var headers map[string]string
	// 反序列化
	err = json.Unmarshal(jsonStr, &headers)
	if err != nil {
		fmt.Println("解析失败:", err)
		return
	}

	err = knowledgeRAG.UploadFile(preSignedUrl, headers, tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "上传文件失败")
		return
	}

	leaseId := *leaseResp.Body.Data.FileUploadLeaseId
	addFile, err := knowledgeRAG.AddFile(appCtx.KnowledgeClient, leaseId, "DASHSCOPE_DOCMIND", "default", appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "添加文件失败")
		return
	}
	fileId := tea.StringValue(addFile.Body.Data.FileId)
	for {

		select {
		case <-c.Request.Context().Done():
			appCtx.Log.Info("客户端已断开连接，停止文档解析状态检查")
			return
		default:
		}

		//查看文档解析状态
		describeResponse, err := knowledgeRAG.DescribeFile(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, fileId)
		if err != nil {
			appCtx.Log.Info("查看文档解析状态失败")
			result.Failed(c, int(result.ApiCode.RequestFailed), "查看文档解析状态失败")
		}
		appCtx.Log.Info("查看文档解析状态成功", describeResponse)

		status := tea.StringValue(describeResponse.Body.Data.Status)
		fmt.Printf("当前文档状态：%s\n", status)

		if status == "INIT" {
			fmt.Println("文档待解析，请稍候...")
		} else if status == "PARSING" {
			fmt.Println("文档解析中，请稍候...")
		} else if status == "PARSE_SUCCESS" {
			fmt.Println("文档解析完成！")
			break
		} else {
			fmt.Printf("未知的文档状态：%s，请联系技术支持。\n", status)
			result.Failed(c, int(result.ApiCode.Failed), fmt.Sprintf("未知的文档状态：%s，请联系技术支持。\n", status))
		}
		time.Sleep(1 * time.Second)
	}

	go func() {
		fileInfo := model.FileInfo{
			FileId:    fileId,
			FileName:  filename,
			FileSize:  fileSize,
			CreatedAt: utils.HTime{Time: time.Now()},
			UpdatedAt: utils.HTime{Time: time.Now()},
		}
		if err := appCtx.DB.Create(&fileInfo).Error; err != nil {
			//appCtx.Log.Info("保存文件信息失败")
			result.Failed(c, int(result.ApiCode.Failed), "保存文件信息失败")
			return
		}
		appCtx.Log.Info("保存文件信息成功")
	}()

	//var response struct{
	//	FileId string `json:"fileId"`
	//	FileName string `json:"fileName"`
	//}
	//response.FileId = fileId
	//response.FileName = filename

	result.Success(c, fileId)
}

// 创建索引并绑定到机器人
func CreateKnowledgeHandler(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId     int    `json:"robotId"`
		FileId      string `json:"fileId"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	index, err := knowledgeRAG.CreateIndex(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, request.FileId, request.Name, request.Description, "unstructured", "DATA_CENTER_FILE", "BUILT_IN")
	if err != nil {
		appCtx.Log.Info("创建索引失败")
		return
	}

	appCtx.Log.Info("创建索引成功", index)

	indexId := tea.StringValue(index.Body.Data.Id)

	go func() {
		//robotKnowledge := model.RobotKnowledge{
		//	RobotId:     request.RobotId,
		//	KnowledgeId: indexId,
		//	//KnowledgeDescription: request.Description,
		//	//KnowledgeName:        request.Name,
		//}
		//if err := appCtx.DB.Create(&robotKnowledge).Error; err != nil {
		//	//appCtx.Log.Info("机器人绑定知识库失败")
		//	result.Failed(c, int(result.ApiCode.Failed), "机器人绑定知识库失败")
		//	return
		//}
		//
		//if err := appCtx.DB.Model(&model.FileInfo{}).Where("file_id = ?", request.FileId).Update("knowledge_id", indexId).Error; err != nil {
		//	result.Failed(c, int(result.ApiCode.Failed), "更新文件知识库ID失败")
		//	return
		//}

		knowledge := model.Knowledge{
			IndexId:              indexId,
			KnowledgeName:        request.Name,
			KnowledgeDescription: request.Description,
			CreatedAt:            utils.HTime{Time: time.Now()},
			UpdatedAt:            utils.HTime{Time: time.Now()},
		}
		if err := appCtx.DB.Create(knowledge).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "知识库创建失败")
			return
		}

		robotKnowledge := model.RobotKnowledge{
			KnowledgeId: indexId,
			RobotId:     request.RobotId,
		}

		if err := appCtx.DB.Create(&robotKnowledge).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "机器人绑定知识库失败")
			return
		}

		if err := appCtx.DB.Model(&model.FileInfo{}).Where("file_id = ?", request.FileId).Update("knowledge_id", indexId).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "更新文件知识库ID失败")
			return
		}

	}()

	submitIndex, err := knowledgeRAG.SubmitIndex(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, indexId)
	if err != nil {
		appCtx.Log.Info("提交索引失败")
		return
	}

	jobId := *submitIndex.Body.Data.Id

	for {
		getIndexJobStatusResponse, err := knowledgeRAG.GetIndexJobStatus(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, jobId, indexId)
		if err != nil {
			result.Failed(c, int(result.ApiCode.RequestFailed), "获取索引状态失败")
			return
		}

		status := tea.StringValue(getIndexJobStatusResponse.Body.Data.Status)
		appCtx.Log.Infof("当前索引任务状态：%s\n", status)

		if status == "COMPLETED" {
			break
		}
		time.Sleep(1 * time.Second)
	}

	result.Success(c, indexId)

}

func UpdateFile(c *gin.Context, appCtx *appContext.AppContext) {
	//var request struct {
	//	IndexId   string `json:"indexId"` //知识库的id
	//	OldFileId string `json:"oldFileId"`
	//}
	//
	//if err := c.ShouldBindJSON(&request); err != nil {
	//	result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
	//	return
	//}

	indexId := c.PostForm("indexId")
	oldFileId := c.PostForm("oldFileId")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
	}
	filename := header.Filename
	if filename == "" {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	tempPath := filepath.Join("/tmp", filename)
	out, err := os.Create(tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.CreateFileFailed), result.ApiCode.GetMessage(result.ApiCode.CreateFileFailed))
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		result.Failed(c, int(result.ApiCode.SaveFiledFailed), result.ApiCode.GetMessage(result.ApiCode.SaveFiledFailed))
		return
	}

	// 计算 md5
	md5, err := knowledgeRAG.CalculateMD5(tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "生成md5失败")
		return
	}

	fileInfo, err := os.Stat(tempPath)
	if err != nil {
		if os.IsNotExist(err) {
			result.Failed(c, int(result.ApiCode.Failed), "文件不存在")
		} else {
			result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
		}
		return
	}
	fileSize := fileInfo.Size()
	appCtx.Log.Info("文件大小,fileSize: ", fileSize)

	//初始化客户端
	client, err := knowledgeRAG.CreateClient(appCtx.Config.KnowledgeRAG.AccessKeyId, appCtx.Config.KnowledgeRAG.AccessKeySecret)
	if err != nil {
		result.Failed(c, int(result.ApiCode.CreateClientFailed), result.ApiCode.GetMessage(result.ApiCode.CreateClientFailed))
		return
	}
	appCtx.KnowledgeClient = client

	//申请上传租约
	leaseResp, err := knowledgeRAG.ApplyLease(client, "default", filename, md5, strconv.FormatInt(fileInfo.Size(), 10), appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "上传租约失败")
		return
	}

	preSignedUrl := *leaseResp.Body.Data.Param.Url
	headersData := leaseResp.Body.Data.Param.Headers
	jsonStr, err := json.Marshal(headersData)
	if err != nil {
		fmt.Println("序列化失败:", err)
	}
	var headers map[string]string
	// 反序列化
	err = json.Unmarshal(jsonStr, &headers)
	if err != nil {
		fmt.Println("解析失败:", err)
		return
	}

	err = knowledgeRAG.UploadFile(preSignedUrl, headers, tempPath)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "上传文件失败")
		return
	}

	leaseId := *leaseResp.Body.Data.FileUploadLeaseId
	addFile, err := knowledgeRAG.AddFile(client, leaseId, "DASHSCOPE_DOCMIND", "default", appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "添加文件失败")
		return
	}
	fileId := *addFile.Body.Data.FileId
	for {

		select {
		case <-c.Request.Context().Done():
			appCtx.Log.Info("客户端已断开连接，停止文档解析状态检查")
			return

		default:
		}

		//查看文档解析状态
		describeResponse, err := knowledgeRAG.DescribeFile(client, appCtx.Config.KnowledgeRAG.WorkspaceId, fileId)
		if err != nil {
			appCtx.Log.Info("查看文档解析状态失败")
			result.Failed(c, int(result.ApiCode.RequestFailed), "查看文档解析状态失败")
		}
		appCtx.Log.Info("查看文档解析状态成功", describeResponse)

		status := tea.StringValue(describeResponse.Body.Data.Status)
		fmt.Printf("当前文档状态：%s\n", status)

		if status == "INIT" {
			fmt.Println("文档待解析，请稍候...")
		} else if status == "PARSING" {
			fmt.Println("文档解析中，请稍候...")
		} else if status == "PARSE_SUCCESS" {
			fmt.Println("文档解析完成！")
			break
		} else {
			fmt.Printf("未知的文档状态：%s，请联系技术支持。\n", status)
			result.Failed(c, int(result.ApiCode.Failed), fmt.Sprintf("未知的文档状态：%s，请联系技术支持。\n", status))
		}
		time.Sleep(1 * time.Second)
	}

	job, err := knowledgeRAG.SubmitIndexAddDocumentsJob(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, indexId, fileId, "DATA_CENTER_FILE")
	if err != nil {
		appCtx.Log.Infof("更新文档失败：%s", err)
		result.Failed(c, int(result.ApiCode.Failed), "")
	}
	jobId := tea.StringValue(job.Body.Data.Id)
	for {
		getIndexJobStatusResponse, err := knowledgeRAG.GetIndexJobStatus(client, appCtx.Config.KnowledgeRAG.WorkspaceId, jobId, indexId)
		if err != nil {
			result.Failed(c, int(result.ApiCode.RequestFailed), "等待文档更新文档任务失败")
			return
		}
		status := tea.StringValue(getIndexJobStatusResponse.Body.Data.Status)
		appCtx.Log.Infof("当前索引任务状态：%s\n", status)

		if status == "COMPLETED" {
			break
		}
		time.Sleep(3 * time.Second)
	}

	go func() {

		//robotKnowledge := model.RobotKnowledge{
		//	RobotId:     request.RobotId,
		//	KnowledgeId: request.IndexId,
		//	//KnowledgeName: request.Name,
		//}
		//if err := appCtx.DB.Create(&robotKnowledge).Error; err != nil {
		//	appCtx.Log.Info("机器人绑定知识库失败")
		//	return
		//}

		fileInfo := model.FileInfo{
			KnowledgeId: indexId,
			FileId:      fileId,
			FileName:    filename,
			FileSize:    fileSize,
			CreatedAt:   utils.HTime{Time: time.Now()},
			UpdatedAt:   utils.HTime{Time: time.Now()},
		}
		if err := appCtx.DB.Create(&fileInfo).Error; err != nil {
			//appCtx.Log.Info("保存文件信息失败")
			result.Failed(c, int(result.ApiCode.Failed), "保存文件信息失败")
			return
		}
		//appCtx.Log.Info("保存文件信息成功")
		if err := appCtx.DB.Where("file_id = ?", oldFileId).Delete(&model.FileInfo{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "清除数据库文档信息失败")
			return
		}
	}()

	//删除旧的文档
	_, err = knowledgeRAG.DeleteIndexDocument(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, indexId, oldFileId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "删除文档失败")
		return
	}

	result.Success(c, "文档更新成功")
}

func UpdateKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		IndexId string `json:"indexId"` //知识库的id
		FileId  string `json:"fileId"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	job, err := knowledgeRAG.SubmitIndexAddDocumentsJob(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, request.IndexId, request.FileId, "DATA_CENTER_FILE")
	if err != nil {
		appCtx.Log.Infof("更新文档失败：%s", err)
		result.Failed(c, int(result.ApiCode.Failed), "")
	}
	jobId := tea.StringValue(job.Body.Data.Id)
	for {
		getIndexJobStatusResponse, err := knowledgeRAG.GetIndexJobStatus(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, jobId, request.IndexId)
		if err != nil {
			result.Failed(c, int(result.ApiCode.RequestFailed), "等待数据库更新失败")
			return
		}
		status := tea.StringValue(getIndexJobStatusResponse.Body.Data.Status)
		appCtx.Log.Infof("当前索引任务状态：%s\n", status)

		if status == "COMPLETED" {
			break
		}
		time.Sleep(3 * time.Second)
	}

	go func() {
		if err := appCtx.DB.Model(&model.FileInfo{}).Where("file_id = ?", request.FileId).Update("knowledge_id", request.IndexId).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "跟新本地数据库失败")
			return
		}
	}()

	result.Success(c, true)
}

func UpdateKnowledgeInfo(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		KnowledgeId string `json:"knowledgeId"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	knowledge := model.Knowledge{
		IndexId:              request.KnowledgeId,
		KnowledgeName:        request.Name,
		KnowledgeDescription: request.Description,
	}

	if err := appCtx.DB.Updates(&knowledge).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "更新数据库信息失败")
		return
	}

	result.Success(c, true)
}

func SelectKnowledgeByRobotIdWithFile(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId int `json:"robotId"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	//该机器人帮定了哪些知识库
	var robotKnowledgeList []model.RobotKnowledge
	if err := appCtx.DB.Where("robot_id = ?", request.RobotId).Find(&robotKnowledgeList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取机器人绑定的知识库列表失败")
		return
	}
	var knowledgeList []model.KnowledgeVO
	var knowledge model.Knowledge
	for _, robotKnowledge := range robotKnowledgeList {
		var fileInfoList []model.FileInfo

		if robotKnowledge.KnowledgeId == "" {
			continue
		}

		if err := appCtx.DB.Where("knowledge_id = ?", robotKnowledge.KnowledgeId).Find(&fileInfoList).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "获取机器人知识库的文件列表失败")
			return
		}

		err := appCtx.DB.Where("index_id = ?", robotKnowledge.KnowledgeId).First(&knowledge).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				//为空不处理直接跳过
				//result.Failed(c, int(result.ApiCode.Failed), "机器人知识库列表为空")
			} else {
				result.Failed(c, int(result.ApiCode.Failed), "获取机器人知识库列表失败")
				return
			}
		}

		knowledgeList = append(knowledgeList, model.KnowledgeVO{
			RobotIdList:          []int{request.RobotId},
			KnowledgeId:          robotKnowledge.KnowledgeId,
			KnowledgeName:        knowledge.KnowledgeName,
			KnowledgeDescription: knowledge.KnowledgeDescription,
			DocumentInfo:         fileInfoList,
		})
	}

	result.Success(c, knowledgeList)

	//indices, err := knowledgeRAG.ListIndices(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId)
	//if err != nil {
	//	result.Failed(c, int(result.ApiCode.RequestFailed), "获取知识库列表失败")
	//	return
	//}
	//
	//
	//knowledgeList := indices.Body.Data.Indices
	//
	//var resultData model.KnowledgeListVO
	//var fileInfoList []model.FileInfo
	//var resultDataList []model.KnowledgeListVO
	//for _, rk := range robotKnowledgeList {
	//	for _, k := range knowledgeList {
	//		if rk.KnowledgeId != tea.StringValue(k.Id) {
	//			continue
	//		}
	//		resultData.KnowledgeId = tea.StringValue(k.Id)
	//		resultData.KnowledgeName = tea.StringValue(k.Name)
	//		var fileIds []string
	//		for _, f := range k.DocumentIds {
	//			fileIds = append(fileIds, tea.StringValue(f))
	//		}
	//		if err := appCtx.DB.Where("file_id IN ?", fileIds).Find(&fileInfoList).Error; err != nil {
	//			result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
	//			fileInfoList = []model.FileInfo{}
	//		}
	//		resultData.DocumentInfo = fileInfoList
	//		resultDataList = append(resultDataList, resultData)
	//	}
	//}
	//
	//result.Success(c, resultDataList)
}

func SelectKnowledgeListWithFiles(c *gin.Context, appCtx *appContext.AppContext) {

	var knowledgeList []model.Knowledge
	if err := appCtx.DB.Model(&model.Knowledge{}).Order("created_at desc").Find(&knowledgeList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取知识列表失败")
		return
	}

	var knowledgeVOList []model.KnowledgeVO
	for _, knowledge := range knowledgeList {
		if knowledge.IndexId == "" {
			continue
		}

		var robotIdList []int
		err := appCtx.DB.Model(&model.RobotKnowledge{}).Where("knowledge_id = ?", knowledge.IndexId).Pluck("robot_id", &robotIdList).Error
		if err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "获取知识库id失败")
			return
		}

		var fileInfoList []model.FileInfo
		if err := appCtx.DB.Where("knowledge_id = ?", knowledge.IndexId).Find(&fileInfoList).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
		}

		knowledgeVO := model.KnowledgeVO{
			RobotIdList:          robotIdList,
			KnowledgeId:          knowledge.IndexId,
			KnowledgeName:        knowledge.KnowledgeName,
			KnowledgeDescription: knowledge.KnowledgeDescription,
			DocumentInfo:         fileInfoList,
		}

		knowledgeVOList = append(knowledgeVOList, knowledgeVO)
	}

	result.Success(c, knowledgeVOList)

	//var knowledgeList []model.RobotKnowledge
	//if err := appCtx.DB.Find(&knowledgeList).Error; err != nil {
	//	result.Failed(c, int(result.ApiCode.Failed), "获取机器人知识库列表失败")
	//	return
	//}
	//
	//var knowledgeListVO []model.KnowledgeVO
	//for _, knowledge := range knowledgeList {
	//	var fileInfoList []model.FileInfo
	//
	//	if knowledge.KnowledgeId == "" {
	//		continue
	//	}
	//
	//	if err := appCtx.DB.Where("knowledge_id = ?", knowledge.KnowledgeId).Find(&fileInfoList).Error; err != nil {
	//		result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
	//	}
	//
	//	knowledgeListVO = append(knowledgeListVO, model.KnowledgeVO{
	//		RobotId:            knowledge.RobotId,
	//		KnowledgeId:        knowledge.KnowledgeId,
	//		KnowledgeName:      knowledge.KnowledgeName,
	//		KnowledgeDescription: knowledge.KnowledgeDescription,
	//		DocumentInfo:       fileInfoList,
	//	})
	//}

	//indices, err := knowledgeRAG.ListIndices(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId)
	//if err != nil {
	//	result.Failed(c, int(result.ApiCode.RequestFailed), "获取知识库列表失败")
	//	return
	//}
	//
	//knowledgeList := indices.Body.Data.Indices
	//var resultData model.KnowledgeListVO
	//var fileInfoList []model.FileInfo
	//var resultDataList []model.KnowledgeListVO
	//for _, k := range knowledgeList {
	//	resultData.KnowledgeId = tea.StringValue(k.Id)
	//	resultData.KnowledgeName = tea.StringValue(k.Name)
	//	var fileIds []string
	//	for _, f := range k.DocumentIds {
	//		fileIds = append(fileIds, tea.StringValue(f))
	//	}
	//	if err := appCtx.DB.Where("file_id IN ?", fileIds).Find(&fileInfoList).Error; err != nil {
	//		result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
	//		fileInfoList = []model.FileInfo{}
	//	}
	//	resultData.DocumentInfo = fileInfoList
	//	resultDataList = append(resultDataList, resultData)
	//}
	//result.Success(c, resultDataList)
}

func DeleteFile(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		IndexId string `json:"indexId"`
		FileId  string `json:"fileId"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}
	deleteIndex, err := knowledgeRAG.DeleteIndexDocument(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, request.IndexId, request.FileId)

	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "删除文档失败")
		return
	}

	if tea.StringValue(deleteIndex.Body.Status) == "200" && tea.BoolValue(deleteIndex.Body.Success) == true {
		//删除本地数据库数据
		if err := appCtx.DB.Where("file_id = ?", request.FileId).Delete(&model.FileInfo{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "删除文件信息失败")
			return
		}
		result.Success(c, true)
	}

}

func DeleteKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		IndexId string `json:"indexId"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	deleteIndex, err := knowledgeRAG.DeleteIndex(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId, request.IndexId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "删除数据库失败")
		return
	}

	if tea.StringValue(deleteIndex.Body.Status) == "200" && tea.BoolValue(deleteIndex.Body.Success) == true {

		//清除本地数据库记录
		if err := appCtx.DB.Where("index_id  = ?", request.IndexId).Delete(&model.Knowledge{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "清除本地数据库失败")
			return
		}
		if err := appCtx.DB.Where("knowledge_id = ?", request.IndexId).Delete(&model.FileInfo{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "清除数据库机器人绑定文档信息失败")
			return
		}

		if err := appCtx.DB.Where("knowledge_id = ?", request.IndexId).Delete(&model.RobotKnowledge{}).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "清除数据库机器人绑定知识库信息失败")
			return
		}

		result.Success(c, true)
	}
	return
}

func UpdateRobotKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId int `json:"robotId"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	indices, err := knowledgeRAG.ListIndices(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "获取知识库列表失败")
		return
	}

	var robotKnowledgeList []model.RobotKnowledge
	if err := appCtx.DB.Where("robot_id = ?", request.RobotId).Find(&robotKnowledgeList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "获取机器人知识库列表失败")
		return
	}

	var knowledgeList []model.Knowledge
	for _, robotKnowledge := range robotKnowledgeList {
		knowledgeList = append(knowledgeList, model.Knowledge{
			IndexId: robotKnowledge.KnowledgeId,
		})
	}
	if err := appCtx.DB.Delete(&knowledgeList).Error; err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "删除机器人绑定知识库的数据")
		return
	}
	if err := appCtx.DB.Where("robot_id = ?", request.RobotId).Delete(&model.RobotKnowledge{}); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "删除机器人绑定数据")
		return
	}

	remoteKnowledgeList := indices.Body.Data.Indices
	//var knowledgeVO model.KnowledgeVO
	//var fileInfoList []model.FileInfo
	//var knowledgeVOList []model.KnowledgeVO

	var robotKnowledge model.RobotKnowledge
	var knowledge model.Knowledge
	//var fileInfo model.FileInfo

	for _, k := range remoteKnowledgeList {
		if tea.StringValue(k.Id) == "" {
			continue
		}

		robotKnowledge = model.RobotKnowledge{
			RobotId:     request.RobotId,
			KnowledgeId: tea.StringValue(k.Id),
		}

		if err := appCtx.DB.Save(&robotKnowledge).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "更新机器人知识库绑定失败")
			return
		}

		knowledge = model.Knowledge{
			IndexId:              tea.StringValue(k.Id),
			KnowledgeName:        tea.StringValue(k.Name),
			KnowledgeDescription: tea.StringValue(k.Description),
			UpdatedAt:            utils.HTime{Time: time.Now()},
			CreatedAt:            utils.HTime{Time: time.Now()},
		}

		if err := appCtx.DB.Save(&knowledge).Error; err != nil {
			result.Failed(c, int(result.ApiCode.Failed), "更新知识库失败")
			return
		}

	}

	result.Success(c, true)
}

func BindKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId     int    `json:"robotId"`
		KnowledgeId string `json:"knowledgeId"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	var id int
	err := appCtx.DB.Model(&model.RobotKnowledge{}).
		Select("id").
		Where("robot_id = ? AND knowledge_id = ? ", request.RobotId, request.KnowledgeId).
		Scan(&id).Error
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "查询机器人知识绑定库失败")
		return
	}
	if id > 0 {
		result.Failed(c, int(result.ApiCode.Failed), "机器人已绑定该知识库")
		return
	}

	robotKnowledge := model.RobotKnowledge{
		RobotId:     request.RobotId,
		KnowledgeId: request.KnowledgeId,
	}
	if err := appCtx.DB.Create(&robotKnowledge).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "绑定机器人助手知识库失败")
		return
	}
	result.Success(c, true)
}

func UnbindKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		RobotId     int    `json:"robotId"`
		KnowledgeId string `json:"knowledgeId"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	var id int
	if err := appCtx.DB.Model(&model.RobotKnowledge{}).
		Select("id").
		Where("robot_id = ? AND knowledge_id = ?", request.RobotId, request.KnowledgeId).
		Scan(&id).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "该知识库已解绑")
	}

	if err := appCtx.DB.Where("robot_id = ? AND knowledge_id = ?", request.RobotId, request.KnowledgeId).Delete(&model.RobotKnowledge{}).Error; err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "机器人知识库解绑失败")
		return
	}
	result.Success(c, true)
}

func UpdateRemoteKnowledge(c *gin.Context, appCtx *appContext.AppContext) {
	indices, err := knowledgeRAG.ListIndices(appCtx.KnowledgeClient, appCtx.Config.KnowledgeRAG.WorkspaceId)
	if err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), "获取知识库列表失败")
		return
	}

	knowledgeList := indices.Body.Data.Indices

	var knowledgeVOList []model.KnowledgeVO
	for _, k := range knowledgeList {
		if tea.StringValue(k.Id) == "" {
			continue
		}

		var robotIdList []int
		err := appCtx.DB.Model(&model.RobotKnowledge{}).Where("knowledge_id = ?", tea.StringValue(k.Id)).Pluck("robot_id", &robotIdList).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				//为空不处理
			}
			result.Failed(c, int(result.ApiCode.Failed), "获取绑定知识库的机器人id失败")
			return
		}

		knowledgeVO := model.KnowledgeVO{
			RobotIdList:          robotIdList,
			KnowledgeId:          tea.StringValue(k.Id),
			KnowledgeName:        tea.StringValue(k.Name),
			KnowledgeDescription: tea.StringValue(k.Description),
		}

		var fileIds []string

		var fileInfoList []model.FileInfo
		for _, f := range k.DocumentIds {
			fileIds = append(fileIds, tea.StringValue(f))
		}

		for _, fileId := range fileIds {
			var fileInfo model.FileInfo
			err := appCtx.DB.Where("file_id = ?", fileId).First(&fileInfo).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 没查到，添加默认结构
				fileInfoList = append(fileInfoList, model.FileInfo{
					FileId: fileId,
				})
				continue
			} else if err != nil {
				//查询报错
				result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
				return
			}
			fileInfoList = append(fileInfoList, fileInfo)
		}

		//if err := appCtx.DB.Where("file_id IN ?", fileIds).Find(&fileInfoList).Error; err != nil {
		//	result.Failed(c, int(result.ApiCode.Failed), "获取文件信息失败")
		//	for _, fileId := range fileIds {
		//		fileInfoList = append(fileInfoList, model.FileInfo{
		//			FileId: fileId,
		//		})
		//	}
		//}
		knowledgeVO.DocumentInfo = fileInfoList
		knowledgeVOList = append(knowledgeVOList, knowledgeVO)
	}

	result.Success(c, knowledgeVOList)
}

func SelectFileListByKnowledgeId(c *gin.Context, appCtx *appContext.AppContext) {
	var request struct {
		KnowledgeId string `json:"knowledgeId"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		result.Failed(c, int(result.ApiCode.RequestFailed), result.ApiCode.GetMessage(result.ApiCode.RequestFailed))
		return
	}

	var fileList []model.FileInfo
	err := appCtx.DB.Where("knowledge_id = ?", request.KnowledgeId).Find(&fileList).Error
	if err != nil {
		result.Failed(c, int(result.ApiCode.Failed), "获取知识库对应的文件列表失败")
		return
	}

	result.Success(c, fileList)
}

func IsBindKnowledge(robotId int, appCtx *appContext.AppContext) (count int64, err error) {
	err = appCtx.DB.Model(&model.RobotKnowledge{}).Where("robot_id = ?", robotId).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
