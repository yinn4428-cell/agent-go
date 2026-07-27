<template>
  <div class="min-h-screen bg-gradient-to-br from-pink-50 via-indigo-400 to-blue-100">
    <!-- 主内容区 -->
    <main class="container mx-auto px-4 py-8">
      <!-- 页面标题 -->
      <div class="mb-8 flex items-center justify-between">
        <div>
          <h2 class="text-[clamp(1.5rem,3vw,2.5rem)] font-bold text-gray-800">知识库广场</h2>
          <p class="text-gray-600 mt-1">管理和组织你的知识资源</p>
        </div>
        <button @click="goToDetail(detailId)" class="mt-4 mr-2 sm:mt-0 flex items-center gap-2 px-4 py-2 rounded-full 
           bg-white/20 backdrop-blur-md border border-white/30 text-xl font-bold
           text-gray-700 hover:bg-white/30 hover:scale-105 transition-all duration-300
           shadow-sm hover:shadow-md">
          <!-- SVG箭头图标 -->
          <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none"
            stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="15 18 9 12 15 6"></polyline>
          </svg>
          <span class="truncate">返回</span>
        </button>
      </div>

      <!-- 操作工具栏 -->
      <div
        class="bg-white/20 backdrop-blur-md border border-white/30 rounded-2xl shadow-sm p-4 mb-6 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div class="relative w-full md:w-4/5">
          <i class="fa fa-search absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-600"></i>
          <input v-model="searchKeyword" type="text" placeholder="搜索标签、文件名或描述..."
            class="w-full pl-10 pr-4 py-2 bg-white/30 backdrop-blur-sm rounded-xl outline-none transition-all placeholder-gray-600 text-gray-800" />
        </div>
        <div class="flex gap-3">
          <button @click="openAddModal = true"
            class="bg-blue-500 text-white px-4 py-2 rounded-lg hover:bg-blue-600 transition-all flex items-center gap-2">
            <i class="fa fa-plus"></i>
            <span>添加知识库</span>
          </button>
        </div>
      </div>

      <!-- 知识库列表区域 -->
      <div>
        <div class="flex items-center justify-between mb-4 mt-4">
          <h3 class="text-2xl font-semibold text-gray-800">知识库列表</h3>
          <div class="flex items-center gap-2 text-sm text-gray-500">
            <button class="text-blue-500"><i class="fa fa-th-large"></i></button>
            <button class="text-gray-400 hover:text-blue-500"><i class="fa fa-list"></i></button>
          </div>
        </div>

        <!-- 卡片网格布局 -->
        <div class="bg-white/90 backdrop-blur-sm rounded-xl shadow-sm p-6">
          <!-- 无文件提示 -->
          <div v-if="files.length === 0" class="flex flex-col items-center justify-center py-16 text-center">
            <i class="fa fa-file-text-o text-gray-300 text-5xl mb-4"></i>
            <p class="text-gray-500">暂无文件，请添加新文件</p>
            <button @click="openAddModal = true"
              class="mt-4 bg-blue-500 text-white px-4 py-2 rounded-lg hover:bg-blue-600 transition-all flex items-center gap-2">
              <i class="fa fa-plus"></i>
              <span>上传文件</span>
            </button>
          </div>

          <!-- 知识库卡片网格 -->
          <div v-else
            class="max-h-[600px] overflow-y-auto scrollbar-thin scrollbar-thumb-gray-300 scrollbar-track-gray-100 hover:scrollbar-thumb-gray-400">
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              <div v-for="(file, index) in filteredFiles" :key="index"
                class="bg-white border border-gray-200 rounded-lg p-4 hover:shadow-lg transition-all duration-200 cursor-pointer group"
                @click="showKnowledgeFiles(file)">
                <!-- 文件图标和基本信息 -->
                <div class="flex flex-col items-center text-center mb-3">
                  <div
                    class="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center text-blue-500 mb-2 group-hover:bg-blue-200 transition-colors">
                    <i class="fa fa-file-text-o text-lg"></i>
                  </div>
                  <h3 class="font-medium text-gray-900 text-base mb-1 truncate w-full" :title="file.knowledgeName">
                    {{ file.knowledgeName }}
                  </h3>
                </div>

                <!-- 绑定助手信息 -->
                <div class="mb-3">
                  <div class="flex flex-wrap gap-1 justify-center">
                    <span v-if="file.robotNames && file.robotNames.length > 0"
                      v-for="(robotName, idx) in file.robotNames" :key="idx"
                      class="bg-green-100 text-green-800 text-xs px-2 py-0.5 rounded-full">
                      {{ robotName }}
                    </span>
                    <span v-else class="bg-gray-100 text-gray-500 text-xs px-2 py-0.5 rounded-full">
                      未绑定助手
                    </span>
                  </div>
                </div>

                <!-- 更新时间 -->
                <div class="text-center mb-3">
                  <p class="text-xs text-gray-500">{{ file.updatedAt }}</p>
                </div>

                <!-- 操作按钮 -->
                <div
                  class="flex justify-center space-x-2 opacity-0 group-hover:opacity-100 transition-opacity duration-200">
                  <button @click.stop="handleEditFile(file)" class="flex items-center gap-1 px-2 py-1 rounded-md 
                          text-yellow-600 hover:bg-yellow-100 hover:text-yellow-800
                          transition-all duration-200 ease-in-out
                          focus:outline-none focus:ring-2 focus:ring-yellow-200">
                    <i class="fa fa-edit text-xs"></i>
                    <span class="text-xs">编辑</span>
                  </button>

                  <button @click.stop="confirmDelete(file)" class="flex items-center gap-1 px-2 py-1 rounded-md
                          text-red-600 hover:bg-red-50 hover:text-red-800
                          transition-all duration-200 ease-in-out
                          focus:outline-none focus:ring-2 focus:ring-red-200">
                    <i class="fa fa-trash text-xs"></i>
                    <span class="text-xs">删除</span>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 分页 -->
          <div v-if="files.length > 0" class="mt-8 pt-6 border-t border-gray-200/50 flex items-center justify-between">
            <div class="flex-1 flex justify-between sm:hidden">
              <button
                class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50">
                上一页
              </button>
              <button
                class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50">
                下一页
              </button>
            </div>
            <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
              <div>
                <p class="text-sm text-gray-700">
                  显示第 <span class="font-medium">1</span> 到 <span class="font-medium">10</span> 条，共 <span
                    class="font-medium">{{ files.length }}</span> 条结果
                </p>
              </div>
              <div>
                <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                  <button
                    class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50">
                    <span class="sr-only">上一页</span>
                    <i class="fa fa-chevron-left"></i>
                  </button>
                  <button
                    class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-blue-50 text-sm font-medium text-blue-600 hover:bg-blue-100">
                    1
                  </button>
                  <button
                    class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700 hover:bg-gray-50">
                    2
                  </button>
                  <button
                    class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700 hover:bg-gray-50">
                    3
                  </button>
                  <span
                    class="relative inline-flex items-center px-4 py-2 border border-gray-300 bg-white text-sm font-medium text-gray-700">
                    ...
                  </span>
                  <button
                    class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50">
                    <span class="sr-only">下一页</span>
                    <i class="fa fa-chevron-right"></i>
                  </button>
                </nav>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 知识库文件列表模态框组件 -->
    <KnowledgeFilesModal :visible="showFilesModal" :knowledge-id="currentKnowledge.knowledgeId"
      :knowledge-name="currentKnowledge.knowledgeName" :files="knowledgeFiles" :loading="filesLoading"
      @close="handleFilesModalClose" @refresh="handleRefreshFiles" @file-click="handleFileClick"
      @file-download="handleFileDownload" @file-delete="handleFileDelete" />

    <!-- 新增弹窗 -->
    <div v-if="openAddModal" class="fixed inset-0 flex items-center justify-center z-50"
      @click.self="openAddModal = false">
      <div class="absolute inset-0 bg-black/50"></div>
      <div class="relative bg-white rounded-xl shadow-xl w-full max-w-md mx-4 transform transition-all">
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-900">新增知识库</h3>
            <button @click="openAddModal = false" class="text-gray-400 hover:text-gray-500">
              <i class="fa fa-times"></i>
            </button>
          </div>

          <div class="space-y-4">
            <div>
              <label for="fileName" class="block text-sm font-medium text-gray-700 mb-1">知识库名称</label>
              <input v-model="newKnowledgeName" type="text" id="knowledgeName"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all"
                placeholder="请输入知识库名称" />
            </div>

            <div>
              <label for="fileTags" class="block text-sm font-medium text-gray-700 mb-1">绑定助手</label>
              <input v-model="newFileTags" type="text" id="knowledgeId"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all"
                placeholder="请输入助手ID" />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">知识库描述</label>
              <textarea v-model="newFileContent" rows="4"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all"
                placeholder="输入描述..."></textarea>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">上传知识库文件</label>

              <!-- 文件上传区域 -->
              <div v-if="!selectedFile"
                class="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center hover:border-blue-400 transition-colors cursor-pointer"
                @click="$refs.fileInput.click()">
                <i class="fa fa-cloud-upload text-gray-400 text-3xl mb-2"></i>
                <p class="text-sm text-gray-500">点击或拖拽文件到此处上传</p>
                <p class="text-xs text-gray-400 mt-1">支持 PDF, DOCX, TXT 等格式</p>
                <input ref="fileInput" type="file" class="hidden" @change="handleFileUpload" />
              </div>

              <!-- 文件预览区域 -->
              <div v-else class="border-2 border-green-300 bg-green-50 rounded-lg p-4">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
                      <i class="fa fa-file text-green-600 text-lg"></i>
                    </div>
                    <div>
                      <p class="text-sm font-medium text-green-800">{{ selectedFile.name }}</p>
                      <p class="text-xs text-green-600">{{ (selectedFile.size / 1024 / 1024).toFixed(2) }} MB</p>
                    </div>
                  </div>
                  <div class="flex items-center space-x-2">
                    <span
                      class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 text-green-800">
                      <i class="fa fa-check-circle mr-1"></i>
                      已选择
                    </span>
                  </div>
                </div>

                <!-- 重新选择文件按钮 -->
                <div class="mt-3 pt-3 border-t border-green-200">
                  <button @click="$refs.fileInput.click()"
                    class="text-sm text-green-600 hover:text-green-800 transition-colors flex items-center">
                    <i class="fa fa-refresh mr-1"></i>
                    重新选择文件
                  </button>
                </div>

                <input ref="fileInput" type="file" class="hidden" @change="handleFileUpload" />
              </div>
            </div>

          </div>

          <div class="mt-6 flex justify-end gap-3">
            <button @click="openAddModal = false"
              class="px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all">
              取消
            </button>
            <button @click="addFile" :disabled="isCreatingKnowledge"
              class="px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-all disabled:opacity-50 disabled:cursor-not-allowed">
              <span v-if="!isCreatingKnowledge">保存</span>
              <span v-else class="flex items-center gap-2">
                <i class="fa fa-spinner fa-spin"></i>
                {{ creationProgress }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 编辑弹窗 -->
    <div v-if="openEditModal" class="fixed inset-0 flex items-center justify-center z-50"
      @click.self="openEditModal = false">
      <div class="absolute inset-0 bg-black/50"></div>
      <div class="relative bg-white rounded-xl shadow-xl w-full max-w-md mx-4 transform transition-all">
        <div class="p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-900">编辑知识库</h3>
            <button @click="openEditModal = false" class="text-gray-400 hover:text-gray-500">
              <i class="fa fa-times"></i>
            </button>
          </div>

          <div class="space-y-4">
            <div>
              <label for="editFileName" class="block text-sm font-medium text-gray-700 mb-1">名称</label>
              <input v-model="editFileName" type="text"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all" />
            </div>

            <!-- <div>
              <label for="editFileTags" class="block text-sm font-medium text-gray-700 mb-1"></label>
              <input
                v-model="editFileTags"
                type="text"
                id="editFileTags"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all"
              />
            </div> -->

          </div>

          <div class="mt-6 flex justify-end gap-3">
            <button @click="openEditModal = false"
              class="px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all">
              取消
            </button>
            <button @click="updateFile"
              class="px-4 py-2 bg-yellow-500 text-white rounded-lg hover:bg-yellow-600 transition-all">
              更新
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 删除确认弹窗 -->
    <div v-if="openDeleteModal" class="fixed inset-0 flex items-center justify-center z-50"
      @click.self="openDeleteModal = false">
      <div class="absolute inset-0 bg-black/50"></div>
      <div class="relative bg-white rounded-xl shadow-xl w-full max-w-md mx-4 transform transition-all">
        <div class="p-6">
          <div class="text-center mb-4">
            <div class="inline-flex items-center justify-center w-12 h-12 rounded-full bg-red-100 mb-4">
              <i class="fa fa-exclamation-triangle text-red-500 text-xl"></i>
            </div>
            <h3 class="text-lg font-semibold text-gray-900 mb-2">确认删除</h3>
            <p class="text-gray-600">确定要删除这个文件吗？此操作无法撤销。</p>
          </div>

          <div class="flex justify-center gap-3">
            <button @click="openDeleteModal = false"
              class="px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all">
              取消
            </button>
            <button @click="deleteFile"
              class="px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 transition-all">
              删除
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>


<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getRobotAssById } from '../api/assistantRobot'
import { selectKnowledgeListWithFiles, uploadKnowledgeFile, getKnowledgeFileList, deleteKnowledgeFile, createKnowledge, deleteKnowledge, } from '../api/knowledge'
import KnowledgeFilesModal from '../views/KnowledgeFilesModal.vue'

const route = useRoute()
const router = useRouter()
const detailId = route.params.assistantId; // 从路由参数中获取 assistantId 作为 detailId
const goToDetail = (detailId) => {
  if (detailId) {
    router.push(`/detail/${detailId}`)
  } else {
    // 如果没有 detailId，可以跳转到首页或其他默认页面
    router.push('/')
  }
}

// 标签数据
const tags = ref([])

// // 计算属性：按数量排序的标签
// const sortedTags = computed(() => {
//   return [...tags.value].sort((a, b) => b.count - a.count)
// })

// 文件列表输进去
const files = ref([])
// const err = ref('')

// 调用后端接口获取文档数据

// 调用后端接口获取文档数据
const getKnowlegeList = async () => {
  try {
    const fileData = await selectKnowledgeListWithFiles();
    if (fileData && fileData.code === 200) {
      // 处理每个知识库项目
      const processedFiles = await Promise.all(
        fileData.data.map(async (item) => {
          // 获取助手名称列表
          const robotNames = [];
          if (item.robotIdList && item.robotIdList.length > 0) {
            // 并行获取所有助手信息
            const robotPromises = item.robotIdList.map((robotId) =>
              getRobotAssById(robotId)
            );

            try {
              const robotResults = await Promise.all(robotPromises);
              robotResults.forEach((result) => {
                if (result && result.code === 200 && result.data) {
                  robotNames.push(result.data.name);
                } else {
                  robotNames.push("未知助手");
                }
              });
            } catch (error) {
              console.error("获取助手信息失败:", error);
              // 如果获取失败，用ID作为备选
              item.robotIdList.forEach(() => robotNames.push("未知助手"));
            }
          }

          return {
            ...item,
            knowledgeName: item.knowledgeName,
            knowledgeId: item.knowledgeId,
            robotIds: item.robotIdList || [],
            robotNames: robotNames, // 动态获取的助手名称列表
            updatedAt: formatDate(new Date()),
          };
        })
      );

      files.value = processedFiles;
    }
  } catch (error) {
    console.log("获取文件列表失败: ", error);
    showNotification("获取文件列表失败", "error");
  }
};

// 添加日期格式化函数
const formatDate = (date) => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}


/**
 * 知识库模态框
 */
// 知识库文件列表模态框相关
const showFilesModal = ref(false)
const knowledgeFiles = ref([])
const currentKnowledge = ref({})
const filesLoading = ref(false)

// 显示知识库文件列表
const showKnowledgeFiles = async (knowledge) => {
  currentKnowledge.value = knowledge
  showFilesModal.value = true
  await loadKnowledgeFiles(knowledge.knowledgeId)
}

// 加载知识库文件列表
const loadKnowledgeFiles = async (knowledgeId) => {
  filesLoading.value = true
  try {
    const response = await getKnowledgeFileList(knowledgeId)
    if (response && response.code === 200) {
      knowledgeFiles.value = response.data || []
    } else {
      knowledgeFiles.value = []
      showNotification('获取文件列表失败', 'error')
    }
  } catch (error) {
    console.error('获取知识库文件列表失败:', error)
    knowledgeFiles.value = []
    showNotification('获取文件列表失败', 'error')
  } finally {
    filesLoading.value = false
  }
}

// 模态框事件处理
const handleFilesModalClose = () => {
  showFilesModal.value = false
  knowledgeFiles.value = []
  currentKnowledge.value = {}
}

const handleRefreshFiles = () => {
  if (currentKnowledge.value.knowledgeId) {
    loadKnowledgeFiles(currentKnowledge.value.knowledgeId)
  }
}

const handleFileClick = (file) => {
  console.log('点击文件:', file)
  // 可以在这里添加文件预览或其他操作
}

const handleFileDownload = (file) => {
  console.log('下载文件:', file)
  // 实现文件下载逻辑
  showNotification(`开始下载文件: ${file.fileName}`, 'success')
}

const handleFileDelete = async (file) => {
  if (confirm(`确定要删除文件 "${file.fileName}" 吗？`)) {
    try {
      const response = await deleteKnowledgeFile({
        indexId: currentKnowledge.value.knowledgeId,
        fileId: file.fileId
      })

      if (response && response.code === 200) {
        showNotification('文件删除成功', 'success')
        // 刷新文件列表
        await loadKnowledgeFiles(currentKnowledge.value.knowledgeId)
      } else {
        showNotification('文件删除失败', 'error')
      }
    } catch (error) {
      console.error('删除文件失败:', error)
      showNotification('文件删除失败', 'error')
    }
  }
}

// 通知提示
const notification = ref({
  message: '',
  type: 'success' // success 或 error
})
// 显示通知
const showNotification = (message, type = 'success') => {
  notification.value = { message, type }
  setTimeout(() => {
    notification.value.message = ''
  }, 3000)
}


// 搜索关键词
const searchKeyword = ref('')

// 模态框状态
const openAddModal = ref(false)
const openEditModal = ref(false)
const openDeleteModal = ref(false)

// 新增文件表单数据
const newFileName = ref('')
const newFileTags = ref('')
const newFileContent = ref('')
const newKnowledgeName = ref('')

// 编辑文件表单数据
const editFileId = ref(null)
const editFileName = ref('')
const editFileTags = ref('')
const editFileContent = ref('')

// 删除文件数据
const deleteFileId = ref(null)
const deleteFileName = ref('')


// 搜索过滤
const filteredFiles = computed(() => {
  if (!searchKeyword.value.trim()) return files.value

  const keyword = searchKeyword.value.toLowerCase().trim()
  return files.value.filter(file => {
    const basicMatch = file.knowledgeName.toLowerCase().includes(keyword) ||
      file.knowledgeId.toLowerCase().includes(keyword) ||
      (file.robotIds && file.robotIds.some(robotId =>
        robotId.toString().toLowerCase().includes(keyword)
      ))

    // 搜索知识库内的文件信息（如果有的话）
    const fileMatch = file.documentInfo && file.documentInfo.some(doc =>
      doc.fileName && doc.fileName.toLowerCase().includes(keyword)
    )
    return basicMatch || fileMatch
  })
})


// 处理文件上传
const selectedFile = ref(null)
const filePreview = ref('')

// 修改 handleFileUpload 方法
const handleFileUpload = (event) => {
  const file = event.target.files[0]
  if (file) {
    selectedFile.value = file
    newFileName.value = file.name
    filePreview.value = `${file.name} (${(file.size / 1024 / 1024).toFixed(2)} MB)`
    showNotification(`文件 "${file.name}" 已选择`, 'success')
  }
}

// 添加清除选中文件的方法
const clearSelectedFile = () => {
  selectedFile.value = null
  const fileInput = document.querySelector('input[type="file"]')
  if (fileInput) {
    fileInput.value = ''
  }
}

// 在data中添加加载状态
const isCreatingKnowledge = ref(false)
const creationProgress = ref('')

// 修改addFile方法
const addFile = async () => {
  if (!newKnowledgeName.value.trim()) {
    showNotification('请输入知识库名称', 'error')
    return
  }

  if (!newFileTags.value.trim()) {
    showNotification('请输入助手ID', 'error')
    return
  }

  if (!selectedFile.value) {
    showNotification('请选择要上传的文件', 'error')
    return
  }

  try {
    isCreatingKnowledge.value = true
    creationProgress.value = '正在上传文件...'

    // 第一步：上传文件
    const formData = new FormData()
    formData.append('file', selectedFile.value)

    const uploadResult = await uploadKnowledgeFile(formData)

    if (!uploadResult || uploadResult.code !== 200) {
      throw new Error(uploadResult?.message || '文件上传失败')
    }

    creationProgress.value = '正在创建知识库...'

    // 第二步：创建知识库
    const createKnowledgeData = {
      robotId: parseInt(newFileTags.value),
      fileId: uploadResult.data,
      name: newKnowledgeName.value,
      description: newFileContent.value || ''
    }

    const createResult = await createKnowledge(createKnowledgeData)

    if (!createResult || createResult.code !== 200) {
      throw new Error(createResult?.message || '知识库创建失败')
    }

    showNotification('知识库创建成功！', 'success')

    // 重置表单
    newFileName.value = ''
    newFileTags.value = ''
    newFileContent.value = ''
    newKnowledgeName.value = ''
    clearSelectedFile()

    // 关闭弹窗
    openAddModal.value = false

    // 刷新知识库列表
    await getKnowlegeList()
  } catch (error) {
    console.error('创建知识库失败:', error)
    showNotification(`创建知识库失败: ${error.message || '未知错误'}`, 'error')
  } finally {
    isCreatingKnowledge.value = false
    creationProgress.value = ''
  }
}

// 编辑表单自动填入当前数据
const handleEditFile = (file) => {
  editFileId.value = file.id
  editFileName.value = file.knowledgeName
  editFileTags.value = file.tags
  openEditModal.value = true
}

// 更新文件
const updateFile = () => {
  if (!editFileName.value.trim()) {
    showNotification('文件名不能为空', 'error')
    return
  }

  openEditModal.value = false
  showNotification('文件更新成功', 'success')
}

// 删除知识库
const confirmDelete = (file) => {
  deleteFileId.value = file.knowledgeId  // 使用knowledgeId而不是id
  deleteFileName.value = file.knowledgeName  // 使用knowledgeName而不是name
  openDeleteModal.value = true
}

const deleteFile = async () => {
  try {
    // 调用后端删除知识库接口
    const result = await deleteKnowledge({
      indexId: deleteFileId.value
    })

    if (result && result.code === 200) {
      // 从本地列表中移除已删除的知识库
      const index = files.value.findIndex(file => file.knowledgeId === deleteFileId.value)
      if (index !== -1) {
        files.value.splice(index, 1)
      }

      openDeleteModal.value = false
      showNotification('知识库删除成功', 'success')
    } else {
      throw new Error(result?.message || '删除失败')
    }
  } catch (error) {
    console.error('删除知识库失败:', error)
    showNotification(`删除知识库失败: ${error.message || '未知错误'}`, 'error')
  }
}

// 页面加载完成后执行
onMounted(async () => {
  await getKnowlegeList()
})
</script>

<style scoped>
/* 自定义样式 */
.hover-scale {
  transition: transform 0.2s ease-in-out;
}

.hover-scale:hover {
  transform: scale(1.05);
}
</style>