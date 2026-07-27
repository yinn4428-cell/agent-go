<template>
  <div class="flex h-screen " :class="{ 'flowing-gradient': isMoon }">
    <!-- 左侧 -->
    <div class="w-1/4 p-4"
      :class="{ 'bg-indigo-200': !isMoon, 'border-slate-200': !isMoon, 'rounded': isMoon }">
      <!-- 头像区域 -->
      <div class="flex justify-between items-center">
        <h2 class="text-lg font-bold text-indigo-800 ml-2">{{ assistant.name }}</h2>
        <div class=" w-10 h-10 rounded-full  flex items-center justify-center">
          <component :is="avatarIcons[assistant.avatarIndex]" class="w-full h-3/4 text-indigo-700" />
        </div>
      </div>
      <!-- 人设 -->
      <div class="mb-6 flex flex-col">
        <div class="flex justify-between ">
          <h3 class="p-2 font-semibold mb-2 text-indigo-800 ">人设 :</h3>
          <button @click="updateCharacter"
            class="shadow rounded p-2 font-semibold mb-2 text-indigo-600 hover:text-indigo-700 transition-colors transform hover:scale-105 active:scale-95 duration-200">
            更新人设
          </button>
        </div>
        <textarea v-model="assistant.character"
          :class="isMoon ? 'bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300 text-indigo-700' : 'bg-indigo-100 focus:border-indigo-500'"
          class="w-full rounded-lg p-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500  transition-all duration-300 thin-scrollbar"
          placeholder="请输入人设" rows="24">
        </textarea>
      </div>

      <!-- 知识库 -->
      <div>
        <div class="flex justify-between items-center">
          <button @click="gotoRag(assistantId)"
            :class="isMoon ? ' bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300 text-indigo-700 shadow' : 'text-gray-200 bg-indigo-500 hover:bg-indigo-600'"
            class="flex items-center justify-center mb-2 text-sm py-2 px-3 rounded-lg transition-all transform hover:scale-105 active:scale-95 duration-300">
            知识库广场
            <BookOpen class="w-6 h-6 ml-2" />
          </button>
          <button @click="isOpenKnowledgeManager = true"
            :class="isMoon ? 'bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300 text-indigo-700 shadow' : 'text-gray-200 bg-indigo-500 hover:bg-indigo-600'"
            class="flex items-center justify-center mb-2 text-sm py-2 px-3 rounded-lg transition-all transform hover:scale-105 active:scale-95 duration-300">
            管理知识库
            <Plus class="w-6 h-6"></Plus>
          </button>
        </div>
      </div>

      <p class="text-sm text-indigo-700 mb-3">Agent预设了知识库，问答过程中优先从选择的知识库进行回答</p>

      <!-- 知识库选择 - 自定义下拉框 -->
      <div class="space-y-2">
        <div class="mt-2 relative">

          <!-- 下拉框触发器 -->
          <div @click="isDropdownOpen = !isDropdownOpen"
            class="w-full bg-indigo-100 rounded-lg px-3 py-2.5 text-sm transition-all duration-200 hover:border-indigo-300 flex items-center justify-between"
            :class="[isDropdownOpen ? 'border-indigo-500 focus:ring-2 focus:ring-indigo-500' : '', isMoon ? 'text-indigo-700 shadow bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300' : 'text-gray-700 bg-gray-500']">
            <span>{{ selectedKnowledgeList.length > 0 ? `${selectedKnowledgeList.length}个知识库已绑定` : '请选择知识库' }}</span>
            <svg class="w-4 h-4 text-slate-500 transition-transform duration-200"
              :class="isDropdownOpen ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
            </svg>
          </div>

          <!-- 下拉框选项列表 -->
          <div v-if="isDropdownOpen"
            :class="isMoon ? 'bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300' : 'bg-white'"
            class="mt-1 rounded-lg shadow-lg  max-h-40 overflow-y-auto thin-scrollbar  transition-all duration-200 transform origin-top scale-100 opacity-100"
            @click.outside="isDropdownOpen = false">
            <!-- 遍历所有知识库knowledgeList -->
            <div v-for="knowledge in knowledgeList" :key="knowledge.id"
              :class="isMoon ? 'hover:bg-gradient-to-r from-indigo-500 to-purple-500' : 'hover:bg-indigo-50'"
              class="px-3 py-2.5 text-sm cursor-pointer transition-colors duration-150 flex items-center">
              <input type="checkbox" v-model="knowledge.selected"
                class="mr-2 h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded" @click.stop
                @change="handleKnowledgeCheck(knowledge)">
              <span>{{ knowledge.knowledgeName }}</span>
            </div>
          </div>

          <!-- 已选知识库标签展示 -->
          <div v-if="selectedKnowledgeList.length > 0" class="flex flex-wrap gap-2 mt-2">
            <div v-for="(knowledge, index) in selectedKnowledgeList" :key="knowledge.id"
              :class="isMoon ? 'bg-indigo-300' : 'bg-indigo-100'"
              class="inline-flex items-center px-3 py-2 rounded-full text-xs font-medium text-indigo-800">
              {{ knowledge.knowledgeName }}
              <button @click="removeSelectedKnowledge(knowledge.id)"
                class="ml-1 inline-flex items-center justify-center h-4 w-4 rounded-full hover:bg-indigo-200">
                <svg class="h-3 w-3 text-indigo-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
                </svg>
              </button>
            </div>
          </div>

        </div>
      </div>
    </div>

    <!-- 右侧 -->
    <div class="w-3/4 p-4 flex flex-col " :class="{ 'bg-gradient-to-br from-indigo-200 to-slate-200': !isMoon }">
      <!-- 上面 -->
      <div class="flex justify-between items-center mb-4  p-4 rounded-lg shadow-sm"
        :class="isMoon ? 'bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300 shadow-2xl' : 'bg-indigo-200'">
        <h2 class="text-lg font-bold  text-indigo-800">效果测试</h2>
        <div class="flex gap-3">
          <button @click="resetConversation"
            class="text-sm text-slate-600 hover:text-indigo-600 transition-colors flex items-center transform hover:scale-105 active:scale-95 duration-200">
            <RotateCcw class="h-4 w-4 mr-1" />
            重置对话
          </button>
          <button @click="openConfirmDialog"
            class="text-sm text-slate-600 hover:text-rose-500 transition-colors flex items-center gap-1 transform hover:scale-105 active:scale-95 duration-200">
            <X class="w-4 h-4" />
            关闭
          </button>
        </div>
      </div>

      <!-- 对话界面 -->
      <div ref="chatContainer" class="rounded-lg p-4 flex-grow overflow-auto mb-4 shadow-sm thin-scrollbar"
        :class="isMoon ? 'bg-indigo-200 bg-gradient-to-r from-indigo-300 to-purple-300' : ' border-slate-200  bg-indigo-100'">
        <div v-for="(message, index) in messages" :key="index" class="mb-6 animate-fadeIn"
          @animationend="handleAnimationEnd">
          <!-- Ai -->
          <div v-if="message.sender === 'assistant'" class="flex items-start">
            <div class="mr-3 mt-1">
              <div class="w-10 h-10 rounded-full flex items-center justify-center text-indigo-600">
                <component :is="avatarIcons[assistant.avatarIndex]" class="w-full h-2/3" />
              </div>
            </div>
            <div
              :class="isMoon ? 'bg-indigo-300 bg-gradient-to-r from-indigo-300 to-purple-300 text-indigo-700' : 'bg-indigo-200 text-slate-800'"
              class=" relative max-w-[80%] rounded-2xl p-4 shadow-md  text-sm leading-relaxed transform transition-all duration-300 hover:shadow-lg">
              <!-- 加载 -->
              <template v-if="message.isLoading">
                <div class="flex items-center space-x-2">
                  <span>正在思考中</span>
                  <span class="animate-pulse">...</span>
                </div>
              </template>
              <!-- 流式输出 -->
              <template v-else-if="message.isStreaming">
                <span v-text="message.text"></span>
                <span class="inline-block w-1 h5 bg-slate-600 animate-pulse ml-1"></span>
              </template>
              <!-- 完成 -->
              <template v-else>
                <div v-html="renderMarkdown(message.text)"></div>
              </template>
              <span v-if="message.time" class="text-gray-400 -bottom-6 left-2 absolute">
                (已耗时：{{ message.time }}ms)</span>
            </div>
          </div>
          <!-- User -->
          <div v-else class="flex items-start justify-end">
            <div
              class="max-w-[80%] rounded-2xl p-4 bg-gradient-to-r from-indigo-500 to-blue-500 text-white shadow-md text-sm leading-relaxed transform transition-all duration-300 hover:shadow-lg hover:scale-[1.01]"
              v-html="renderMarkdown(message.text)">
            </div>
            <div class="ml-3 mt-1">
              <div
                class="w-10 h-10 rounded-full flex items-center justify-center text-slate-700 bg-indigo-200 shadow-sm">
                <User class="w-2/3 h-2/3" />
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="rounded-lg shadow-sm" :class="isMoon ? 'shadow-2xl' : 'bg-indigo-200'">
        <input v-model="newMessage" @keyup.enter="sendMessage" :class="isMoon ? 'bg-indigo-300' : 'bg-indigo-100'"
          class="w-full rounded-lg p-2.5 text-sm focus:outline-none  focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500">
      </div>
    </div>

  </div>

  <!-- 确认对话框 -->
  <div v-if="showConfirmDialog"
    class="fixed inset-0 bg-black bg-opacity-30 z-40 backdrop-blur-sm transition-opacity duration-300">
  </div>
  <div v-if="showConfirmDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
    <div
      class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100">
      <h2 class="text-xl font-bold mb-4 text-slate-800 flex items-center">有修改的内容未保存,是否退出</h2>
      <div class="flex justify-end space-x-3">
        <button @click="cancelClose"
          class="bg-slate-200 hover:bg-slate-300 active:bg-slate-400 text-slate-800 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
          退出
        </button>
        <button @click="saveAndClose"
          class="bg-gradient-to-r from-indigo-500 to-blue-500 hover:from-indigo-600 hover:to-blue-600 active:from-indigo-700 active:to-blue-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
          保存
        </button>
      </div>
    </div>
  </div>

  <Transition name="knowledge-dialog">
    <KnowledgeManagerDialog v-if="isOpenKnowledgeManager" :knowledge-list="knowledgeList" :robot-id="assistantId"
      @close="isOpenKnowledgeManager = false" @refresh="refreshKnowledgeList" />
  </Transition>

</template>

<script setup>
import { ref, onMounted, reactive, watch, nextTick, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getRobotAssById, updateRobotAss, llmChat, initllm } from '../api/assistantRobot'
import { selectKnowledgeListWithFiles, createKnowledge, selectKnowledgeByRobotId, bindKnowledgeToAssistant, unbindKnowledgeFromAssistant } from '../api/knowledge'
import { Smile, Bot, Cat, Dog, Fish, Squirrel, Rabbit, Panda, Star, Heart, Moon, Sun, User, RotateCcw, Plus, BookOpen, X } from 'lucide-vue-next'
import UploadFile from '../views/Upload.vue'
import KnowledgeManagerDialog from '../views/KnowledgeManagerDialog.vue'
import { marked } from 'marked';
import { useThemeStore } from '@/store/assistantStore'

//主题切换
const themeStore = useThemeStore()
const isMoon = computed(() => themeStore.theme);
// console.log(isMoon.value);

//支持markdown
const renderMarkdown = (text) => {
  return marked.parse(text)
}

const avatarIcons = [
  Smile, Bot, Cat, Dog, Fish, Squirrel, Rabbit, Panda
]

//进入知识广场
const gotoRag = (assistantId) => {
  router.push(`/rag/${assistantId}`)
}

const route = useRoute()
const router = useRouter()
const assistantId = route.params.assistantId
const assistant = reactive({
  name: '',
  character: '',
  description: '',
  avatarIndex: 0
})

const handleUploadComplete = async (newFiles) => {
  isOpenUpload.value = false;
  if (newFiles && newFiles.length > 0) {
    for (const file of newFiles) {
      // 创建知识库
      const createResponse = await createKnowledge({
        RobotId: parseInt(assistantId),
        FileId: file.fileId,
        Name: file.name
      });

      if (createResponse.success) {
        // 重新获取知识库列表 
        const knowledgeResponse = await selectKnowledgeListWithFiles();
        if (knowledgeResponse && knowledgeResponse.data) {
          knowledgeList.value = knowledgeResponse.data.map(item => ({
            id: item.knowledgeId,
            knowledgeName: item.knowledgeName,
            selected: false
          }));
        }
      }
    }
  }
};

// 知识库管理
const isOpenKnowledgeManager = ref(false)
const refreshKnowledgeList = async () => {
  const knowledgeResponse = await selectKnowledgeListWithFiles();
  if (knowledgeResponse && knowledgeResponse.data) {
    knowledgeList.value = knowledgeResponse.data.map(item => ({
      id: item.knowledgeId,
      knowledgeName: item.knowledgeName,
      knowledgeDescription: item.knowledgeDescription,
      selected: false
    }));
  }
}

// 下拉框
// 控制下拉框展开收起
const isDropdownOpen = ref(false);
const knowledgeList = ref([])

// 获取选中的知识库
const selectedKnowledgeList = computed(() => {
  return knowledgeList.value.filter(item => item.selected);
});
//移除所选知识库
const removeSelectedKnowledge = async (id) => {
  const knowledge = knowledgeList.value.find(item => item.id === id);
  console.log('knowledge', id);
  if (knowledge) {
    knowledge.selected = false;
    const data = {
      robotId: parseInt(assistantId),
      knowledgeId: id
    }
    await unbindKnowledgeFromAssistant(data);
    // 从已绑定列表移除
    robotKnowledgeList.value = robotKnowledgeList.value.filter(item => item.id !== id);
  }
};
const goBack = () => {
  router.push('/')
}

//机器人绑定的知识库
const robotKnowledgeList = ref([])
const getAllBind = async () => {
  const response = await selectKnowledgeByRobotId(parseInt(assistantId))
  if (response) {
    robotKnowledgeList.value = response.data
    // console.log('robotKnowledgeList', robotKnowledgeList.value);
  }
}

onMounted(async () => {
  await initllm(parseInt(assistantId))
  if (assistantId) {
    const response = await getRobotAssById(assistantId);
    if (response) {
      Object.assign(assistant, response.data);
      characterChange.value = assistant.character;
      messages.value.push({
        sender: 'assistant',
        text: `您好，我是${assistant.name},专门解答您的相关问题`,
      });
    }
  }

  let boundKnowledgeIds = [];
  // 获取助手绑定的知识库列表
  await getAllBind()
  // 保存已绑定知识库的ID，用于后续勾选判断
  // console.log('1111111111robotKnowledgeList', robotKnowledgeList.value);
  if (robotKnowledgeList.value) {
    boundKnowledgeIds = robotKnowledgeList.value.map(item => item.knowledgeId);
  }
  else {
    boundKnowledgeIds = [];
  }
  // console.log('boundKnowledgeIds', boundKnowledgeIds);

  // 获取全部知识库列表
  const knowledgeResponse = await selectKnowledgeListWithFiles();
  if (knowledgeResponse && knowledgeResponse.data) {
    knowledgeList.value = knowledgeResponse.data.map(item => ({
      id: item.knowledgeId,
      knowledgeName: item.knowledgeName,
      knowledgeDescription: item.knowledgeDescription,
      // 如果该知识库已绑定，则设置为选中状态
      selected: boundKnowledgeIds.includes(item.knowledgeId)
    }));
    // console.log('knowledgeList', knowledgeList.value);
  }

  // 清除robotKnowledgeList
  robotKnowledgeList.value = [];
});
// 添加知识库勾选处理函数
const handleKnowledgeCheck = async (knowledge) => {
  try {
    if (knowledge.selected) {
      // 勾选 - 绑定知识库
      const data = {
        robotId: parseInt(assistantId),
        knowledgeId: knowledge.id
      }
      await bindKnowledgeToAssistant(data);
      // 添加到已绑定列表
      robotKnowledgeList.value.push(knowledge);
    } else {
      // 取消勾选 - 解绑知识库
      const data = {
        robotId: parseInt(assistantId),
        knowledgeId: knowledge.id
      }
      await unbindKnowledgeFromAssistant(data);
      // 从已绑定列表移除
      robotKnowledgeList.value = robotKnowledgeList.value.filter(item => item.id !== knowledge.id);
    }
  } catch (error) {
    // 出错时恢复勾选状态
    knowledge.selected = !knowledge.selected;
    console.error('知识库绑定/解绑失败:', error);
  }
};

//消息展示
const messages = ref([])
const newMessage = ref('')

//记录接口耗时
const startTime = ref(0)
const endTime = ref(0)

const sendMessage = async () => {

  // 记录开始时间
  startTime.value = Date.now()

  if (!newMessage.value.trim()) return

  const llmText = {
    robotId: parseInt(assistantId),
    text: newMessage.value
  }
  messages.value.push({
    id: Date.now(),
    sender: 'User',
    text: newMessage.value
  })

  await scrollToBottom()
  newMessage.value = ''

  // 添加加载状态消息
  const tempMessageId = Date.now()
  messages.value.push({
    id: tempMessageId,
    sender: 'assistant',
    text: '正在思考中...',
    isLoading: true
  })
  await scrollToBottom()

  try {

    const llmResponse = await llmChat(llmText)
    const fullText = llmResponse.data.text

    // 记录结束时间
    endTime.value = Date.now()
    // 计算耗时
    const timeTaken = endTime.value - startTime.value

    console.log('timeTaken', timeTaken);

    //替换临时消息
    const tempIndex = messages.value.findIndex(msg => msg.id === tempMessageId)
    if (tempIndex !== -1) {
      // 初始化流式消息
      messages.value[tempIndex] = {
        id: tempMessageId,
        sender: 'assistant',
        text: '',
        isLoading: false,
        isStreaming: true,
        time: timeTaken
      }

      // 逐字输出
      let currentText = ''
      let charIndex = 0
      const typeSpeed = 0

      const typingInterval = setInterval(() => {
        if (charIndex < fullText.length) {
          currentText += fullText[charIndex]
          messages.value[tempIndex].text = currentText
          charIndex++
          scrollToBottom()
        } else {
          messages.value[tempIndex].isStreaming = false
          clearInterval(typingInterval)
        }
      }, typeSpeed)
    }
  } catch (error) {
    const tempIndex = messages.value.findIndex(msg => msg.id === tempMessageId)
    if (tempIndex !== -1) {
      messages.value[tempIndex] = {
        id: tempMessageId,
        sender: 'assistant',
        text: '抱歉，获取响应失败，请重试',
        isLoading: false
      }
    }
    console.error('请求失败:', error)
  }

  await scrollToBottom()

  console.log(messages.value);
}

const resetConversation = () => {
  messages.value = []
}

// 是否保存对话框
const isSave = ref(true)
const characterChange = ref('')

watch(() => assistant.character, (newVal) => {
  isSave.value = (newVal === characterChange.value)
})

const showConfirmDialog = ref(false)

const openConfirmDialog = () => {
  if (isSave.value) {
    cancelClose()
  }
  showConfirmDialog.value = true
}

const cancelClose = () => {
  showConfirmDialog.value = false
  goBack()
}

const saveAndClose = async () => {
  try {
    const data = {
      id: assistantId,
      ...assistant
    }
    await updateRobotAss(data)
    showConfirmDialog.value = false
    goBack()
  } catch (error) {
    console.error('保存失败:', error)
  }
}

//修改人设
const updateCharacter = async () => {
  try {
    const data = {
      id: assistantId,
      ...assistant
    }
    await updateRobotAss(data)
    characterChange.value = assistant.character
    isSave.value = true
  } catch (error) {
    console.error('更新人设失败:', error)
  }
}

//导航条
const chatContainer = ref(null)
watch(messages, async () => {
  await nextTick(() => {
    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  })
}, { deep: true })

// 封装滚动函数
const scrollToBottom = async () => {
  await nextTick(() => {
    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  })
}
// 处理动画结束事件
const handleAnimationEnd = async () => {
  await scrollToBottom()
}

</script>

<style scoped>
.thin-scrollbar::-webkit-scrollbar {
  width: 0px;
  height: 0px;
}

.thin-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.thin-scrollbar::-webkit-scrollbar-thumb {
  background-color: rgba(148, 163, 184, 0.5);
  border-radius: 3px;
  transition: background-color 0.2s ease;
}

.thin-scrollbar::-webkit-scrollbar-thumb:hover {
  background-color: rgba(148, 163, 184, 0.8);
}

/* 初始隐藏滚动条 */
.thin-scrollbar.hide-scrollbar::-webkit-scrollbar-thumb {
  background-color: transparent;
}

/* 鼠标悬停时显示滚动条 */
.thin-scrollbar.hide-scrollbar:hover::-webkit-scrollbar-thumb {
  background-color: rgba(148, 163, 184, 0.5);
}

/* 动画效果 */
.animate-fadeIn {
  animation: fadeIn 0.3s ease-in-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }

  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* 缩放动画 */
.knowledge-dialog-enter-active,
.knowledge-dialog-leave-active {
  transition: all 0.3s ease-in-out;
}

.knowledge-dialog-enter-from,
.knowledge-dialog-leave-to {
  opacity: 0;
  transform: scale(0.95);
}

/* Markdown样式支持 */
.markdown-content h1 {
  font-size: 1.5rem;
  font-weight: bold;
  margin: 1rem 0;
}

.markdown-content h2 {
  font-size: 1.25rem;
  font-weight: bold;
  margin: 0.75rem 0;
}

.markdown-content p {
  margin: 0.5rem 0;
}

.markdown-content ul,
.markdown-content ol {
  margin: 0.5rem 0 0.5rem 1.5rem;
}

.markdown-content strong {
  font-weight: bold;
}

.markdown-content em {
  font-style: italic;
}

.markdown-content code {
  background-color: rgba(0, 0, 0, 0.1);
  padding: 0.1rem 0.3rem;
  border-radius: 4px;
}

.markdown-content pre {
  background-color: rgba(0, 0, 0, 0.1);
  padding: 1rem;
  border-radius: 8px;
  overflow-x: auto;
}

.markdown-content a {
  color: #3b82f6;
  text-decoration: underline;
}

.flowing-gradient {
  background: linear-gradient(270deg,
      #8280b9, #9367d8, #8299ca);
  background-size: 400% 400%;
  animation: gradientFlow 7s ease infinite;
}

@keyframes gradientFlow {
  0% {
    background-position: 0% 50%;
  }

  50% {
    background-position: 100% 50%;
  }

  100% {
    background-position: 0% 50%;
  }
}


@keyframes float1 {

  0%,
  100% {
    transform: translate(0, 0);
  }

  50% {
    transform: translate(5px, 5px);
  }
}

@keyframes float2 {

  0%,
  100% {
    transform: translate(0, 0);
  }

  50% {
    transform: translate(-5px, 5px);
  }
}

@keyframes float3 {

  0%,
  100% {
    transform: translate(0, 0);
  }

  50% {
    transform: translate(5px, -5px);
  }
}
</style>