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

// 机器人助手相关接口
export const getRobotAssList = () => request("/robotAssistant/list", "GET");
export const addRobotAss = (data) =>
  request("/robotAssistant/add", "POST", data);
export const updateRobotAss = (data) =>
  request("/robotAssistant/update", "PUT", data);
export const getRobotAssById = (id) =>
  request(`/robotAssistant/info?id=${id}`, "GET");
export const deleteRobotAss = (id) =>
  request(`/robotAssistant/delete/${id}`, "DELETE");

// LLM聊天接口
export const llmChat = (data) => request("/llm/debug", "POST", data);

// 会话相关接口
export const getSessionList = (assistantId) => {
  return request(`/session/list?robotAssistantId=${assistantId}`);
};
export const getHistory = (id) => {
  return request(`/session/info?sessionId=${id}`, "GET");
};
export const deleteSession = (id) => {
  return request(`/session/delete/${id}`, "DELETE");
};
//改音色
export const updateVoice = (data) =>
  request("/robotAssistant/update/voice", "PUT", data);

export const initllm = (robotId) => request("/llm/init", "POST", { robotId });
