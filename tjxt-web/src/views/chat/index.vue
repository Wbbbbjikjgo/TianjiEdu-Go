<template>
  <div class="chat-page">
    <!-- 左侧会话列表 -->
    <aside class="chat-sidebar">
      <div class="sidebar-header">
        <el-button type="primary" class="new-chat-btn" @click="handleNewChat">
          <el-icon><Plus /></el-icon>
          新建对话
        </el-button>
      </div>
      <div class="session-list">
        <div
          v-for="session in chatStore.sessions"
          :key="session.conversationId"
          class="session-item"
          :class="{ active: session.conversationId === chatStore.currentConversationId }"
          @click="handleSwitchSession(session.conversationId)"
        >
          <el-icon class="session-icon"><ChatDotRound /></el-icon>
          <span class="session-title">{{ session.title }}</span>
          <el-icon class="session-delete" @click.stop="handleDeleteSession(session.conversationId)">
            <Delete />
          </el-icon>
        </div>
        <div v-if="chatStore.sessions.length === 0" class="empty-tip">
          暂无对话记录
        </div>
      </div>
    </aside>

    <!-- 右侧对话区 -->
    <div class="chat-main">
      <!-- 消息区域 -->
      <div class="message-area" ref="messageAreaRef">
        <!-- 欢迎页 -->
        <div v-if="!chatStore.hasConversation" class="welcome">
          <div class="welcome-icon">🤖</div>
          <h2>你好，我是小天</h2>
          <p class="welcome-desc">天机学堂AI助手，可以帮你解答课程问题、推荐课程、提供学习建议</p>
          
          <!-- 热门问题 -->
          <div class="hot-questions">
            <h3>💡 试试这些问题</h3>
            <div class="question-grid">
              <div
                v-for="q in hotQuestions"
                :key="q.id"
                class="question-card"
                @click="handleQuickQuestion(q.question)"
              >
                <span class="question-category">{{ q.category }}</span>
                <span class="question-text">{{ q.question }}</span>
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
      <div class="input-area">
        <div class="input-wrapper">
          <el-input
            v-model="inputText"
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 4 }"
            placeholder="输入你的问题..."
            class="chat-input"
            @keydown.enter.exact.prevent="handleSend"
          />
          <div class="input-actions">
            <el-button
              v-if="chatStore.isLoading"
              type="danger"
              circle
              @click="handleStop"
            >
              <el-icon><VideoPause /></el-icon>
            </el-button>
            <el-button
              v-else
              type="primary"
              circle
              :disabled="!inputText.trim()"
              @click="handleSend"
            >
              <el-icon><Promotion /></el-icon>
            </el-button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, watch } from 'vue'
import { Plus, ChatDotRound, Delete, VideoPause, Promotion } from '@element-plus/icons-vue'
import { useChatStore } from '@/stores/chat'
import { chatStream } from '@/utils/sse'
import { getHotQuestions, type HotQuestion } from '@/api/aigc'
import ChatMessageItem from '@/components/ChatMessage/index.vue'

const chatStore = useChatStore()
const inputText = ref('')
const messageAreaRef = ref<HTMLElement>()
const hotQuestions = ref<HotQuestion[]>([])

// 默认热门问题
const defaultQuestions: HotQuestion[] = [
  { id: 1, question: '有什么适合初学者的课程推荐吗？', category: '推荐', sort: 1 },
  { id: 2, question: '最新的Java课程有哪些？', category: '课程', sort: 2 },
  { id: 3, question: '如何学习Go语言？', category: '学习', sort: 3 },
  { id: 4, question: '有没有免费课程？', category: '免费', sort: 4 },
]

// 加载热门问题和会话列表
onMounted(async () => {
  try {
    const questions = await getHotQuestions()
    hotQuestions.value = questions
  } catch {
    hotQuestions.value = defaultQuestions
  }
  chatStore.loadSessions()
})

// 监听消息变化，自动滚动到底部
watch(() => chatStore.messages.length, () => {
  nextTick(() => scrollToBottom())
})

// 监听消息内容变化（流式更新时滚动）
watch(
  () => chatStore.messages.map(m => m.content).join(''),
  () => nextTick(() => scrollToBottom())
)

function scrollToBottom() {
  if (messageAreaRef.value) {
    messageAreaRef.value.scrollTop = messageAreaRef.value.scrollHeight
  }
}

// 发送消息
async function handleSend() {
  const question = inputText.value.trim()
  if (!question || chatStore.isLoading) return

  inputText.value = ''
  chatStore.addUserMessage(question)
  chatStore.isLoading = true

  const msgId = chatStore.addAssistantPlaceholder()

  // 发起流式请求
  const controller = chatStream(
    question,
    chatStore.currentConversationId || undefined,
    (chunk) => {
      chatStore.appendAssistantContent(msgId, chunk)
    },
    () => {
      chatStore.finishAssistantMessage(msgId)
      // 更新会话列表
      chatStore.loadSessions()
    },
    (_error) => {
      chatStore.appendAssistantContent(msgId, '抱歉，出了点问题，请稍后重试。')
      chatStore.finishAssistantMessage(msgId)
    }
  )

  chatStore.abortController = controller
}

// 快速提问
function handleQuickQuestion(question: string) {
  inputText.value = question
  handleSend()
}

// 新建对话
function handleNewChat() {
  chatStore.newConversation()
}

// 切换会话
function handleSwitchSession(conversationId: string) {
  chatStore.switchConversation(conversationId)
}

// 删除会话
function handleDeleteSession(conversationId: string) {
  chatStore.removeSession(conversationId)
}

// 停止生成
function handleStop() {
  chatStore.stopGeneration()
}
</script>

<style scoped>
.chat-page {
  display: flex;
  height: calc(100vh - 60px);
  background: #fff;
}

/* 左侧会话列表 */
.chat-sidebar {
  width: 260px;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  background: #fafafa;
}

.sidebar-header {
  padding: 16px;
  border-bottom: 1px solid #e4e7ed;
}

.new-chat-btn {
  width: 100%;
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
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  margin-bottom: 4px;
}

.session-item:hover {
  background: #e8e8e8;
}

.session-item.active {
  background: #ecf5ff;
  color: #409eff;
}

.session-icon {
  flex-shrink: 0;
}

.session-title {
  flex: 1;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.session-delete {
  flex-shrink: 0;
  opacity: 0;
  transition: opacity 0.2s;
  cursor: pointer;
}

.session-item:hover .session-delete {
  opacity: 1;
}

.empty-tip {
  text-align: center;
  color: #909399;
  font-size: 13px;
  padding: 24px 0;
}

/* 右侧对话区 */
.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.message-area {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}

/* 欢迎页 */
.welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  text-align: center;
}

.welcome-icon {
  font-size: 64px;
  margin-bottom: 16px;
}

.welcome h2 {
  font-size: 24px;
  color: #303133;
  margin-bottom: 8px;
}

.welcome-desc {
  color: #909399;
  font-size: 14px;
  margin-bottom: 32px;
}

.hot-questions {
  width: 100%;
  max-width: 600px;
}

.hot-questions h3 {
  font-size: 14px;
  color: #606266;
  margin-bottom: 12px;
  text-align: left;
}

.question-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.question-card {
  padding: 12px 16px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
  text-align: left;
}

.question-card:hover {
  border-color: #409eff;
  background: #ecf5ff;
  transform: translateY(-2px);
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.15);
}

.question-category {
  display: inline-block;
  font-size: 11px;
  color: #409eff;
  background: #ecf5ff;
  padding: 2px 6px;
  border-radius: 4px;
  margin-bottom: 4px;
}

.question-text {
  display: block;
  font-size: 13px;
  color: #303133;
}

/* 消息列表 */
.message-list {
  max-width: 800px;
  margin: 0 auto;
}

/* 输入区域 */
.input-area {
  border-top: 1px solid #e4e7ed;
  padding: 16px 24px;
  background: #fff;
}

.input-wrapper {
  max-width: 800px;
  margin: 0 auto;
  display: flex;
  align-items: flex-end;
  gap: 12px;
}

.chat-input {
  flex: 1;
}

.chat-input :deep(.el-textarea__inner) {
  border-radius: 12px;
  padding: 12px 16px;
  font-size: 14px;
  resize: none;
}

.input-actions {
  flex-shrink: 0;
}
</style>
