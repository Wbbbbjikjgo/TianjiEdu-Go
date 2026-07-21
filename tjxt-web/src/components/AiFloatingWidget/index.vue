<template>
  <div class="ai-widget">
    <!-- 小图标状态 -->
    <div
      v-if="widgetState === 'minimized'"
      class="widget-minimized"
      @click="expandToBig"
    >
      <span class="mini-icon">🤖</span>
    </div>

    <!-- 大图标 + 弹窗 -->
    <template v-else>
      <!-- 大图标 -->
      <div
        class="widget-big"
        @mouseenter="showHover = true"
        @mouseleave="showHover = false"
      >
        <div class="big-icon-content" @click="handleBigIconClick">
          <span class="big-icon">🤖</span>
          <span class="big-label">天机AI助理</span>
        </div>
        <!-- 关闭按钮 -->
        <div class="close-btn" @click="minimizeWidget">
          <el-icon :size="12"><Close /></el-icon>
        </div>

        <!-- Hover 提示 -->
        <transition name="fade">
          <div v-if="showHover && !chatOpen" class="hover-tooltip">
            <template v-if="isLoggedIn">
              <p>哈！天机不可泄露</p>
              <p>除非你来问我</p>
            </template>
            <template v-else>
              <p>哇！我是天机AI助理</p>
              <p>你没登录可不能和我聊哦～</p>
            </template>
          </div>
        </transition>
      </div>

      <!-- 聊天弹窗 -->
      <transition name="popup">
        <div v-if="chatOpen" class="chat-popup">
          <!-- 弹窗头部 -->
          <div class="popup-header">
            <span class="popup-title">天机AI助理</span>
            <div class="popup-actions">
              <div class="popup-action" title="创建会话" @click="handleNewChat">
                <el-icon :size="14"><Plus /></el-icon>
                <span>创建会话</span>
              </div>
              <el-dropdown trigger="click" @command="handleSwitchSession">
                <div class="popup-action" title="历史记录">
                  <el-icon :size="14"><Clock /></el-icon>
                  <span>历史记录</span>
                </div>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item
                      v-for="s in chatStore.sessions"
                      :key="s.conversationId"
                      :command="s.conversationId"
                    >
                      {{ s.title }}
                    </el-dropdown-item>
                    <el-dropdown-item v-if="chatStore.sessions.length === 0" disabled>
                      暂无历史对话
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <div class="popup-action" title="最小化" @click="closeChat">
                <el-icon :size="14"><Minus /></el-icon>
              </div>
            </div>
          </div>

          <!-- 消息区域 -->
          <div class="popup-body" ref="messageAreaRef">
            <!-- 欢迎页 -->
            <div v-if="!chatStore.hasConversation" class="welcome">
              <div class="welcome-avatar">🤖</div>
              <h2>Hello，我是天机AI助理</h2>
              <p class="welcome-desc">我是由天机学堂倾力打造的智能助理，我不仅能推荐课程、答疑解惑，还能为您激发创意、畅聊心事。</p>

              <!-- 热门问题 -->
              <div class="hot-questions">
                <div class="hot-header">
                  <span>试试这样问我：</span>
                  <span class="refresh-btn" @click="refreshQuestions">
                    换一换
                    <el-icon :size="12"><Refresh /></el-icon>
                  </span>
                </div>
                <div class="question-grid">
                  <div
                    v-for="q in displayQuestions"
                    :key="q.id"
                    class="question-card"
                    @click="handleQuickQuestion(q.question)"
                  >
                    <div class="question-tag">
                      <span class="tag-icon">?</span>
                      <span class="tag-text">{{ q.category }}</span>
                    </div>
                    <p class="question-text">{{ q.question }}</p>
                  </div>
                </div>
              </div>
            </div>

            <!-- 消息列表 -->
            <div v-else class="message-list">
              <ChatMessageItem
                v-for="msg in chatStore.messages"
                :key="msg.id"
                :message="msg"
              />
            </div>
          </div>

          <!-- 输入区域 -->
          <div class="popup-footer">
            <div class="input-wrapper">
              <el-input
                v-model="inputText"
                type="textarea"
                :autosize="{ minRows: 1, maxRows: 3 }"
                placeholder="请将您的问题告诉我，Shift+Enter换行"
                class="chat-input"
                @keydown.enter.exact.prevent="handleSend"
              />
              <div class="input-bottom">
                <div class="input-tools">
                  <el-icon :size="18" class="tool-icon"><PictureFilled /></el-icon>
                </div>
                <el-button
                  type="primary"
                  size="small"
                  :disabled="!inputText.trim() || chatStore.isLoading"
                  @click="handleSend"
                  class="send-btn"
                >
                  发送
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </transition>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Close, Plus, Clock, Minus, Refresh, PictureFilled } from '@element-plus/icons-vue'
import { useChatStore } from '@/stores/chat'
import { chatStream } from '@/utils/sse'
import { getHotQuestions, type HotQuestion } from '@/api/aigc'
import ChatMessageItem from '@/components/ChatMessage/index.vue'

const router = useRouter()
const chatStore = useChatStore()

const widgetState = ref<'minimized' | 'big'>('big')
const chatOpen = ref(false)
const showHover = ref(false)
const inputText = ref('')
const messageAreaRef = ref<HTMLElement>()
const hotQuestions = ref<HotQuestion[]>([])
const questionOffset = ref(0)

const isLoggedIn = computed(() => !!localStorage.getItem('token'))

const defaultQuestions: HotQuestion[] = [
  { id: 1, question: '能帮我推荐一个合适的课吗？', category: '课程推荐', sort: 1 },
  { id: 2, question: '最近有什么新课吗？', category: '课程推荐', sort: 2 },
  { id: 3, question: '根据我的学习时长、习惯、课程，帮我制定下一个阶段的学习计划。', category: '学习安排', sort: 3 },
  { id: 4, question: '天机AI助理能为我做什么？', category: '功能介绍', sort: 4 },
]

const displayQuestions = computed(() => {
  const qs = hotQuestions.value.length > 0 ? hotQuestions.value : defaultQuestions
  if (qs.length <= 4) return qs
  const start = questionOffset.value % qs.length
  const result = []
  for (let i = 0; i < 4; i++) {
    result.push(qs[(start + i) % qs.length])
  }
  return result
})

onMounted(async () => {
  try {
    const questions = await getHotQuestions()
    hotQuestions.value = questions
  } catch {
    hotQuestions.value = defaultQuestions
  }
  chatStore.loadSessions()
})

watch(() => chatStore.messages.length, () => {
  nextTick(() => scrollToBottom())
})

watch(
  () => chatStore.messages.map(m => m.content).join(''),
  () => nextTick(() => scrollToBottom())
)

function scrollToBottom() {
  if (messageAreaRef.value) {
    messageAreaRef.value.scrollTop = messageAreaRef.value.scrollHeight
  }
}

function expandToBig() {
  widgetState.value = 'big'
}

function minimizeWidget() {
  widgetState.value = 'minimized'
  chatOpen.value = false
  showHover.value = false
}

function handleBigIconClick() {
  if (!isLoggedIn.value) {
    router.push('/login')
    return
  }
  chatOpen.value = !chatOpen.value
  showHover.value = false
  if (chatOpen.value) {
    chatStore.loadSessions()
  }
}

function closeChat() {
  chatOpen.value = false
}

function refreshQuestions() {
  questionOffset.value += 4
}

async function handleSend() {
  const question = inputText.value.trim()
  if (!question || chatStore.isLoading) return

  inputText.value = ''
  chatStore.addUserMessage(question)
  chatStore.isLoading = true

  const msgId = chatStore.addAssistantPlaceholder()

  chatStream(
    question,
    chatStore.currentConversationId || undefined,
    (chunk) => {
      chatStore.appendAssistantContent(msgId, chunk)
    },
    () => {
      chatStore.finishAssistantMessage(msgId)
      chatStore.loadSessions()
    },
    (_error) => {
      chatStore.appendAssistantContent(msgId, '抱歉，出了点问题，请稍后重试。')
      chatStore.finishAssistantMessage(msgId)
    }
  )
}

function handleQuickQuestion(question: string) {
  if (!isLoggedIn.value) {
    router.push('/login')
    return
  }
  if (!chatOpen.value) {
    chatOpen.value = true
  }
  inputText.value = question
  handleSend()
}

function handleNewChat() {
  chatStore.newConversation()
}

function handleSwitchSession(conversationId: string) {
  chatStore.switchConversation(conversationId)
}
</script>

<style scoped>
.ai-widget {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 1000;
}

/* 小图标 */
.widget-minimized {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: linear-gradient(135deg, #409eff, #67c23a);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 4px 16px rgba(64, 158, 255, 0.4);
  transition: transform 0.2s;
}

.widget-minimized:hover {
  transform: scale(1.1);
}

.mini-icon {
  font-size: 24px;
}

/* 大图标 */
.widget-big {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.big-icon-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  cursor: pointer;
}

.big-icon {
  font-size: 48px;
  filter: drop-shadow(0 4px 12px rgba(0, 0, 0, 0.15));
}

.big-label {
  font-size: 12px;
  color: #409eff;
  font-weight: 600;
  margin-top: 4px;
  background: #ecf5ff;
  padding: 2px 8px;
  border-radius: 10px;
}

.close-btn {
  position: absolute;
  top: -4px;
  right: -12px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #f56c6c;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  opacity: 0;
  transition: opacity 0.2s;
}

.widget-big:hover .close-btn {
  opacity: 1;
}

/* Hover tooltip */
.hover-tooltip {
  position: absolute;
  bottom: calc(100% + 8px);
  right: 0;
  background: #fff;
  border-radius: 12px;
  padding: 12px 16px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.12);
  white-space: nowrap;
  font-size: 13px;
  color: #303133;
  line-height: 1.6;
}

.hover-tooltip::after {
  content: '';
  position: absolute;
  bottom: -6px;
  right: 24px;
  width: 12px;
  height: 12px;
  background: #fff;
  transform: rotate(45deg);
  box-shadow: 2px 2px 4px rgba(0, 0, 0, 0.06);
}

/* 聊天弹窗 */
.chat-popup {
  position: fixed;
  bottom: 100px;
  right: 24px;
  width: 420px;
  height: 600px;
  background: #fff;
  border-radius: 16px;
  box-shadow: 0 8px 40px rgba(0, 0, 0, 0.15);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 弹窗头部 */
.popup-header {
  height: 48px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #f0f2f5;
  flex-shrink: 0;
}

.popup-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}

.popup-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.popup-action {
  display: flex;
  align-items: center;
  gap: 3px;
  padding: 4px 8px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  transition: all 0.2s;
}

.popup-action:hover {
  background: #f0f2f5;
  color: #409eff;
}

/* 消息区域 */
.popup-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

/* 欢迎页 */
.welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 20px;
  text-align: center;
}

.welcome-avatar {
  font-size: 48px;
  margin-bottom: 12px;
}

.welcome h2 {
  font-size: 20px;
  color: #303133;
  margin-bottom: 8px;
}

.welcome-desc {
  font-size: 13px;
  color: #909399;
  line-height: 1.6;
  margin-bottom: 24px;
  padding: 0 12px;
}

.hot-questions {
  width: 100%;
}

.hot-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  font-size: 13px;
  color: #606266;
}

.refresh-btn {
  display: flex;
  align-items: center;
  gap: 2px;
  color: #409eff;
  cursor: pointer;
  font-size: 12px;
}

.refresh-btn:hover {
  opacity: 0.8;
}

.question-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.question-card {
  background: #f8f9fb;
  border-radius: 10px;
  padding: 12px;
  cursor: pointer;
  transition: all 0.2s;
  text-align: left;
  border: 1px solid transparent;
}

.question-card:hover {
  background: #ecf5ff;
  border-color: #d9ecff;
  transform: translateY(-1px);
}

.question-tag {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 6px;
}

.tag-icon {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #409eff;
  color: #fff;
  font-size: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.tag-text {
  font-size: 11px;
  color: #409eff;
  font-weight: 500;
}

.question-text {
  font-size: 12px;
  color: #303133;
  line-height: 1.5;
  margin: 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* 消息列表 */
.message-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 输入区域 */
.popup-footer {
  border-top: 1px solid #f0f2f5;
  padding: 12px 16px;
  flex-shrink: 0;
}

.input-wrapper {
  background: #f8f9fb;
  border-radius: 10px;
  border: 1px solid #e4e7ed;
  transition: border-color 0.2s;
}

.input-wrapper:focus-within {
  border-color: #409eff;
}

.chat-input :deep(.el-textarea__inner) {
  background: transparent;
  border: none;
  box-shadow: none;
  padding: 10px 12px 4px;
  font-size: 13px;
  resize: none;
}

.input-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 8px 8px;
}

.input-tools {
  display: flex;
  gap: 8px;
}

.tool-icon {
  color: #909399;
  cursor: pointer;
  transition: color 0.2s;
}

.tool-icon:hover {
  color: #409eff;
}

.send-btn {
  border-radius: 14px;
  padding: 6px 20px;
  font-size: 13px;
}

/* 动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.popup-enter-active {
  transition: all 0.3s ease-out;
}

.popup-leave-active {
  transition: all 0.2s ease-in;
}

.popup-enter-from {
  opacity: 0;
  transform: translateY(20px) scale(0.95);
}

.popup-leave-to {
  opacity: 0;
  transform: translateY(10px) scale(0.98);
}
</style>
