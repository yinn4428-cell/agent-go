<template>
  <div v-if="visible" class="fixed inset-0 flex items-center justify-center z-50" @click.self="handleClose">
    <div class="absolute inset-0 bg-black/50"></div>
    <div
      class="relative bg-white rounded-xl shadow-xl w-full max-w-4xl mx-4 max-h-[80vh] overflow-hidden transform transition-all">
      <div class="p-6">
        <!-- 模态框头部 -->
        <div class="flex items-center justify-between mb-4">
          <div>
            <h3 class="text-lg font-semibold text-gray-900">{{ knowledgeName }} - 文件列表</h3>
            <p class="text-sm text-gray-500 mt-1">共 {{ files.length }} 个文件</p>
          </div>
          <div class="flex items-center space-x-2">
            <!-- 添加文件按钮 -->
            <button @click="toggleUploadMode"
              class="bg-blue-500 text-white px-3 py-2 rounded-lg hover:bg-blue-600 transition-all flex items-center space-x-1"
              :class="{ 'bg-gray-500 hover:bg-gray-600': showUploadMode }" :title="showUploadMode ? '返回文件列表' : '添加文件'">
              <i :class="showUploadMode ? 'fa fa-arrow-left' : 'fa fa-plus'"></i>
              <span class="hidden sm:inline">{{ showUploadMode ? '返回' : '添加文件' }}</span>
            </button>
            <button @click="handleClose" class="text-gray-400 hover:text-gray-500 transition-colors">
              <i class="fa fa-times text-xl"></i>
            </button>
          </div>
        </div>

        <!-- 上传模式 -->
        <div v-if="showUploadMode" class="space-y-4">
          <!-- 文件上传区域 -->
          <div
            class="border-2 border-dashed border-gray-300 rounded-lg p-8 text-center hover:border-blue-400 transition-colors cursor-pointer"
            :class="{ 'border-blue-400 bg-blue-50': isDragOver }" @dragover.prevent="isDragOver = true"
            @dragleave.prevent="isDragOver = false" @drop.prevent="handleFileDrop" @click="$refs.fileInput.click()">
            <div v-if="!selectedFile">
              <i class="fa fa-cloud-upload text-gray-400 text-4xl mb-4"></i>
              <p class="text-gray-600 mb-2 text-lg">点击选择文件或拖拽文件到此处</p>
              <p class="text-sm text-gray-400">支持 PDF、Word、Excel、PowerPoint、文本文件等</p>
            </div>

            <div v-else class="flex items-center justify-center space-x-3">
              <i :class="getFileIcon(selectedFile.name)" class="text-blue-500 text-3xl"></i>
              <div class="text-left">
                <p class="text-lg font-medium text-gray-900">{{ selectedFile.name }}</p>
                <p class="text-sm text-gray-500">{{ formatFileSize(selectedFile.size) }}</p>
              </div>
              <button @click.stop="selectedFile = null" class="text-red-500 hover:text-red-600 transition-colors p-2">
                <i class="fa fa-times text-xl"></i>
              </button>
            </div>
          </div>

          <!-- 隐藏的文件输入 -->
          <input ref="fileInput" type="file" class="hidden" @change="handleFileSelect"
            accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.md" />

          <!-- 上传进度 -->
          <div v-if="uploading" class="space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-sm text-gray-600">
                {{ uploadProgress <= 60 ? '正在上传文件...' : uploadProgress <= 90 ? '正在处理文件...' : '即将完成...' }} </span>
                  <span class="text-sm text-gray-600">{{ uploadProgress }}%</span>
            </div>
            <div class="w-full bg-gray-200 rounded-full h-3">
              <div class="bg-blue-500 h-3 rounded-full transition-all duration-300"
                :style="{ width: uploadProgress + '%' }"></div>
            </div>
            <div class="text-xs text-gray-500 text-center">
              文件上传可能需要一些时间，请耐心等待
            </div>
          </div>

          <!-- 上传按钮 -->
          <div class="flex space-x-3">
            <button @click="uploading ? handleAbortUpload() : toggleUploadMode()"
              class="flex-1 px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all"
              :class="{ 'border-red-300 text-red-600 hover:bg-red-50': uploading }">
              {{ uploading ? '中断上传' : '取消' }}
            </button>
            <button @click="handleUploadFile"
              class="flex-1 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-all disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!selectedFile || uploading">
              <span v-if="uploading">上传中...</span>
              <span v-else>上传文件</span>
            </button>
          </div>
        </div>

        <!-- 文件列表模式 -->
        <div v-else>
          <!-- 搜索栏 -->
          <div class="mb-4">
            <div class="relative">
              <i class="fa fa-search absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400"></i>
              <input v-model="searchKeyword" type="text" placeholder="搜索文件名..."
                class="w-full pl-10 pr-4 py-2 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none transition-all" />
            </div>
          </div>

          <!-- 文件网格布局 -->
          <div class="overflow-y-auto max-h-[50vh]">
            <div v-if="loading" class="flex items-center justify-center py-16">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
              <span class="ml-2 text-gray-500">加载中...</span>
            </div>

            <div v-else-if="filteredFiles.length === 0"
              class="flex flex-col items-center justify-center py-16 text-center">
              <i class="fa fa-file-text-o text-gray-300 text-5xl mb-4"></i>
              <p class="text-gray-500">{{ searchKeyword ? '未找到匹配的文件' : '该知识库暂无文件' }}</p>
            </div>

            <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4">
              <div v-for="(file, index) in filteredFiles" :key="file.fileId || index"
                class="bg-gray-50 rounded-lg p-4 hover:bg-gray-100 transition-all duration-200 cursor-pointer group hover:shadow-md"
                @click="handleFileClick(file)">
                <div class="flex flex-col items-center text-center">
                  <!-- 文件图标 -->
                  <div
                    class="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center text-blue-500 mb-2 group-hover:bg-blue-200 transition-colors">
                    <i :class="getFileIcon(file.fileName)" class="text-lg"></i>
                  </div>

                  <!-- 文件名 -->
                  <div class="text-sm font-medium text-gray-900 truncate w-full mb-1" :title="file.fileName">
                    {{ file.fileName }}
                  </div>

                  <!-- 文件信息 -->
                  <div class="text-xs text-gray-500">
                    {{ formatDate(file.createdAt) }}
                  </div>

                  <!-- 文件大小（如果有） -->
                  <div v-if="file.fileSize" class="text-xs text-gray-400 mt-1">
                    {{ formatFileSize(file.fileSize) }}
                  </div>
                </div>

                <!-- 悬停时显示的操作按钮 -->
                <div
                  class="opacity-0 group-hover:opacity-100 transition-opacity duration-200 mt-2 flex justify-center space-x-1">
                  <button @click.stop="handleDownload(file)"
                    class="text-xs bg-blue-500 text-white px-2 py-1 rounded hover:bg-blue-600 transition-colors"
                    title="下载文件">
                    <i class="fa fa-download"></i>
                  </button>
                  <button @click.stop="handleDelete(file)"
                    class="text-xs bg-red-500 text-white px-2 py-1 rounded hover:bg-red-600 transition-colors"
                    title="删除文件">
                    <i class="fa fa-trash"></i>
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 模态框底部 -->
          <div class="mt-6 flex justify-between items-center">
            <div class="text-sm text-gray-500">
              显示 {{ filteredFiles.length }} / {{ files.length }} 个文件
            </div>
            <div class="flex space-x-3">
              <button @click="handleRefresh"
                class="px-4 py-2 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all flex items-center space-x-1">
                <i class="fa fa-refresh"></i>
                <span>刷新</span>
              </button>
              <button @click="handleClose"
                class="px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-all">
                关闭
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { uploadFileToKnowledge } from '../api/knowledge'

// Props
const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  knowledgeId: {
    type: String,
    required: true
  },
  knowledgeName: {
    type: String,
    required: true
  },
  files: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  }
})

// Emits
const emit = defineEmits([
  'close',
  'refresh',
  'file-click',
  'file-download',
  'file-delete',
  'file-uploaded'
])

// 响应式数据
const searchKeyword = ref('')
const showUploadMode = ref(false)
const selectedFile = ref(null)
const uploading = ref(false)
const uploadProgress = ref(0)
const isDragOver = ref(false)
const abortController = ref(null) // 添加中断控制器


// 计算属性
const filteredFiles = computed(() => {
  if (!searchKeyword.value.trim()) return props.files

  const keyword = searchKeyword.value.toLowerCase().trim()
  return props.files.filter(file =>
    file.fileName.toLowerCase().includes(keyword)
  )
})

// 方法
const handleClose = () => {
  // 如果正在上传，先中断上传
  if (uploading.value && abortController.value) {
    abortController.value.abort()
  }

  searchKeyword.value = ''
  showUploadMode.value = false
  selectedFile.value = null
  uploading.value = false
  uploadProgress.value = 0
  abortController.value = null
  emit('close')
}

const handleRefresh = () => {
  emit('refresh')
}

const handleFileClick = (file) => {
  emit('file-click', file)
}

const handleDownload = (file) => {
  emit('file-download', file)
}

const handleDelete = (file) => {
  emit('file-delete', file)
}

// 切换上传模式
const toggleUploadMode = () => {
  // 如果正在上传，先中断上传
  if (uploading.value && abortController.value) {
    abortController.value.abort()
  }

  showUploadMode.value = !showUploadMode.value
  if (!showUploadMode.value) {
    selectedFile.value = null
    uploading.value = false
    uploadProgress.value = 0
  }
}

// 文件选择处理
const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) {
    selectedFile.value = file
  }
}

// 拖拽文件处理
const handleFileDrop = (event) => {
  isDragOver.value = false
  const files = event.dataTransfer.files
  if (files.length > 0) {
    selectedFile.value = files[0]
  }
}

// 中断上传
const handleAbortUpload = () => {
  if (abortController.value) {
    abortController.value.abort()
    uploading.value = false
    uploadProgress.value = 0
    abortController.value = null
    console.log('用户取消了文件上传')
  }
}

// 上传文件处理
const handleUploadFile = async () => {
  if (!selectedFile.value) return

  try {
    uploading.value = true
    uploadProgress.value = 0

    // 创建中断控制器
    abortController.value = new AbortController()

    // 改进的进度回调函数
    const onProgress = (progress) => {
      uploadProgress.value = Math.min(progress, 100)

      // 添加进度阶段提示
      if (progress <= 60) {
        console.log('正在上传文件...')
      } else if (progress <= 90) {
        console.log('正在处理文件...')
      } else {
        console.log('即将完成...')
      }
    }

    // 模拟更平滑的进度更新
    const progressInterval = setInterval(() => {
      if (uploadProgress.value < 50 && uploading.value) {
        uploadProgress.value = Math.min(uploadProgress.value + 2, 50)
      }
    }, 200)

    // 调用上传API
    const result = await uploadFileToKnowledge(
      selectedFile.value,
      props.knowledgeId,
      onProgress,
      abortController.value
    )

    clearInterval(progressInterval)

    if (result && result.code === 200) {
      // 上传成功
      setTimeout(() => {
        uploading.value = false
        uploadProgress.value = 0
        selectedFile.value = null
        showUploadMode.value = false
        abortController.value = null

        // 触发刷新文件列表
        emit('file-uploaded')
        emit('refresh')

        // 显示成功提示
        console.log('文件上传成功')
      }, 500)
    } else {
      throw new Error(result?.message || '上传失败')
    }
  } catch (error) {
    clearInterval(progressInterval)
    uploading.value = false
    uploadProgress.value = 0
    abortController.value = null

    if (error.message === '上传已被用户取消') {
      console.log('上传已取消')
      // 不显示错误提示，因为是用户主动取消
    } else {
      console.error('上传文件失败:', error)
      alert('上传文件失败: ' + error.message)
    }
  }
}

// 根据文件扩展名返回对应图标
const getFileIcon = (fileName) => {
  if (!fileName) return 'fa fa-file-o'

  const ext = fileName.split('.').pop()?.toLowerCase()
  const iconMap = {
    'pdf': 'fa fa-file-pdf-o',
    'doc': 'fa fa-file-word-o',
    'docx': 'fa fa-file-word-o',
    'xls': 'fa fa-file-excel-o',
    'xlsx': 'fa fa-file-excel-o',
    'ppt': 'fa fa-file-powerpoint-o',
    'pptx': 'fa fa-file-powerpoint-o',
    'txt': 'fa fa-file-text-o',
    'md': 'fa fa-file-text-o',
    'jpg': 'fa fa-file-image-o',
    'jpeg': 'fa fa-file-image-o',
    'png': 'fa fa-file-image-o',
    'gif': 'fa fa-file-image-o',
    'zip': 'fa fa-file-archive-o',
    'rar': 'fa fa-file-archive-o',
    '7z': 'fa fa-file-archive-o'
  }

  return iconMap[ext] || 'fa fa-file-o'
}

// 格式化日期
const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  })
}

// 格式化文件大小
const formatFileSize = (bytes) => {
  if (!bytes) return ''
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

// 监听visible变化，重置状态
watch(() => props.visible, (newVal) => {
  if (!newVal) {
    searchKeyword.value = ''
    showUploadMode.value = false
    selectedFile.value = null
    uploading.value = false
    uploadProgress.value = 0
  }
})
</script>

<style scoped>
/* 自定义滚动条样式 */
.overflow-y-auto::-webkit-scrollbar {
  width: 6px;
}

.overflow-y-auto::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.overflow-y-auto::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.overflow-y-auto::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>