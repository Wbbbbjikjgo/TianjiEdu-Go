<template>
  <div class="chat-page">
    <!-- 左侧会话列表 -->
    <aside class="session-sidebar">
      <div class="sidebar-header">
        <el-button type="primary" class="new-chat-btn" @click="handleNewChat">
          <el-icon><Plus /></el-icon>
          新建对话
        </el-button>
      </div>
      <div class="session-list">
        <div
          v-for="s in chatStore.sessions"
          :key="s.conversationId"
          class="session-item"
          :class="{ active: s.conversationId === chatStore.currentConversationId }"
          @click="handleSwitchSession(s.conversationId)"
        >
          <el-icon class="session-icon"><ChatDotRound /></el-icon>
          <span class="session-title">{{ s.title }}</span>
          <el-icon class="session-delete" @click.stop="handleDeleteSession(s.conversationId)"><Delete /></el-icon>
        </div>
        <div v-if="chatStore.sessions.length === 0" class="empty-sessions">
          暂无历史对话
        </div>
      </div>
    </aside>

    <!-- 右侧聊天主区域 -->
    <main class="chat-main">
      <!-- 消息区域 -->
      <div class="chat-body" ref="messageAreaRef">
        <!-- 欢迎页 -->
        <div v-if="!chatStore.hasConversation" class="welcome">
          <div class="welcome-avatar">🤖</div>
          <h2>Hello，我是天机AI助理</h2>
          <p class="welcome-desc">我是由天机学堂倾力打造的智能助理，我不仅能推荐课程、答疑解惑，还能为您激发创意、畅聊心事。</p>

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
      <div class="chat-footer">
        <div class="input-wrapper">
          <el-input
            v-model="inputText"
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 4 }"
            placeholder="请将您的问题告诉我，Shift+Enter换行"
            class="chat-input"
            @keydown.enter.exact.prevent="handleSend"
          />
          <div class="input-bottom">
            <span class="input-hint">天机AI助理可能会犯错，请核对重要信息</span>
            <el-button
              type="primary"
              :disabled="!inputText.trim() || chatStore.isLoading"
              @click="handleSend"
              class="send-btn"
            >
              发送
            </el-button>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { Plus, Refresh, Delete, ChatDotRound } from '@element-plus/icons-vue'
import { useChatStore } from '@/stores/chat'
import { chatStream } from '@/utils/sse'
import { getHotQuestions, type HotQuestion } from '@/api/aigc'
import ChatMessageItem from '@/components/ChatMessage/index.vue'

const chatStore = useChatStore()

const inputText = ref('')
const messageAreaRef = ref<HTMLElement>()
const hotQuestions = ref<HotQuestion[]>([])
const questionOffset = ref(0)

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

  const controller = chatStream(
    question,
    chatStore.currentConversationId || undefined,
    {
      onSession: (conversationId) => {
        chatStore.currentConversationId = conversationId
      },
      onThinking: (step) => {
        chatStore.addThinkingStep(msgId, step)
      },
      onToolCall: (event) => {
        chatStore.addToolCall(msgId, event)
      },
      onToolResult: (event) => {
        chatStore.addToolResult(msgId, event)
      },
      onContent: (chunk) => {
        chatStore.appendAssistantContent(msgId, chunk)
      },
      onError: (message) => {
        chatStore.appendAssistantContent(msgId, '抱歉，出了点问题：' + message)
        chatStore.finishAssistantMessage(msgId)
      },
      onDone: () => {
        chatStore.finishAssistantMessage(msgId)
        chatStore.loadSessions()
      },
    }
  )
  chatStore.abortController = controller
}

function handleQuickQuestion(question: string) {
  inputText.value = question
  handleSend()
}

function handleNewChat() {
  chatStore.newConversation()
}

function handleSwitchSession(conversationId: string) {
  chatStore.switchConversation(conversationId)
}

function handleDeleteSession(conversationId: string) {
  chatStore.removeSession(conversationId)
}
</script>

<style scoped>
.chat-page {
  display: flex;
  height: calc(100vh - 64px);
  background: #f5f7fa;
}

/* ===== 左侧会话列表 ===== */
.session-sidebar {
  width: 260px;
  background: #fff;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.sidebar-header {
  padding: 16px;
  border-bottom: 1px solid #f0f2f5;
}

.new-chat-btn {
  width: 100%;
  border-radius: 10px;
}

.session-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.session-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
  margin-bottom: 4px;
}

.session-item:hover {
  background: #f0f2f5;
}

.session-item.active {
  background: #ecf5ff;
}

.session-icon {
  color: #409eff;
  flex-shrink: 0;
}

.session-title {
  flex: 1;
  font-size: 13px;
  color: #303133;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.session-delete {
  color: #c0c4cc;
  flex-shrink: 0;
  opacity: 0;
  transition: all 0.2s;
}

.session-item:hover .session-delete {
  opacity: 1;
}

.session-delete:hover {
  color: #f56c6c;
}

.empty-sessions {
  text-align: center;
  color: #c0c4cc;
  font-size: 13px;
  padding: 40px 0;
}

/* ===== 右侧聊天主区域 ===== */
.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.chat-body {
  flex: 1;
  overflow-y: auto;
  padding: 32px;
}

.chat-body > * {
  max-width: 860px;
  margin-left: auto;
  margin-right: auto;
}

/* 欢迎页 */
.welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 60px;
  text-align: center;
}

.welcome-avatar {
  font-size: 64px;
  margin-bottom: 16px;
}

.welcome h2 {
  font-size: 26px;
  color: #303133;
  margin-bottom: 10px;
}

.welcome-desc {
  font-size: 14px;
  color: #909399;
  line-height: 1.6;
  margin-bottom: 40px;
  max-width: 520px;
}

.hot-questions {
  width: 100%;
  max-width: 640px;
}

.hot-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
  font-size: 14px;
  color: #606266;
}

.refresh-btn {
  display: flex;
  align-items: center;
  gap: 3px;
  color: #409eff;
  cursor: pointer;
  font-size: 13px;
}

.refresh-btn:hover {
  opacity: 0.8;
}

.question-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.question-card {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  cursor: pointer;
  transition: all 0.2s;
  text-align: left;
  border: 1px solid #e4e7ed;
}

.question-card:hover {
  background: #ecf5ff;
  border-color: #d9ecff;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.1);
}

.question-tag {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 8px;
}

.tag-icon {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #409eff;
  color: #fff;
  font-size: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.tag-text {
  font-size: 12px;
  color: #409eff;
  font-weight: 500;
}

.question-text {
  font-size: 13px;
  color: #303133;
  line-height: 1.5;
  margin: 0;
}

/* 消息列表 */
.message-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* ===== 输入区域 ===== */
.chat-footer {
  padding: 16px 32px 24px;
  flex-shrink: 0;
}

.chat-footer .input-wrapper {
  max-width: 860px;
  margin: 0 auto;
}

.input-wrapper {
  background: #fff;
  border-radius: 14px;
  border: 1px solid #e4e7ed;
  transition: border-color 0.2s;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.input-wrapper:focus-within {
  border-color: #409eff;
}

.chat-input :deep(.el-textarea__inner) {
  background: transparent;
  border: none;
  box-shadow: none;
  padding: 14px 16px 6px;
  font-size: 14px;
  resize: none;
}

.input-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 10px 10px;
}

.input-hint {
  font-size: 12px;
  color: #c0c4cc;
}

.send-btn {
  border-radius: 16px;
  padding: 8px 28px;
  font-size: 14px;
}
</style>
