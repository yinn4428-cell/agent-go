import { defineStore } from "pinia";
export const useThemeStore = defineStore("theme", {
  state: () => ({
    theme: false,
  }),
  actions: {
    toggleTheme() {
      this.theme = !this.theme;
    },
  },
});

export const useAssistantStore = defineStore("assistant", {
  state: () => ({
    assistants: [],
    avatarIndexes: {},
    // 新增选中的助手
    selectedAssistant: null,
    // 新增聊天记录，键为助手 id，值为消息数组
    chatMessages: {},
    sessionHistory: {}, // 新增：键为robotAssistantId，值为该助手的会话列表
  }),
  actions: {
    initAssistants(assistants) {
      this.assistants = assistants;
      assistants.forEach((assistant) => {
        this.avatarIndexes[assistant.id] = assistant.avatarIndex;
      });
    },
    addAssistant(assistant) {
      this.assistants.push(assistant);
      this.avatarIndexes[assistant.id] = assistant.avatarIndex;
    },
    updateAssistant(assistant) {
      const index = this.assistants.findIndex((a) => a.id === assistant.id);
      if (index !== -1) {
        this.assistants[index] = assistant;
        console.log(assistant);
        this.avatarIndexes[assistant.id] = assistant.avatarIndex;
      }
    },
    deleteAssistant(id) {
      this.assistants = this.assistants.filter((a) => a.id !== id);
      delete this.avatarIndexes[id];
      // 删除对应助手的聊天记录
      delete this.chatMessages[id];
      if (this.selectedAssistant && this.selectedAssistant.id === id) {
        this.selectedAssistant = null;
      }
    },
    getAssistantById(id) {
      return this.assistants.find((a) => a.id === id);
    },
    getAvatarIndex(id) {
      return this.avatarIndexes[id];
    },
    // 新增设置选中助手的方法
    setSelectedAssistant(assistant) {
      this.selectedAssistant = assistant;
    },
    // 新增添加聊天消息的方法
    addChatMessage(assistantId, message) {
      if (!this.chatMessages[assistantId]) {
        this.chatMessages[assistantId] = [];
      }
      this.chatMessages[assistantId].push(message);
    },
    // 初始化指定助手的会话记录
    initSessionHistory(assistantId, sessions) {
      this.sessionHistory[assistantId] = [...sessions];
    },
    // 获取指定助手的会话记录
    getSessionsByAssistantId(assistantId) {
      return this.sessionHistory[assistantId] || [];
    },
  },
  persist: true,
});
