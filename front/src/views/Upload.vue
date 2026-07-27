<template>
    <div class="w-full max-w-3xl">
        <!-- 1. 拖放上传区域 -->
        <div class="border-2 border-dashed border-gray-300 rounded-xl p-8 text-center transition-custom hover:border-primary/70 hover:bg-blue-50/50 cursor-pointer mb-8"
            :class="{ 'border-primary bg-blue-50': isDragging }" @dragenter.prevent="handleDragEnter"
            @dragover.prevent="handleDragOver" @dragleave.prevent="handleDragLeave" @drop.prevent="handleDrop">
            <div class="flex flex-col items-center">
                <i class="fa fa-cloud-upload text-3xl text-primary mb-4"></i>
                <!-- 2. 文件选择 -->
                <label for="file-input"
                    class="bg-primary text-white px-6 py-2 rounded-lg hover:bg-primary/90 transition-custom">
                    <i class="fa fa-folder-open mr-2"></i>选择文件
                </label>
                <input id="file-input" type="file" multiple class="hidden" @change="handleFileSelect" ref="fileInput" />
            </div>
        </div>

        <!-- 3. 上传队列 -->
        <div class="space-y-4 mb-8" v-if="filesToUpload.length > 0">
            <h3 class="text-lg font-medium text-gray-800">上传队列</h3>
            <div class="space-y-3">
                <div v-for="(file, index) in filesToUpload" :key="file.id"
                    class=" bg-white rounded-lg shadow-custom p-4 flex items-center justify-between transition-custom">
                    <div>
                        <h4 class="font-medium text-gray-800 truncate">{{ file.name }}</h4>
                        <p class="text-sm text-neutral">{{ formatFileSize(file.size) }}</p>
                    </div>
                    <div class="flex items-center">
                        <div class="w-32 h-2 bg-gray-200 rounded-full mr-3 overflow-hidden" v-if="file.uploading">
                            <div class="h-full bg-primary rounded-full transition-all duration-300"
                                :style="{ width: `${file.progress}%` }"></div>
                        </div>
                        <span class="text-sm text-neutral mr-3" v-if="file.uploading">{{ Math.round(file.progress)
                        }}%</span>
                        <button class=" hover:text-danger transition-custom" @click="removeFile(index)">
                            <FileX />
                        </button>
                    </div>
                </div>
            </div>
            <!-- 上传按钮 -->
            <div class="flex justify-center">
                <button class="bg-gray-800 hover:bg-gray-700 text-white px-6 py-2 rounded-lg transition-custom"
                    @click="startUpload" :disabled="isUploading">
                    <i class="fa fa-upload mr-2"></i>{{ isUploading ? '上传中...' : '开始上传' }}
                </button>
            </div>
        </div>

        <!-- 4. 已上传列表 -->
        <div v-if="uploadedFiles.length > 0" class="space-y-4">
            <h3 class="text-lg font-medium text-gray-800">已上传文件</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
                <div v-for="(file, index) in uploadedFiles" :key="file.id"
                    class="bg-white rounded-lg shadow-custom p-4 transition-custom hover:scale-105">
                    <h4 class="font-medium text-gray-800 truncate">{{ file.name }}</h4>
                    <p class="text-sm text-neutral mb-3">{{ formatFileSize(file.size) }}</p>
                    <div class="flex space-x-2">
                        <button
                            class="flex-1 bg-slate-100 hover:bg-gray-200 text-gray-700 px-3 py-1 rounded text-sm transition-custom"
                            @click="removeUploadedFile(index)">
                            <i class="fa fa-trash mr-1"></i>上传成功
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>
<script setup>
import { ref, defineEmits } from 'vue';
import { FileMinus, FileX } from 'lucide-vue-next';
import { uploadKnowledgeFile } from '@/api/knowledge';

// 核心状态
const isDragging = ref(false);
const filesToUpload = ref([]);
const uploadedFiles = ref([]);
const isUploading = ref(false);
const fileInput = ref(null);

// 1. 拖放事件
const handleDragEnter = () => isDragging.value = true;
const handleDragOver = () => isDragging.value = true;
const handleDragLeave = (e) => {
    const rect = e.currentTarget.getBoundingClientRect();
    if (e.clientY <= rect.top || e.clientY >= rect.bottom || e.clientX <= rect.left || e.clientX >= rect.right) {
        isDragging.value = false;
    }
};
const handleDrop = (e) => {
    isDragging.value = false;
    const files = e.dataTransfer.files;
    if (files.length) handleFiles(files);
};

// 2. 文件选择
const handleFileSelect = (e) => {
    const files = e.target.files;
    if (files.length) {
        handleFiles(files);
        e.target.value = '';
    }
};

// 处理文件（去重）
const handleFiles = (files) => {
    Array.from(files).forEach(file => {
        const isDuplicate = filesToUpload.value.some(f =>
            f.name === file.name && f.size === file.size && f.lastModified === file.lastModified
        );
        if (!isDuplicate) {
            filesToUpload.value.push({
                id: Date.now() + Math.floor(Math.random() * 1000),
                name: file.name,
                size: file.size,
                file: file,
                progress: 0,
                uploading: false
            });
        }
    });
};

// 3. 上传队列
const startUpload = async () => {
    if (filesToUpload.value.length === 0) return;
    isUploading.value = true;

    const filesCopy = [...filesToUpload.value];
    for (const file of filesCopy) {
        await uploadFile(file);
    }

    isUploading.value = false;
    // 添加：所有文件上传完成后通知父组件
    emit('upload-all-complete');
};
const uploadFile = async (file) => {
    return new Promise((resolve, reject) => {
        console.log('1111111111', file);
        const fileIndex = filesToUpload.value.findIndex(f => f.id === file.id);
        if (fileIndex === -1) {
            reject(new Error('文件不存在'));
            return;
        }

        filesToUpload.value[fileIndex].uploading = true;
        const formData = new FormData();
        formData.append('file', file.file);

        try {
            uploadKnowledgeFile(formData)
                .then(response => {
                    if (!response) {
                        throw new Error(response?.message || '上传失败');
                    }
                    const fileId = response.data;

                    // 模拟进度条
                    let progress = 0;
                    const interval = setInterval(() => {
                        progress += Math.random() * 20;
                        if (progress >= 100) {
                            progress = 100;
                            clearInterval(interval);
                            // 上传完成处理
                            setTimeout(() => {
                                const currentIndex = filesToUpload.value.findIndex(f => f.id === file.id);
                                if (currentIndex === -1) {
                                    reject(new Error('文件已被移除'));
                                    return;
                                }

                                const completedFile = filesToUpload.value.splice(currentIndex, 1)[0];
                                const fileData = {
                                    ...completedFile,
                                    fileId: fileId,
                                    file: null
                                };
                                uploadedFiles.value.push(fileData);
                                emit('upload-complete', [fileData]);
                                resolve();
                            }, 500);
                        }
                        const currentIndex = filesToUpload.value.findIndex(f => f.id === file.id);
                        if (currentIndex !== -1) {
                            filesToUpload.value[currentIndex].progress = progress;
                        }
                    }, 300);
                })
                .catch(error => {
                    console.error('上传失败:', error);
                    const currentIndex = filesToUpload.value.findIndex(f => f.id === file.id);
                    if (currentIndex !== -1) {
                        filesToUpload.value[currentIndex].uploading = false;
                    }
                    alert(`文件上传失败: ${error.message}`);
                    reject(error);
                });
        } catch (error) {
            console.error('上传失败:', error);
            filesToUpload.value[fileIndex].uploading = false;
            alert(`文件上传失败: ${error.message}`);
            reject(error);
        }
    });
};

// 移除文件
const removeFile = (index) => filesToUpload.value.splice(index, 1);
const removeUploadedFile = (index) => uploadedFiles.value.splice(index, 1);

// 辅助：格式化文件大小
const formatFileSize = (bytes) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

const emit = defineEmits(['upload-complete', 'upload-all-complete'])
</script>
<style scoped>
.transition-custom {
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.shadow-custom {
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}
</style>
