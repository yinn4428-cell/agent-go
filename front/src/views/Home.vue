<template>
    <!-- 根容器 动态绑定 -->
    <div :class="isMoon
        ? 'w-full flowing-gradient h-dvh bg-gradient-to-br from-indigo-50 to-blue-50 flex flex-col'
        : 'w-full h-dvh bg-gradient-to-br from-indigo-50 to-blue-50 flex flex-col'
        ">

        <div class="flex-1 flex overflow-hidden ">

            <!-- 左侧助手列表容器 动态绑定 -->
            <div :class="isMoon
                ? 'w-1/4 h-full rounded-tl-lg flex flex-col relative'
                : 'w-1/4 bg-indigo-300 h-full shadow-sm rounded-tl-lg flex flex-col border-indigo-100 relative'
                ">

                <transition name="assistant-fade" mode="out-in">
                    <div v-if="selectedAssistant" class=" flex flex-col h-[785px] w-full">
                        <!-- 返回按钮 -->
                        <button @click="deselectAssistant"
                            class="self-start m-4 text-sm text-indigo-600 hover:underline">
                            ← 返回列表
                        </button>
                        <!-- 选中的助手卡片 动态绑定 -->
                        <div v-if="selectedAssistant" class="relative" :class="isMoon
                            ? 'bg-indigo-400 bg-gradient-to-r from-indigo-400 to-purple-400 p-4 m-4 rounded-xl  shadow-xl'
                            : 'border border-indigo-200 p-4 m-4 rounded-xl bg-indigo-200 shadow-xl'
                            ">
                            <!-- 新增：右上角设置按钮 -->
                            <button @click="showVoiceSettingsDialog = true"
                                class="absolute top-3 right-4 p-2 rounded-full">
                                <Ellipsis class="h-4 w-4 text-indigo-800" />
                            </button>
                            <div class="flex flex-col w-2/3">
                                <p
                                    :class="isMoon ? 'truncate font-medium text-indigo-800' : 'truncate font-medium text-indigo-800'">
                                    名称：{{
                                        selectedAssistant.name }}
                                </p>
                                <p
                                    :class="isMoon ? 'truncate text-indigo-600 text-sm mt-1' : 'truncate text-indigo-600 text-sm mt-1'">
                                    人设：{{
                                        selectedAssistant.character }}</p>
                                <p
                                    :class="isMoon ? 'truncate text-indigo-500 text-sm mt-1' : 'truncate text-indigo-500 text-sm mt-1'">
                                    描述：{{
                                        selectedAssistant.description }}</p>
                                <p class="text-sm font-medium text-indigo-500 mt-1">
                                    语速：{{ selectedAssistant.rate }}
                                </p>
                                <p class="text-sm font-medium text-indigo-500 mt-1">
                                    音色：{{ voiceMap[selectedAssistant.voice] }}
                                </p>
                            </div>
                        </div>

                        <!-- 会话记录区域 -->
                        <h3 class="text-sm font-medium text-indigo-700 mb-3 ml-4">
                            历史会话:
                        </h3>
                        <div class="mt-2 flex-1 overflow-auto p-4 thin-scrollbar">
                            <div class="space-y-3 transition-all duration-300">
                                <div @click="showHistory(session.id)" v-for="(session) in selectedSessions"
                                    :key="session.id" :class="isMoon
                                        ? 'bg-indigo-400 bg-gradient-to-r from-indigo-400 to-purple-400 p-4 m-4 rounded-xl shadow-xl cursor-pointer flex justify-between items-center'
                                        : 'border border-indigo-200 p-4 m-4 rounded-xl bg-indigo-200 shadow-xl cursor-pointer flex justify-between items-center'
                                        " class="relative  hover:scale-105 transition-all duration-300">
                                    <div class="w-full">
                                        <p class="text-sm text-indigo-800 truncate w-3/4">{{ session.sessionTittle }}
                                        </p>
                                        <p class="text-xs text-indigo-500">{{ formatTime(session.end_time) }}</p>
                                    </div>
                                    <Trash2 @click.stop="openSessionDeleteDialog(session.id)"
                                        class=" h-5 w-5 text-rose-500 absolute right-4 top-6" />
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- 未选中状态下的助手列表 -->
                    <div v-else class="flex flex-col h-[785px] w-full">
                        <button @click="openAddAssDialog"
                            class="m-4 h-16 rounded-lg bg-gradient-to-r from-indigo-500 to-purple-500 hover:from-indigo-600 hover:to-purple-600 active:from-indigo-700 active:to-purple-700 text-white transition-all duration-300 flex items-center justify-center font-medium shadow-xl hover:shadow-lg transform hover:scale-105 active:scale-95">
                            <Plus class="mr-2 h-5 w-5" />
                            <p class="font-bold text-xl">新增助手</p>
                        </button>
                        <div ref="leftScrollContainer" class="h-[calc(100vh-13rem)] overflow-auto thin-scrollbar mt-4">
                            <!-- 未选中状态的助手项 动态绑定 -->
                            <div v-for="(assistant, index) in assistants" :key="assistant.id"
                                class="hover:scale-105 mt-2" :class="isMoon
                                    ? 'p-4 m-4 mt-0 rounded-xl cursor-pointer shadow-lg bg-indigo-400 bg-gradient-to-r from-indigo-400 to-purple-400 transition-all duration-300 relative group'
                                    : 'p-4 m-4 mt-0 rounded-xl bg-indigo-200 cursor-pointer shadow-sm hover:shadow-xl hover:border-indigo-300 transition-all duration-300 relative group'
                                    " @click="selectAssistant(assistant)">
                                <div class="flex flex-col w-2/3">
                                    <p class="truncate font-medium text-indigo-800">名称：{{ assistant.name }}</p>
                                    <p class="truncate text-indigo-600 text-sm mt-1">人设：{{ assistant.character }}</p>
                                    <p class="truncate text-indigo-500 text-sm mt-1">描述：{{ assistant.description }}</p>
                                </div>

                                <div
                                    class="flex justify-end pt-4 opacity-0 group-hover:opacity-100 transition-opacity duration-300">
                                    <button @click.stop="openEditAssDialog(assistant.id)"
                                        class="px-2 py-1 w-1/4 text-white bg-indigo-500 rounded hover:bg-indigo-600 transform transition-all duration-200 hover:scale-105 active:scale-95 text-sm">
                                        编辑
                                    </button>
                                    <button @click.stop="openDeleteDialog(assistant.id)"
                                        class="px-2 py-1 w-1/4 text-white mx-1 bg-rose-500 rounded hover:bg-rose-600 transform transition-all duration-200 hover:scale-105 active:scale-95 text-sm">
                                        删除
                                    </button>
                                    <button @click.stop="goToDetail(assistant.id)"
                                        class="px-2 py-1 w-1/4 text-white bg-purple-500 rounded hover:bg-purple-600 transform transition-all duration-200 hover:scale-105 active:scale-95 text-sm">
                                        详情
                                    </button>
                                </div>

                                <div
                                    class="absolute top-4 right-4 w-10 h-10 rounded-full  flex items-center justify-center">
                                    <component :is="avatarIcons[assistant.avatarIndex]"
                                        class="w-full h-3/4 text-indigo-700" />
                                </div>
                            </div>
                        </div>
                    </div>
                </transition>
            </div>

            <!-- 右侧对话区域容器 动态绑定 -->
            <div :class="isMoon
                ? 'w-4/5 flex flex-col'
                : 'w-4/5 flex flex-col border-indigo-100 bg-gradient-to-br from-indigo-50 to-blue-50'
                ">
                <!-- 右侧顶部栏 动态绑定 -->
                <div :class="isMoon
                    ? 'flex justify-between items-center p-4 shadow-2xl rounded-lg'
                    : 'flex justify-between items-center bg-indigo-200 p-4 shadow-sm'
                    " class=" h-20">
                    <p v-if="selectedAssistant" class="font-medium text-indigo-800 text-lg">
                    <p v-if="!ischatting && !isPhoneOn">
                        <img src="../images/select.png" class="w-12 inline-block rounded-lg"> :在下{{
                            selectedAssistant.name
                        }}来陪你
                    </p>
                    <p v-if="isPhoneOn && wantHangUp">
                        <img src="../images/sad.png" class="w-12 inline-block rounded-lg">:补药，补药挂断啊
                    </p>
                    <p v-if="isPhoneOn && !wantHangUp">
                        <img src="../images/chatting.png" class="w-12 inline-block rounded-lg"> :来愉快的聊天吧
                    </p>
                    </p>
                    <p v-else class="font-medium text-indigo-800 text-lg">
                        <img src="../images/hello.png" class="w-12 inline-block rounded">
                        :选择一个助手聊天吧
                    </p>
                    <!-- 通话时长显示 -->
                    <div v-if="isConnected && isPhoneOn" class="flex items-center justify-center">
                        <div class="flex justify-center items-center relative">
                            <div
                                :class="isMoon ? 'w-6 h-6 bg-indigo-700 rounded-full animate-ping-slow opacity-75' : 'w-6 h-6 bg-indigo-400 rounded-full animate-ping-slow opacity-75f'">
                            </div>
                            <div
                                :class="isMoon ? 'absolute w-6 h-6 bg-indigo-700 rounded-full' : 'absolute w-6 h-6 bg-indigo-400 rounded-full'">
                            </div>
                        </div>
                        <p class="font-medium text-indigo-800 text-lg ml-2">通话时长: {{ callDuration }}</p>
                    </div>
                    <!-- 正在接通中 -->
                    <div v-if="!isConnected && isPhoneOn" class="flex items-center justify-center">
                        <div class="flex justify-center items-center relative">
                            <div
                                :class="isMoon ? 'w-6 h-6 bg-indigo-700 rounded-full animate-ping-slow opacity-75' : 'w-6 h-6 bg-indigo-400 rounded-full animate-ping-slow opacity-75f'">
                            </div>
                            <div
                                :class="isMoon ? 'absolute w-6 h-6 bg-indigo-700 rounded-full' : 'absolute w-6 h-6 bg-indigo-400 rounded-full'">
                            </div>
                        </div>
                        <p class="font-medium text-indigo-800 text-lg ml-2">正在接通中</p>
                    </div>
                    <div class="flex items-center space-x-2">
                        <!-- 切换按钮 -->
                        <button @click="toggleStyle"
                            class="text-indigo-600 hover:text-indigo-800 p-2 rounded-full hover: transition-colors duration-200">
                            <MoonStar class="h-6 w-6" v-if="isMoon"></MoonStar>
                            <Sun class="h-6 w-6" v-if="!isMoon"></Sun>
                        </button>
                        <button
                            class="text-indigo-600 hover:text-indigo-800 p-2 rounded-full hover: transition-colors duration-200"
                            @click="resetConversation">
                            <RotateCcw class="h-6 w-6" />
                        </button>
                        <p @click="resetConversation" class="hover:cursor-pointer inline-block text-indigo-600">重置对话</p>
                    </div>
                </div>
                <!-- 对话消息区域 动态绑定 -->
                <div ref="chatContainer" :class="isMoon
                    ? 'thin-scrollbar flex-grow h-[calc(100vh-18rem)] p-6 bg-indigo-200 bg-gradient-to-r from-indigo-300 to-purple-300 rounded-lg overflow-auto'
                    : 'thin-scrollbar flex-grow h-[calc(100vh-18rem)] p-6 bg-gradient-to-br from-indigo-100 to-blue-100 overflow-auto'
                    ">
                    <div v-if="messages.length === 0" class="flex justify-center items-center h-full text-indigo-400">

                        <div class="text-center">
                            <MessageCircle class="h-12 w-12 mx-auto mb-2 opacity-30 text-indigo-500" />
                            <p v-if="!selectedAssistant">快选择一个助手聊天吧</p>
                        </div>
                    </div>

                    <div v-else class="space-y-6">
                        <div v-for="(messageGroup, index) in groupedMessages" :key="index" class="flex items-start">
                            <!-- AI消息 -->
                            <div v-if="messageGroup[0].isAI" class="flex items-start max-w-[80%]">
                                <div class="mr-3 mt-1">
                                    <div
                                        class="w-10 h-10 rounded-full flex items-center justify-center  text-indigo-600 ">
                                        <component :is="avatarIcons[selectedAssistant?.avatarIndex]"
                                            class="w-full h-2/3" />
                                    </div>
                                </div>
                                <div :class="isMoon ? 'rounded-2xl p-4 bg-gradient-to-r from-indigo-400 to-purple-400 shadow-xl text-indigo-800 leading-relaxed' :
                                    'rounded-2xl p-4 bg-indigo-100 shadow-lg text-indigo-600 leading-relaxed'"
                                    v-html="renderMarkdown(messageGroup.map(msg => msg.text).join(''))">
                                </div>
                            </div>

                            <!-- 用户消息 -->
                            <div v-else class=" flex items-start ml-auto max-w-[80%]">
                                <div :class="isMoon ? 'rounded-2xl p-4 bg-gradient-to-r from-indigo-400 to-purple-400 shadow-xl text-indigo-800 leading-relaxed' :
                                    'rounded-2xl p-4 bg-indigo-100 shadow-lg text-indigo-600 leading-relaxed'"
                                    v-html="renderMarkdown(messageGroup.map(msg => msg.text).join(''))">
                                </div>
                                <div class="ml-3 mt-1">
                                    <div
                                        class="w-10 h-10 rounded-full flex items-center justify-center  text-indigo-700">
                                        <User class="w-2/3 h-2/3" />
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                </div>
                <!-- 控制按钮区域 动态绑定 -->
                <div class="flex p-6"
                    :class="[!isKeyboardOn ? 'justify-start' : 'justify-center', !isMoon ? 'bg-indigo-200' : 'shadow-2xl rounded-lg']">
                    <button v-if="isKeyboardOn" @mouseover="openWantHangUp" @mouseleave="closeWantHangUp"
                        @click="phoneOnChange" id="phone"
                        class="duration-300 rounded-full p-5 mr-6 hover:scale-105 hover:-translate-y-1 active:scale-95 transform transition-all shadow-xl hover:shadow-lg"
                        :class="isPhoneOn ? 'bg-rose-500 hover:bg-rose-600 active:bg-rose-700' : 'bg-indigo-500 hover:bg-indigo-600 active:bg-indigo-700'">

                        <Phone v-if="!isPhoneOn" class="h-6 w-6 text-white" />
                        <PhoneOff v-if="isPhoneOn" class="h-6 w-6 text-white" />
                    </button>
                    <button v-if="isKeyboardOn" @click="micOnChange" id="mic"
                        class="mr-6 duration-300 rounded-full p-5 hover:scale-105 hover:-translate-y-1 active:scale-95 transform transition-all shadow-xl hover:shadow-lg"
                        :class="!isMicOn ? 'bg-rose-500 hover:bg-rose-600 active:bg-rose-700' : 'bg-indigo-500 hover:bg-indigo-600 active:bg-indigo-700'"
                        :disabled="!isPhoneOn">
                        <Mic v-if="isMicOn" class="h-6 w-6 text-white" />
                        <MicOff v-if="!isMicOn" class="h-6 w-6 text-white" />
                    </button>
                    <button @click="keyboardOnChange" id="keyboard"
                        class="duration-300 rounded-full p-5 hover:scale-105 hover:-translate-y-1 active:scale-95 transform transition-all shadow-xl hover:shadow-lg"
                        :class="!isKeyboardOn ? 'bg-rose-500 hover:bg-rose-600 active:bg-rose-700' : 'bg-indigo-500 hover:bg-indigo-600 active:bg-indigo-700'">
                        <Keyboard v-if="isKeyboardOn" class="h-6 w-6 text-white" />
                        <KeyboardOff v-if="!isKeyboardOn" class="h-6 w-6 text-white" />
                    </button>
                    <!-- 添加聊天输入框 -->
                    <div v-if="!isKeyboardOn" class="flex-1 flex items-center ml-2">
                        <input v-model="newMessage" @keyup.enter="sendMessage"
                            :class="isMoon ? 'bg-indigo-300' : 'bg-indigo-100'"
                            class="w-full rounded-lg p-2.5 text-sm focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500">
                    </div>
                </div>
            </div>
        </div>

        <!-- 语速和音色设置对话框 -->
        <transition name="scale">
            <div v-if="showVoiceSettingsDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-indigo-100">

                    <h2 class="text-xl font-bold mb-5 text-indigo-800 flex items-center">
                        <Settings class="mr-2 h-5 w-5 text-indigo-500" />
                        语音设置
                    </h2>

                    <div class="space-y-6">
                        <!-- 语速调节 -->
                        <div>
                            <div class="flex justify-between mb-2">
                                <label class="text-sm font-medium text-slate-700">语速</label>
                                <span class="text-sm text-indigo-600">{{ speechRate.toFixed(1) }}x</span>
                            </div>
                            <input type="range" v-model.number="speechRate" min="0.5" max="1.5" step="0.1"
                                class="w-full h-2 bg-indigo-200 rounded-lg appearance-none cursor-pointer accent-indigo-500">
                            <div class="relative text-xs text-slate-500 mt-1">
                                <span style="position: absolute; left: 0%">慢速</span>
                                <span style="position: absolute; left: 47%">正常</span>
                                <span style="position: absolute; right: 0%">快速</span>
                            </div>
                        </div>
                        <!-- 音色选择 -->
                        <div>
                            <label class="block mb-2 text-sm font-medium text-slate-700">音色选择</label>
                            <select v-model="selectedVoice"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500">
                                <option value="601003">孙姐姐(默认)</option>
                                <option value="601000">爱小溪(聊天女声)</option>
                                <option value="101040">智川(四川女声)</option>
                                <option value="101056">智林(东北男声)</option>
                            </select>
                        </div>
                    </div>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="showVoiceSettingsDialog = false"
                            class="bg-indigo-200 hover: active: text-indigo-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            取消
                        </button>
                        <button @click="saveVoiceSettings"
                            class="bg-gradient-to-r from-indigo-500 to-purple-500 hover:from-indigo-600 hover:to-purple-600 active:from-indigo-700 active:to-purple-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            保存设置
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <!-- 对话框背景遮罩 -->
        <transition name="fade">
            <div v-if="showAddAssDialog || showEditAssDialog || showDeleteDialog || showTrackEndDialog || noSelectError || showSessionDeleteDialog || showVoiceSettingsDialog"
                class="fixed inset-0 bg-indigo-900 bg-opacity-20 z-40 backdrop-blur-sm transition-opacity duration-300"
                @click="
                    showAddAssDialog && closeAddAssDialog();
                showEditAssDialog && closeEditAssDialog();
                showDeleteDialog && closeDeleteDialog();
                showTrackEndDialog && closeTrackEndDialog();
                showSessionDeleteDialog;
                ">
            </div>
        </transition>

        <!-- 新增助手对话框 -->
        <transition name="scale">
            <div v-if="showAddAssDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-indigo-100">

                    <h2 class="text-xl font-bold mb-5 text-indigo-800 flex items-center justify-between">
                        <div class="flex items-center">
                            <UserPlus class="mr-2 h-5 w-5 text-indigo-500" />
                            新增助手
                        </div>
                        <button @click="closeAddAssDialog"
                            class="text-slate-500 hover:text-slate-700 p-1 rounded-full hover:bg-slate-100 transition-colors">
                            <X />
                        </button>
                    </h2>

                    <div class="space-y-4">
                        <div>
                            <label for="AssName" class="block mb-2 text-sm font-medium text-slate-700">名称</label>
                            <input v-model="newAssName" type="text" id="AssName"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                                placeholder="请输入助手名称">
                        </div>

                        <div>
                            <label for="AssCha" class="block mb-2 text-sm font-medium text-slate-700">人设</label>
                            <textarea v-model="newAssCha" type="text" id="AssCha"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 "
                                rows="3" placeholder="请描述助手的人设特点"></textarea>
                        </div>

                        <div>
                            <label for="AssDes" class="block mb-2 text-sm font-medium text-slate-700">描述</label>
                            <input v-model="newAssDes" id="AssDes"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 "
                                placeholder="请输入助手描述信息">
                        </div>

                        <div>
                            <label class="block mb-2 text-sm font-medium text-slate-700">选择头像</label>
                            <div class="flex gap-3">
                                <div v-for="(icon, index) in avatarIcons" :key="index" @click="selectAvatar(index)"
                                    class="w-10 h-10 rounded-full cursor-pointer transition-all duration-200 hover:scale-110 flex items-center justify-center bg-slate-100"
                                    :class="selectedAvatarIndex === index ? 'ring-2 ring-indigo-500 ring-offset-2 bg-indigo-50' : ''">
                                    <component :is="icon" class="w-6 h-6 text-slate-700" />
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="closeAddAssDialog"
                            class="bg-indigo-200 hover: active: text-indigo-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">

                            取消
                        </button>
                        <button @click="addNewAssistant"
                            class="bg-gradient-to-r from-indigo-500 to-purple-500 hover:from-indigo-600 hover:to-purple-600 active:from-indigo-700 active:to-purple-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">

                            确定
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <!-- 编辑助手对话框 -->
        <transition name="scale">
            <div v-if="showEditAssDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-indigo-100">

                    <h2 class="text-xl font-bold mb-5 text-indigo-800 flex items-center justify-between">
                        <div class="flex items-center">
                            <Edit3 class="mr-2 h-5 w-5 text-indigo-500" />
                            编辑助手
                        </div>
                        <button @click="closeEditAssDialog"
                            class="text-slate-500 hover:text-slate-700 p-1 rounded-full hover:bg-slate-100 transition-colors">
                            <X />
                        </button>
                    </h2>

                    <div class="space-y-4">
                        <div>
                            <label for="editAssName" class="block mb-2 text-sm font-medium text-slate-700">名称</label>
                            <input v-model="editAssName" type="text" id="editAssName"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                                placeholder="请输入助手名称">
                        </div>

                        <div>
                            <label for="editAssCha" class="block mb-2 text-sm font-medium text-slate-700">人设</label>
                            <textarea v-model="editAssCha" type="text" id="editAssCha"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                                rows="3" placeholder="请描述助手的人设特点"></textarea>
                        </div>

                        <div>
                            <label for="editAssDes" class="block mb-2 text-sm font-medium text-slate-700">描述</label>
                            <input v-model="editAssDes" id="editAssDes"
                                class="w-full border border-slate-300 rounded-lg p-2.5 focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                                placeholder="请输入助手描述信息">
                        </div>

                        <div>
                            <label class="block mb-2 text-sm font-medium text-slate-700">选择头像</label>
                            <div class="flex gap-3">
                                <div v-for="(icon, index) in avatarIcons" :key="index" @click="selectAvatar(index)"
                                    class="w-10 h-10 rounded-full cursor-pointer transition-all duration-200 hover:scale-110 flex items-center justify-center bg-slate-100"
                                    :class="selectedAvatarIndex === index ? 'ring-2 ring-indigo-500 ring-offset-2 bg-indigo-50' : ''">
                                    <component :is="icon" class="w-6 h-6 text-slate-700" />
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="closeEditAssDialog"
                            class=" bg-indigo-200 hover: active: text-indigo-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">

                            取消
                        </button>
                        <button @click="updateAssistant"
                            class="bg-gradient-to-r from-indigo-500 to-purple-500 hover:from-indigo-600 hover:to-purple-600 active:from-indigo-700 active:to-purple-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">

                            确定
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <transition name="scale">
            <!-- 删除会话记录对话框 -->
            <div v-if="showSessionDeleteDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-rose-100">

                    <h2 class="text-xl font-bold mb-5 text-rose-700 flex items-center">
                        <Trash2 class="mr-2 h-5 w-5 text-rose-500" />
                        删除对话
                    </h2>

                    <p class="text-rose-600 mb-6">确定要删除此对话吗？此操作不可撤销。</p>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="showSessionDeleteDialog = false"
                            class="bg-rose-100 hover:bg-rose-200 active:bg-rose-300 text-rose-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            取消
                        </button>
                        <button @click="removeSession"
                            class="bg-rose-500 hover:bg-rose-600 active:bg-rose-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            确定删除
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <!-- 删除助手对话框 -->
        <transition name="scale">
            <div v-if="showDeleteDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-rose-100">

                    <h2 class="text-xl font-bold mb-5 text-rose-700 flex items-center">
                        <Trash2 class="mr-2 h-5 w-5 text-rose-500" />
                        删除助手
                    </h2>

                    <p class="text-rose-600 mb-6">确定要删除这个助手吗？此操作不可撤销。</p>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="closeDeleteDialog"
                            class="bg-rose-100 hover:bg-rose-200 active:bg-rose-300 text-rose-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">

                            取消
                        </button>
                        <button @click="deleteAssistant"
                            class="bg-rose-500 hover:bg-rose-600 active:bg-rose-700 text-white font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            确定删除
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <transition name="scale">
            <!-- 异常挂断对话框 -->
            <div v-if="showTrackEndDialog" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-rose-100">

                    <p class="text-rose-600 mb-6">{{ errorMessage }}</p>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="closeTrackEndDialog"
                            class="bg-rose-100 hover:bg-rose-200 active:bg-rose-300 text-rose-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            确定
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <transition name="scale">
            <!-- 未选择助手弹窗 -->
            <div v-if="noSelectError" class="fixed inset-0 flex items-center justify-center z-50 p-4">
                <div
                    class="bg-white p-6 rounded-xl shadow-xl w-full max-w-md transform transition-all duration-300 scale-100 opacity-100 border border-rose-100">

                    <div class="flex items-center justify-start">
                        <p class="text-rose-600 text-xl">您没有选择助手，请选择助手</p>
                    </div>

                    <div class="flex justify-end mt-6 space-x-3">
                        <button @click="closeNoSelectError"
                            class="bg-rose-100 hover:bg-rose-200 active:bg-rose-300 text-rose-700 font-medium py-2 px-5 rounded-lg transition-all duration-200 transform hover:scale-105 active:scale-95">
                            确定
                        </button>
                    </div>
                </div>
            </div>
        </transition>
    </div>
</template>

<script setup>
import { ref, onMounted, computed, watch, nextTick, onUnmounted } from 'vue';
import {
    MicOff, Mic, RotateCcw, Phone, PhoneOff, Bot, User, Smile,
    Star, Heart, Moon, Sun, Plus, MessageCircle, UserPlus, Edit3, Trash2, MoonStar, Cat, Dog, Fish, Squirrel, Rabbit, Panda, Settings, Ellipsis, X, Keyboard,
    KeyboardOff
} from 'lucide-vue-next';
import { getRobotAssList, addRobotAss, updateRobotAss, deleteRobotAss, getSessionList, getHistory, deleteSession, updateVoice } from '../api/assistantRobot';
import { useRouter } from 'vue-router';
import { useAssistantStore, useThemeStore } from '../store/assistantStore';
import { marked } from 'marked';


//支持markdown
const renderMarkdown = (text) => {
    return marked.parse(text)
}

const assistantStore = useAssistantStore();
const themeStore = useThemeStore();
const router = useRouter();

// 语音设置相关状态
const showVoiceSettingsDialog = ref(false);
const speechRate = ref(1.0);
const selectedVoice = ref('601003');

const voiceMap = (
    {
        '601003': "孙姐姐(默认)",
        '601000': "小溪(聊天女声)",
        '101040': "智川(四川女声)",
        '101056': "智林(东北男声)",
    }
)

// 保存语音设置
const saveVoiceSettings = async () => {
    const data = {
        rate: speechRate.value,
        voice: selectedVoice.value,
        assistantId: selectedAssistant.value?.id
    };
    // const response = await updateRobotAss(data);
    const response = await updateVoice(data)
    if (response) {
        const updatedAssistant = {
            ...assistantStore.getAssistantById(selectedAssistant.value.id),
            ...data
        };
        // 更新状态管理中的助手数据
        assistantStore.updateAssistant(updatedAssistant);
        // 更新本地选中的助手对象
        selectedAssistant.value = updatedAssistant;
        // 关闭设置对话框
        showVoiceSettingsDialog.value = false;
    }
};

// 状态管理
const assistants = computed(() => assistantStore.assistants);
const selectedAvatarIndex = ref(0);
const avatarIcons = [Smile, Bot, Cat, Dog, Fish, Squirrel, Rabbit, Panda];
const isMoon = computed(() => themeStore.theme);

//通话时间显示
const isConnected = ref(false)
// 对话框相关
const showAddAssDialog = ref(false);
const showEditAssDialog = ref(false);
const showDeleteDialog = ref(false);
const showTrackEndDialog = ref(false);
const showSessionDeleteDialog = ref(false);
const noSelectError = ref(false);
const ischatting = ref(false)
const wantHangUp = ref(false)

const newAssName = ref('');
const newAssDes = ref('');
const newAssCha = ref('');
const newAssAvaterIndex = ref(0);

const editAssId = ref(null);
const editAssName = ref('');
const editAssDes = ref('');
const editAssCha = ref('');
const editAssAvaterIndex = ref(0);

const deleteAssId = ref(null);
const deleteSessionId = ref(null);
const errorMessage = ref('')

// 助手选择与操作
const selectedAssistant = computed({
    get: () => assistantStore.selectedAssistant,
    set: (value) => assistantStore.setSelectedAssistant(value)
});

const selectAvatar = (index) => {
    selectedAvatarIndex.value = index;
    newAssAvaterIndex.value = index;
    editAssAvaterIndex.value = index;
};

const selectAssistant = (assistant) => {
    selectedAssistant.value = assistant;
    // 加载历史会话
    loadSessionHistory(assistant.id);
    resetConversation();
};

const deselectAssistant = () => {
    isKeyboardOn.value = true
    isMicOn.value = true
    selectedAssistant.value = null;
    nextTick(() => {
        if (leftScrollContainer.value) {
            // 强制添加隐藏类
            leftScrollContainer.value.classList.add('hide-scrollbar');
            // 清除可能残留的超时，避免冲突
            clearTimeout(leftScrollContainer.value.timeoutId);
        }
    });
};

// 助手增删改相关方法
const openAddAssDialog = () => {
    showAddAssDialog.value = true;
    selectedAvatarIndex.value = 0;
    newAssName.value = '';
    newAssDes.value = '';
    newAssCha.value = '';
};

const closeAddAssDialog = () => {
    showAddAssDialog.value = false;
};

const openDeleteDialog = (id) => {
    deleteAssId.value = id;
    showDeleteDialog.value = true;
};

const closeDeleteDialog = () => {
    showDeleteDialog.value = false;
};

const openEditAssDialog = (id) => {
    const assistant = assistantStore.getAssistantById(id);
    editAssId.value = id;
    editAssName.value = assistant.name;
    editAssDes.value = assistant.description;
    editAssCha.value = assistant.character;
    selectedAvatarIndex.value = assistantStore.getAvatarIndex(id) || 0;
    showEditAssDialog.value = true;
};

const closeEditAssDialog = () => {
    showEditAssDialog.value = false;
};

const addNewAssistant = async () => {
    if (!newAssName.value.trim()) {
        alert('请输入助手名称');
        return;
    }

    const data = {
        name: newAssName.value,
        description: newAssDes.value,
        character: newAssCha.value,
        avatarIndex: selectedAvatarIndex.value,
    };

    const response = await addRobotAss(data);
    if (response) {
        assistantStore.addAssistant({
            ...response.data,
            avatarIndex: selectedAvatarIndex.value
        });
        closeAddAssDialog();
    }
};

const updateAssistant = async () => {
    if (!editAssName.value.trim()) {
        alert('请输入助手名称');
        return;
    }

    const data = {
        id: editAssId.value,
        name: editAssName.value,
        description: editAssDes.value,
        character: editAssCha.value,
        avatarIndex: selectedAvatarIndex.value,
    };

    const response = await updateRobotAss(data);
    if (response) {
        const updatedAssistant = {
            ...assistantStore.getAssistantById(editAssId.value),
            ...data
        };
        assistantStore.updateAssistant(updatedAssistant);
        if (selectedAssistant.value && selectedAssistant.value.id === editAssId.value) {
            selectedAssistant.value = updatedAssistant;
        }
        closeEditAssDialog();
    }
};

const deleteAssistant = async () => {
    const response = await deleteRobotAss(deleteAssId.value);
    if (response) {
        assistantStore.deleteAssistant(deleteAssId.value);
        if (selectedAssistant.value && selectedAssistant.value.id === deleteAssId.value) {
            selectedAssistant.value = null;
            messages.value = [];
        }
    }
    closeDeleteDialog();
};

// 历史会话相关
const selectedSessions = computed(() => {
    if (selectedAssistant.value) {
        const result = assistantStore.getSessionsByAssistantId(selectedAssistant.value.id)
            .sort((a, b) => new Date(b.start_time) - new Date(a.start_time))
        return result.filter(item => item.isError === 0);
    }
    return [];
});

const loadSessionHistory = async (assistantId) => {
    const response = await getSessionList(assistantId);
    if (response) {
        assistantStore.initSessionHistory(assistantId, response.data);
        // 找到最新的会话（按开始时间排序）
        // const sessions = response.data;
        // if (sessions.length > 0) {
        //     const latestSession = sessions.reduce((latest, current) => {
        //         return new Date(current.start_time) > new Date(latest.start_time) ? current : latest;
        //     });

        // console.log(latestSession);

        // 如果最新会话的状态不是 "end"，则1秒后重新检查
        // if (latestSession.status !== 'end') {
        //     setTimeout(() => {
        //         loadSessionHistory(assistantId);
        //     }, 1000);
        // }
    }
}

const showHistory = async (sessionId) => {
    selectedSessionId.value = sessionId
    try {
        const response = await getHistory(sessionId);
        if (response && response.code === 200) {
            const messagesData = response.data.map(item => ({
                id: item.id,
                text: item.content,
                isAI: item.role === 'robotAssistant',
                messageId: item.messageId,
            }));
            messages.value = messagesData;
        }
    } catch (error) {
        console.error('获取会话消息失败:', error);
    }
}

const openSessionDeleteDialog = (sessionId) => {
    showSessionDeleteDialog.value = true
    deleteSessionId.value = sessionId
}

const removeSession = async () => {
    const response = await deleteSession(deleteSessionId.value)
    if (response) {
        loadSessionHistory(selectedAssistant.value.id)
        showSessionDeleteDialog.value = false
    }
}

// 消息处理相关

const groupedMessages = computed(() => {
    const groups = {};
    messages.value.forEach(message => {
        if (!groups[message.messageId]) {
            groups[message.messageId] = [];
        }
        groups[message.messageId].push(message);
    });
    return Object.values(groups);
});

const messages = computed({
    get: () => assistantStore.chatMessages[selectedAssistant.value?.id] || [],
    set: (value) => {
        if (selectedAssistant.value) {
            assistantStore.chatMessages[selectedAssistant.value.id] = value;
        }
    }
});

const generateMessageId = () => {
    return Date.now() + Math.floor(Math.random() * 1000);
};

const resetConversation = () => {
    messages.value = [];
};

watch(messages, async () => {
    await nextTick();
    if (chatContainer.value) {
        chatContainer.value.scrollTop = chatContainer.value.scrollHeight;
    }
}, { deep: true });

// 样式切换
const toggleStyle = () => {
    themeStore.toggleTheme();
};

// 时间格式化
const formatTime = (timestamp) => {
    return new Date(timestamp).toLocaleString();
};

// 滚动处理
const chatContainer = ref(null);
const leftScrollContainer = ref(null);

const handleScroll = (container) => {
    if (container.value) {
        // 显示滚动条
        container.value.classList.remove('hide-scrollbar');
        clearTimeout(container.value.timeoutId);
        container.value.timeoutId = setTimeout(() => {
            // 一段时间后隐藏滚动条
            container.value.classList.add('hide-scrollbar');
        }, 500);
    }
};

//打字通话聊天
const isKeyboardOn = ref(true);
const newMessage = ref('');
// 修改键盘切换方法
const keyboardOnChange = () => {
    if (!selectedAssistant.value) {
        noSelectError.value = true
    } else {
        isKeyboardOn.value = !isKeyboardOn.value;
        // 如果打开键盘，确保关闭麦克风
        if (isKeyboardOn && isMicOn) {
            micOnChange()
        }
    }
};

// 添加发送消息方法
const sendMessage = async () => {
    if (!newMessage.value.trim()) return

    const userText = {
        type: 'textCommunication',
        text: newMessage.value
    }
    ws.send(JSON.stringify(userText))

    // 添加用户消息
    messages.value.push({
        messageId: generateMessageId(),
        text: newMessage.value,
        isAI: false
    })

    // 清空输入框
    newMessage.value = ''
}

// 通话相关
const isPhoneOn = ref(false);
const isMicOn = ref(true);
const callStartTime = ref(null);
const callDuration = ref('00:00:00');
let callTimer = null;

const formatDuration = (diff) => {
    const hours = Math.floor(diff / (1000 * 60 * 60)).toString().padStart(2, '0');
    const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60)).toString().padStart(2, '0');
    const seconds = Math.floor((diff % (1000 * 60)) / 1000).toString().padStart(2, '0');
    return `${hours}:${minutes}:${seconds}`;
};

const delayShow = ref(0)
const openWantHangUp = () => {
    // console.log(delayShow.value);
    if (isPhoneOn && (delayShow.value === 0)) {
        setTimeout(() => {
            delayShow.value++
        }, 3000);
    } else {
        wantHangUp.value = true
    }
}

const closeWantHangUp = () => {
    wantHangUp.value = false
}

const phoneOnChange = async () => {
    if (!selectedAssistant.value) {
        noSelectError.value = true
    } else {
        isPhoneOn.value = !isPhoneOn.value;
        if (isPhoneOn.value) {
            callStartTime.value = new Date();
            callTimer = setInterval(() => {
                if (callStartTime.value) {
                    const now = new Date();
                    const diff = now - callStartTime.value;
                    callDuration.value = formatDuration(diff);
                }
            }, 1000);
            start();
        } else {
            if (ws) {
                ws.send(JSON.stringify({
                    type: 'hangup'
                }))
                setTimeout(async () => {
                    await loadSessionHistory(selectedAssistant.value.id);
                }, 1000);
                isMicOn.value = true
                ws.close();
                ws = null;
            }
            if (pc) {
                pc.close();
                pc = null;
            }
            if (stream) {
                stream.getTracks().forEach(track => track.stop());
                stream = null;
            }
            // 清除定时器
            clearInterval(callTimer);
            callStartTime.value = null;
            callDuration.value = '00:00:00';
        }
    }
};

const micOnChange = async () => {
    isMicOn.value = !isMicOn.value;

    if (isMicOn.value) {
        try {
            if (stream && stream.getAudioTracks().length > 0) {
                const audioTrack = stream.getAudioTracks()[0];
                audioTrack.enabled = true;
            } else {
                const newStream = await navigator.mediaDevices.getUserMedia({ audio: true });
                const newAudioTrack = newStream.getAudioTracks()[0];

                if (pc) {
                    stream = newStream;
                    pc.addTrack(newAudioTrack, stream);
                    await createAndSendOffer();
                    pc.onicecandidate = sendIceCandidate;
                }
            }
        } catch (err) {
            console.error("重新获取麦克风失败：", err);
            waitingForAnswer = false;
        }
    } else {
        if (stream) {
            stream.getAudioTracks().forEach(track => {
                track.enabled = false;
            });
        }
    };
}

// WebRTC 相关
let pc = null;
let ws = null;
let stream = null;
const count = ref(0);
let waitingForAnswer = false;

const sendIceCandidate = (event) => {
    if (event.candidate && ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({
            type: 'candidate',
            candidate: event.candidate
        }));
    }
};

const selectedSessionId = ref(0)

const createAndSendOffer = async () => {
    if (!pc) return;
    try {
        const offer = await pc.createOffer({
            offerToReceiveAudio: 1,
            offerToReceiveVideo: 0
        });
        await pc.setLocalDescription(offer);
        waitingForAnswer = true;
        if (ws && ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({
                type: offer.type,
                SDP: offer.sdp,
                robotAssistantId: selectedAssistant.value.id,
                sessionId: selectedSessionId.value
            }));
        }
    } catch (err) {
        console.error("创建并发送 offer 失败: ", err);
        waitingForAnswer = false;
    }
};

async function start() {
    count.value++
    ws = new WebSocket("ws://localhost:8080/ws");

    ws.onopen = async () => {
        console.log("WebSocket 连接已建立");

        pc = new RTCPeerConnection({
            iceServers: [{ urls: "stun:stun.l.google.com:19302" }]
        });

        pc.ontrack = (event) => {
            console.log("接收到远程音轨");
            const audio = document.createElement("audio");
            audio.srcObject = event.streams[0];
            audio.autoplay = true;
            document.body.appendChild(audio);
        };

        pc.onconnectionstatechange = () => {
            console.log(`PeerConnection 状态变化: ${pc.connectionState}`);
            if (pc.connectionState === "connected") {
                isConnected.value = true
            }
            if (pc.connectionState === 'failed') {
                console.log('连接失败，尝试重新连接...');
            }
        };

        try {
            stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            stream.getTracks().forEach(track => pc.addTrack(track, stream));
        } catch (err) {
            console.error("获取麦克风失败：", err);
            return;
        }

        await createAndSendOffer();
        pc.onicecandidate = sendIceCandidate;
    };

    ws.onmessage = async (msg) => {
        const data = JSON.parse(msg.data);
        console.log("收到消息:", data);
        if (data.type === "answer") {
            console.log("收到 answer");
            if (waitingForAnswer && pc) {
                try {
                    await pc.setRemoteDescription(new RTCSessionDescription({
                        type: "answer",
                        sdp: data.SDP
                    }));
                    waitingForAnswer = false;
                } catch (err) {
                    console.error("设置远程描述失败：", err);
                    waitingForAnswer = false;
                }
            }
        } else if (data.type === "candidate") {
            console.log("收到 remote candidate");
            if (pc) {
                try {
                    await pc.addIceCandidate(new RTCIceCandidate(data.candidate));
                } catch (err) {
                    console.error("添加 ICE 候选失败：", err);
                }
            }
        } else if (data.type === "userMessage") {
            if (data.text) {
                const newMessage = {
                    id: generateMessageId(),
                    text: data.text,
                    isAI: false,
                    messageId: data.messageId
                };
                messages.value.push(newMessage);
            }
        } else if (data.type === "LLMAnswer") {
            if (data.text) {
                const newMessage = {
                    id: generateMessageId(),
                    text: data.text,
                    isAI: true,
                    messageId: data.messageId
                };
                //流式输出
                const message = messages.value.find(msg => msg.messageId === data.messageId);
                if (message) {
                    message.text += data.text;
                } else {
                    messages.value.push(newMessage);
                }
            }
        } else if (data.type === "Error") {
            console.log("通话已经自动关闭");
            errorMessage.value = data.text
            openTrackEndDialog()
            phoneOnChange()
        } else if (data.type === "trackEnd") {
            console.log("通话已经自动关闭");
            phoneOnChange()
        }
    };

    ws.onerror = (error) => {
        console.error("WebSocket 发生错误: ", error);
    };

    ws.onclose = () => {
        isConnected.value = false
        console.log("WebSocket 连接已关闭");
    };
}

// 异常挂断相关
const openTrackEndDialog = () => {
    showTrackEndDialog.value = true;
};

const closeTrackEndDialog = () => {
    showTrackEndDialog.value = false;
};

const closeNoSelectError = () => {
    noSelectError.value = false
}

// 跳转详情页
const goToDetail = (assistantId) => {
    router.push(`/detail/${assistantId}`);
};

//修复一直调用接口的bug
const assistantListBug = ref(false)

const getAssistants = async () => {
    if (assistantListBug.value || assistantStore.assistants.length > 0) return
    const response = await getRobotAssList();
    if (response) {
        assistantStore.initAssistants(response.data);
        assistantListBug.value = true
    }
};
// 初始化与卸载
onMounted(() => {

    getAssistants();

    const animate = () => {
        const particles = ref([]);
        particles.value.forEach(p => {
            // 透明度变化
            p.opacity += (Math.random() * 0.1 - 0.05);
            if (p.opacity < 0.1) p.opacity = 0.1;
            if (p.opacity > 0.5) p.opacity = 0.5;
        });

    };

    animate();
});

onUnmounted(() => {
    // 组件卸载时清除定时器
    clearInterval(callTimer);
    if (chatContainer.value) {
        chatContainer.value.removeEventListener('scroll', () => handleScroll(chatContainer));
    }

    if (leftScrollContainer.value) {
        leftScrollContainer.value.removeEventListener('scroll', () => handleScroll(leftScrollContainer));
    }

    if (ws) {
        ws.close();
    }
    if (pc) {
        pc.close();
    }
    if (stream) {
        stream.getTracks().forEach(track => track.stop());
    }

    const animationFrame = ref(null);
    if (animationFrame.value) cancelAnimationFrame(animationFrame.value);
});
</script>

<style scoped>
::v-deep select option:hover {
    /* 修改hover状态背景色 */
    background-color: #ba2121 !important;
    /* 修改文字颜色 */
    color: white !important;
}

.thin-scrollbar::-webkit-scrollbar {
    width: 0px;
    height: 0px;
}

.thin-scrollbar::-webkit-scrollbar-track {
    background: transparent;
}

.thin-scrollbar::-webkit-scrollbar-thumb {
    background-color: rgba(129, 140, 248, 0.5);
    border-radius: 3px;
    transition: background-color 0.2s ease;
}

.thin-scrollbar::-webkit-scrollbar-thumb:hover {
    background-color: rgba(129, 140, 248, 0.8)
}

/* 初始隐藏滚动条 */
.thin-scrollbar.hide-scrollbar::-webkit-scrollbar {
    width: 0;
    height: 0;
}

.thin-scrollbar.hide-scrollbar::-webkit-scrollbar-thumb {
    background-color: transparent;
}


/* 流动渐变背景 */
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

/* 淡入淡出动画 */
.fade-enter-active,
.fade-leave-active {
    transition: opacity 0.3s ease-in-out;
}

.fade-enter-from,
.fade-leave-to {
    opacity: 0;
}

/* 缩放动画 */
.scale-enter-active,
.scale-leave-active {
    transition: all 0.3s ease-in-out;
}

.scale-enter-from,
.scale-leave-to {
    transform: scale(0.95);
    opacity: 0;
}

/* 助手切换过渡动画 */
.assistant-fade-enter-active,
.assistant-fade-leave-active {
    transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}

.assistant-fade-enter-from {
    opacity: 0;
    transform: translateX(-10px);
}

.assistant-fade-leave-to {
    opacity: 0;
    transform: translateX(10px);
}

.assistant-container {
    position: relative;
    height: 100%;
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
</style>