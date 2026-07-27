<template>
    <!-- 主对话框容器 - 采用flex布局并排显示两个对话框 -->
    <div class=" items-center fixed inset-0 z-50 flex justify-center">
        <div class="w-full flex items-center justify-center p-4 space-x-4 ">
            <!-- 主对话框 -->
            <Transition name="slide-left">
                <div v-if="!isOpenUpload && !isEditDialogOpen"
                    class="bg-white rounded-xl p-6 w-[500px] overflow-auto z-50 h-[60vh] relative shadow-lg transition-all duration-300 hover:shadow-xl thin-scrollbar">
                    <!-- 对话框头部 -->
                    <div class="flex justify-between items-center mb-6 pb-3 border-b border-gray-100">
                        <h3 class="text-lg font-semibold text-gray-800">知识库管理</h3>
                        <button @click="$emit('close')"
                            class="text-slate-400 hover:text-slate-600 p-1 rounded-full hover:bg-slate-100 transition-colors">
                            <X />
                        </button>
                    </div>

                    <!-- 创建知识库区域 -->
                    <div class="mb-6 p-5 bg-gray-50 rounded-lg shadow-sm">
                        <h4 class="text-md font-semibold mb-4 text-gray-800">创建新知识库</h4>

                        <!-- 步骤1: 上传文件 -->
                        <div class="mb-4">
                            <button @click="isOpenUpload = true"
                                class="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2.5 rounded-lg flex items-center transition-all duration-300 transform hover:scale-105 active:scale-95 shadow-md hover:shadow-lg">
                                <Plus class="mr-2 h-4 w-4" /> 选择文件上传
                            </button>

                            <!-- 已选择的文件显示 -->
                            <div v-if="selectedFiles.length > 0" class="mt-3">
                                <p class="text-sm text-gray-600 mb-2">已选择的文件:</p>
                                <div class="space-y-2">
                                    <div v-for="file in selectedFiles" :key="file.fileId"
                                        class="flex items-center justify-between p-2 bg-white rounded border border-gray-100 hover:border-gray-200 transition-all duration-200">
                                        <span class="text-sm">{{ file.name }}</span>
                                        <button @click="removeSelectedFile(file)"
                                            class=" text-sm p-1 rounded-full hover:bg-slate-100 transition-colors">
                                            <FileX></FileX>
                                        </button>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- 步骤2: 输入知识库名称 -->
                        <div class="mb-4">
                            <input v-model="newKnowledgeName" placeholder="请输入知识库名称"
                                class="w-full border border-gray-200 rounded-lg px-[14px] py-2.5 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all duration-200 shadow-sm hover:border-gray-300"
                                :disabled="selectedFiles.length === 0" />
                        </div>
                        <!-- 知识库描述 -->
                        <div class="mb-4">
                            <textarea v-model="newKnowledgeDescription" placeholder="请输入知识库描述"
                                class="w-full border border-gray-200 rounded-lg px-[14px] py-2.5 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all duration-200 shadow-sm hover:border-gray-300"
                                :disabled="selectedFiles.length === 0" />
                        </div>

                        <!-- 步骤3: 创建知识库 -->
                        <div class="mb-4">
                            <button @click="createKnowledgeWithFiles" :disabled="!canCreateKnowledge"
                                class="bg-green-600 hover:bg-green-700 disabled:bg-gray-300 disabled:cursor-not-allowed text-white px-4 py-2.5 rounded-lg transition-all duration-300 transform hover:scale-105 active:scale-95 shadow-md hover:shadow-lg">
                                {{ isCreating ? '创建中...' : '创建知识库' }}
                            </button>
                        </div>
                    </div>

                    <!-- 现有知识库标题和查看按钮 -->
                    <div class="mt-6">
                        <div class="flex justify-between items-center">
                            <h4 class="text-md font-semibold text-gray-700">现有知识库</h4>
                            <button @click="openKnowledgeList"
                                class="text-indigo-600 hover:text-indigo-800 flex items-center font-medium transition-colors">
                                <span class="mr-1">查看全部</span>
                                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                                        d="M9 5l7 7-7 7" />
                                </svg>
                            </button>
                        </div>
                    </div>
                </div>
            </Transition>
            <!-- 知识库列表面板-->
            <Transition name="slide-right">
                <div v-if="isOpenKnowledgeList && !isEditDialogOpen && !isOpenUpload"
                    class="thin-scrollbar w-[500px] bg-white rounded-xl shadow-lg z-50 overflow-auto h-[60vh] transition-all duration-300 hover:shadow-xl">
                    <div class="p-6">
                        <div class="flex justify-between items-center mb-4">
                            <h3 class="text-lg font-semibold">知识库列表</h3>
                            <button @click="isOpenKnowledgeList = false"
                                class="text-slate-500 hover:text-slate-700 p-1 rounded-full hover:bg-slate-100 transition-colors">
                                <X />
                            </button>
                        </div>
                        <!-- 知识库列表展示 -->
                        <div class="space-y-3">
                            <div v-for="item in localKnowledgeList" :key="item.id"
                                class="flex items-center justify-between p-4 bg-white rounded-lg border border-gray-100 hover:bg-gray-50 hover:border-gray-200 transition-all duration-200 transform hover:translate-x-1">
                                <div class="flex-1 min-w-0">
                                    <h5 class="font-medium text-gray-800 truncate">{{ item.knowledgeName }}</h5>
                                    <p class="text-sm text-gray-500 mt-1">描述: {{ item.knowledgeDescription }}</p>
                                    <div v-if="item.documentInfo && item.documentInfo.length > 0" class="mt-2">
                                        <p class="text-xs text-gray-400">关联文件:</p>
                                        <div class="flex flex-wrap gap-1 mt-1">
                                            <span v-for="doc in item.documentInfo" :key="doc.fileId"
                                                class="text-xs bg-gray-100 px-2 py-1 rounded truncate max-w-[120px]">
                                                {{ doc.fileName }}
                                            </span>
                                        </div>
                                    </div>
                                </div>
                                <div class="flex space-x-2 flex-shrink-0 ml-4">
                                    <button @click="editKnowledge(item)"
                                        class="text-blue-600 hover:text-blue-700 text-sm px-3 py-1.5 rounded border border-blue-100 hover:bg-blue-50 whitespace-nowrap transition-all duration-200">
                                        编辑
                                    </button>
                                    <button @click="deleteKnowledge(item.id)"
                                        class="text-red-600 hover:text-red-700 text-sm px-3 py-1.5 rounded border border-red-100 hover:bg-red-50 whitespace-nowrap transition-all duration-200">
                                        删除
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </Transition>
        </div>
        <!-- 编辑弹窗 -->
        <div v-if="isEditDialogOpen && !isOpenUpload"
            class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <div class="bg-white rounded-xl shadow-xl w-full max-w-3xl max-h-[90vh] flex flex-col">
                <!-- 对话框头部 -->
                <div class="border-b border-gray-200 px-6 py-4 flex justify-between items-center">
                    <h3 class="text-xl font-semibold text-gray-800">编辑知识库</h3>
                    <button @click="cancelEditDialog"
                        class="text-slate-500 hover:text-slate-700 p-1 rounded-full hover:bg-slate-100 transition-colors">
                        <X class="h-5 w-5" />
                    </button>
                </div>

                <!-- 对话框内容 -->
                <div class="flex-1 overflow-auto p-6 space-y-6">
                    <!-- 知识库信息编辑 -->
                    <div class="space-y-4">
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-2">知识库名称</label>
                            <input v-model="editingKnowledge.knowledgeName"
                                class="w-full border border-gray-300 rounded-lg px-[14px] py-2.5 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all duration-200 shadow-sm" />
                        </div>

                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-2">知识库描述</label>
                            <textarea v-model="editingKnowledge.knowledgeDescription"
                                class="w-full border border-gray-300 rounded-lg px-[14px] py-2.5 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all duration-200 shadow-sm min-h-[100px]"
                                placeholder="请输入知识库描述"></textarea>
                        </div>
                    </div>

                    <!-- 知识库文件列表 -->
                    <div>
                        <div class="flex justify-between items-center mb-2">
                            <h4 class="text-lg font-medium text-gray-800">关联文件</h4>
                            <button @click="openEditUploadDialog"
                                class="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg text-sm transition-all duration-300 transform hover:scale-105 active:scale-95">
                                添加文件
                            </button>
                        </div>
                        <div v-if="isLoadingFiles" class="text-center py-10">加载文件中...</div>
                        <div v-else-if="knowledgeFiles.length === 0" class="text-center py-10 text-gray-500">暂无关联文件
                        </div>
                        <div v-else class="space-y-3">
                            <div v-for="file in knowledgeFiles" :key="file.fileId"
                                class="flex items-center justify-between p-3 bg-gray-50 rounded-lg border border-gray-100">
                                <div class="flex items-center">
                                    <div class="bg-blue-100 p-2 rounded mr-3">
                                        <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor"
                                            viewBox="0 0 24 24">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                                                d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" />
                                        </svg>
                                    </div>
                                    <div>
                                        <p class="font-medium text-gray-800">{{ file.fileName }}</p>
                                        <p class="text-sm text-gray-500">{{ file.updated_at }}</p>
                                    </div>
                                </div>
                                <button @click="deleteFile(file.fileId)"
                                    class="p-2 rounded-full hover:bg-slate-100 transition-colors">
                                    <FileX />
                                </button>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- 对话框底部 -->
                <div class="border-t border-gray-200 px-6 py-4 flex justify-end space-x-3">
                    <button @click="cancelEditDialog"
                        class="px-4 py-2.5 border border-gray-300 rounded-lg text-gray-700 hover:bg-gray-50 transition-all duration-300">
                        取消
                    </button>
                    <button @click="updateKnowledge"
                        class="bg-green-600 hover:bg-green-700 text-white px-4 py-2.5 rounded-lg transition-all duration-300 transform hover:scale-105 active:scale-95 shadow-md hover:shadow-lg">
                        保存修改
                    </button>
                </div>
            </div>
        </div>
        <!-- 上传文件对话框 -->
        <div v-if="isOpenUpload" class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <div
                class="bg-white rounded-xl p-6 w-[700px] max-h-[90vh] overflow-auto shadow-xl transform transition-all duration-300 scale-100">
                <div class="flex justify-between items-center mb-4">
                    <h3 class="text-lg font-semibold">上传文件</h3>
                    <button @click="isOpenUpload = false"
                        class="text-slate-500 hover:text-slate-700 p-1 rounded-full hover:bg-slate-100 transition-colors">
                        <X />
                    </button>
                </div>
                <UploadFile @uploadComplete="handleUploadComplete" @upload-all-complete="handleUploadAllComplete" />
            </div>
        </div>
        <!-- 阴影 -->
        <div v-if="isOpenUpload || isEditDialogOpen || isOpenKnowledgeList || true"
            class="fixed inset-0 bg-black bg-opacity-30 z-40 backdrop-blur-sm transition-opacity duration-300">
        </div>
    </div>



</template>

<script setup>
import { ref, watch, computed } from 'vue'
import { createKnowledge, deleteKnowledge as deleteKnowledgeApi, updateKnowledge as updateKnowledgeApi, getKnowledgeFileList, updateKnowledgeInfo, deleteKnowledgeFile } from '../api/knowledge'
import UploadFile from './Upload.vue'
import { FileX, Plus, X } from 'lucide-vue-next'

const props = defineProps({
    knowledgeList: Array,
    robotId: {
        type: [String, Number],
        required: true
    }
})
const emit = defineEmits(['close', 'refresh'])

const isOpenUpload = ref(false)
const isOpenKnowledgeList = ref(false)
const isCreating = ref(false)
const selectedFiles = ref([])
const newKnowledgeName = ref('')
const editingKnowledge = ref(null)
const newKnowledgeDescription = ref('')

const localKnowledgeList = ref([])
watch(() => props.knowledgeList, (val) => {
    localKnowledgeList.value = JSON.parse(JSON.stringify(val || []))
}, { immediate: true })

// 计算属性：是否可以创建知识库
const canCreateKnowledge = computed(() => {
    return selectedFiles.value.length > 0 && newKnowledgeName.value.trim() !== '' && !isCreating.value
})

//编辑模式下的上传
const isEditUpload = ref(false)
// 打开编辑模式上传对话框
const openEditUploadDialog = () => {
    isEditUpload.value = true
    isOpenUpload.value = true
}

// 处理上传完成逻辑
const handleUploadComplete = async (newFiles) => {
    if (newFiles && newFiles.length > 0) {
        if (isEditUpload.value) {
            // 编辑模式：添加文件到现有知识库
            for (const file of newFiles) {
                const updateResponse = await updateKnowledgeApi({
                    indexId: editingKnowledge.value?.id,
                    fileId: file.fileId
                })
                if (!updateResponse) {
                    throw new Error(`添加文件失败: ${updateResponse?.message || '未知错误'}`)
                }

                // 手动添加新文件到本地列表，实现即时显示
                knowledgeFiles.value.push({
                    fileId: file.fileId,
                    fileName: file.name,
                    updated_at: new Date().toLocaleString()
                })
            }
            // 移除原有的editKnowledge调用，避免重复请求
            isEditUpload.value = false
        } else {
            // 创建模式：原有逻辑
            selectedFiles.value.push(...newFiles)
        }
    }
}

// 修改：所有文件上传完成后关闭对话框
const handleUploadAllComplete = () => {
    isOpenUpload.value = false
    if (isEditUpload.value) {
        // alert('文件已成功添加到知识库！')
    }
}

// 移除已选择的文件
const removeSelectedFile = (file) => {
    const index = selectedFiles.value.findIndex(f => f.fileId === file.fileId)
    if (index !== -1) {
        selectedFiles.value.splice(index, 1)
    }
}

// 打开知识库列表
const openKnowledgeList = () => {
    isOpenKnowledgeList.value = true
}

const knowledgeData = ref({
    robotId: 0,
    fileId: 0,
    name: '',
    description: ''
})

// 删除文件
const deleteFile = async (fileId) => {
    try {
        const response = await deleteKnowledgeFile({
            indexId: editingKnowledge.value.id,
            fileId: fileId
        })
        if (!response) {
            throw new Error(`删除文件失败: ${response?.message || '未知错误'}`)
        }
        // 刷新文件列表
        knowledgeFiles.value = knowledgeFiles.value.filter(file => file.fileId !== fileId);
        emit('refresh')
    } catch (error) {
        console.error('删除文件失败:', error)
        alert(`删除文件失败: ${error.message}`)
    }
}

// 创建知识库（为每个文件创建一个知识库）
const createKnowledgeWithFiles = async () => {
    if (!canCreateKnowledge.value) return

    isCreating.value = true

    console.log('selectedFiles', selectedFiles.value);

    try {
        if (selectedFiles.value.length === 0) return

        // 1. 处理第一个文件 - 创建知识库
        const firstFile = selectedFiles.value[0]
        knowledgeData.value = {
            robotId: parseInt(props.robotId),
            fileId: firstFile.fileId,
            name: newKnowledgeName.value,
            description: newKnowledgeDescription.value
        }

        const createResponse = await createKnowledge(knowledgeData.value)
        if (!createResponse) {
            throw new Error(`创建知识库失败: ${createResponse?.message || '未知错误'}`)
        }
        const knowledgeId = createResponse.data

        // 2. 处理剩余文件 - 更新知识库
        for (let i = 1; i < selectedFiles.value.length; i++) {
            const file = selectedFiles.value[i]
            const updateResponse = await updateKnowledgeApi({
                indexId: knowledgeId,
                fileId: file.fileId
            })

            if (!updateResponse) {
                throw new Error(`更新知识库失败: ${updateResponse?.message || '未知错误'}`)
            }
        }

        // 3. 清理状态并刷新
        selectedFiles.value = []
        newKnowledgeName.value = ''
        newKnowledgeDescription.value = ''
        emit('refresh')
        // alert('所有文件已成功添加到知识库！')

    } catch (error) {
        console.error('处理知识库失败:', error)
        alert(`处理知识库失败: ${error.message}`)
    } finally {
        isCreating.value = false
    }
}

// 编辑知识库
const isEditDialogOpen = ref(false)
const knowledgeFiles = ref([])
const isLoadingFiles = ref(false)

const editKnowledge = async (item) => {
    editingKnowledge.value = { ...item }
    isLoadingFiles.value = true
    try {
        // 调用获取文件列表接口
        console.log(item.id);
        const response = await getKnowledgeFileList(item.id)
        console.log('response', response);
        knowledgeFiles.value = response.data || []
    } catch (error) {
        console.error('获取知识库文件失败:', error)
        knowledgeFiles.value = []
    } finally {
        isLoadingFiles.value = false
    }
    isEditDialogOpen.value = true
}

// 添加取消编辑对话框函数
const cancelEditDialog = () => {
    isEditDialogOpen.value = false
    editingKnowledge.value = null
    knowledgeFiles.value = []
}

// 更新知识库
const updateKnowledge = async () => {
    try {
        const response = await updateKnowledgeInfo({
            knowledgeId: editingKnowledge.value.id,
            name: editingKnowledge.value.knowledgeName,
            description: editingKnowledge.value.knowledgeDescription
        })
        if (!response) {
            throw new Error(`更新知识库失败: ${response?.message || '未知错误'}`)
        }
        emit('refresh')
        cancelEditDialog()
    } catch (error) {
        console.error('更新知识库失败:', error)
        alert(`更新知识库失败: ${error.message}`)
    }
}

// 删除知识库
const deleteKnowledge = async (id) => {
    // if (!confirm('确定要删除这个知识库吗？此操作不可恢复。')) {
    //     return
    // }

    try {
        const response = await deleteKnowledgeApi({ indexId: id })

        if (!response) {
            throw new Error(`删除知识库失败: ${response?.message || '未知错误'}`)
        }

        emit('refresh')
        // alert('知识库删除成功！')

    } catch (error) {
        console.error('删除知识库失败:', error)
        alert(`删除知识库失败: ${error.message}`)
    }
}
//计算文件大小
const formatFileSize = (bytes) => {
    if (bytes === 0) return '0 Bytes'
    const k = 1024
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}
</script>

<style>
/* 右侧滑入动画 */
.slide-right-enter-active,
.slide-right-leave-active {
    transition: all 0.5s cubic-bezier(0.34, 1.56, 0.64, 1);
}

.slide-right-enter-from {
    opacity: 0;
    transform: translateX(20px);
}

.slide-right-enter-to {
    opacity: 1;
    transform: translateX(0);
}

.slide-right-leave-from {
    opacity: 1;
    transform: translateX(0);
}

.slide-right-leave-to {
    opacity: 0;
    transform: translateX(20px);
}

/* 左侧动画 */
.slide-left-enter-active,
.slide-left-leave-active {
    transition: all 0.5s cubic-bezier(0.34, 1.56, 0.64, 1);
}

.slide-left-enter-from {
    opacity: 0;
    transform: translateX(-20px);
}

.slide-left-enter-to {
    opacity: 1;
    transform: translateX(0);
}

.slide-left-leave-from {
    opacity: 1;
    transform: translateX(0);
}

.slide-left-leave-to {
    opacity: 0;
    transform: translateX(-20px);
}

/* 按钮点击波纹效果 */
.btn-ripple {
    position: relative;
    overflow: hidden;
}

.btn-ripple:after {
    content: "";
    display: block;
    position: absolute;
    width: 100%;
    height: 100%;
    top: 0;
    left: 0;
    pointer-events: none;
    background-image: radial-gradient(circle, #fff 10%, transparent 10.01%);
    background-repeat: no-repeat;
    background-position: 50%;
    transform: scale(10, 10);
    opacity: 0;
    transition: transform 0.5s, opacity 1s;
}

.btn-ripple:active:after {
    transform: scale(0, 0);
    opacity: 0.3;
    transition: 0s;
}

/* 细滚动条样式优化 - 隐藏滚动条但保留滚动功能 */
.thin-scrollbar::-webkit-scrollbar {
    width: 0;
    /* Chrome, Safari, Edge */
    height: 0;
}

.thin-scrollbar::-webkit-scrollbar-track {
    background: #f5f5f5;
    border-radius: 2px;
}

.thin-scrollbar::-webkit-scrollbar-thumb {
    background: #d1d5db;
    border-radius: 2px;
}

.thin-scrollbar::-webkit-scrollbar-thumb:hover {
    background: #9ca3af;
}

/* 增加滚动平滑效果 */
.thin-scrollbar {
    scroll-behavior: smooth;
}
</style>