const baseUrl = "http://localhost:8080/api";
const request = async (url, method, data = null) => {
  const options = {
    method,
    headers: {
      "Content-Type": "application/json",
    },
  };

  if (data) {
    options.body = JSON.stringify(data);
  }

  try {
    const response = await fetch(`${baseUrl}${url}`, options);
    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(
        `HTTP error! status: ${response.status}, message: ${errorText}`
      );
    }
    return await response.json();
  } catch (error) {
    console.error("Fetch error:", error);
    return null;
  }
};

// 1. 上传知识库文件（formData: FormData对象，包含file字段）
export const uploadKnowledgeFile = (formData) => {
  return fetch(`${baseUrl}/knowledge/uploadFile`, {
    method: "POST",
    body: formData,
  }).then((response) => {
    if (!response.ok) {
      return response.text().then((text) => {
        throw new Error(`上传失败: ${text}`);
      });
    }
    return response.json();
  });
};

// 2. 创建知识库并绑定到机器人
// data: { robotId, fileId, name }
export const createKnowledge = (data) =>
  request("/knowledge/create", "POST", data);

// 3. 更新知识库文件（替换文件）
// data: { robotId, indexId, oldFileId } + formData(file)
export const updateKnowledgeFile = (data, formData) => {
  // data: { robotId, indexId, oldFileId }
  // formData: FormData对象，包含file字段
  // 需要将data参数拼接到url上
  const params = new URLSearchParams(data).toString();
  return fetch(`${baseUrl}/knowledge/updateFile?${params}`, {
    method: "PUT",
    body: formData,
  }).then((response) => {
    if (!response.ok) {
      return response.text().then((text) => {
        throw new Error(`更新失败: ${text}`);
      });
    }
    return response.json();
  });
};

// 4. 查询机器人绑定的知识库及文件
// robotId: string
export const selectKnowledgeByRobotId = (robotId) =>
  request("/knowledge/selectById/withFile", "POST", { robotId });

// 5. 查询所有知识库及文件
export const selectKnowledgeListWithFiles = () =>
  request("/knowledge/list/withFile", "GET");

// 6. 删除知识库文件
// data: { indexId, fileId }
export const deleteKnowledgeFile = (data) =>
  request("/knowledge/deleteFile", "DELETE", data);

// 7. 删除知识库
// data: { indexId }
export const deleteKnowledge = (data) =>
  request("/knowledge/deleteKnowledge", "DELETE", data);

//8更新知识库绑定
export const updateKnowledge = (data) =>
  request("/knowledge/updateKnowledge", "PUT", data);

//9根据知识库id拿所有的文件信息
export const getKnowledgeFileList = (knowledgeId) =>
  request("/knowledge/select/fileList", "POST", {
    knowledgeId,
  });

//11 改知识库信息
export const updateKnowledgeInfo = (data) =>
  request("/knowledge/update/knowledgeInfo", "PUT", data);

// 12. 绑定知识库到助手
export const bindKnowledgeToAssistant = (data) =>
  request("/knowledge/bind", "POST", data);

// 13. 解绑知识库从助手
export const unbindKnowledgeFromAssistant = (data) =>
  request("/knowledge/unbind", "POST", data);

// 修改上传文件到指定知识库的接口，支持中断和真实进度
export const uploadFileToKnowledge = async (
  file,
  knowledgeId,
  onProgress,
  abortController
) => {
  try {
    // 第一步：上传文件
    const formData = new FormData();
    formData.append("file", file);

    // 更新进度：开始上传
    if (onProgress) onProgress(5);

    const uploadResponse = await fetch(`${baseUrl}/knowledge/uploadFile`, {
      method: "POST",
      body: formData,
      signal: abortController?.signal, // 添加中断信号
    });

    if (!uploadResponse.ok) {
      throw new Error(`文件上传失败! status: ${uploadResponse.status}`);
    }

    const uploadResult = await uploadResponse.json();
    const fileId = uploadResult.data; // 获取上传后的fileId

    // 更新进度：文件上传完成
    if (onProgress) onProgress(60);

    // 第二步：将文件添加到知识库
    const addToKnowledgeResponse = await fetch(
      `${baseUrl}/knowledge/updateKnowledge`,
      {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          indexId: knowledgeId,
          fileId: fileId,
        }),
        signal: abortController?.signal, // 添加中断信号
      }
    );

    if (!addToKnowledgeResponse.ok) {
      throw new Error(
        `添加文件到知识库失败! status: ${addToKnowledgeResponse.status}`
      );
    }

    // 更新进度：完成
    if (onProgress) onProgress(100);

    return await addToKnowledgeResponse.json();
  } catch (error) {
    if (error.name === "AbortError") {
      throw new Error("上传已被用户取消");
    }
    console.error("上传文件到知识库失败:", error);
    throw error;
  }
};
