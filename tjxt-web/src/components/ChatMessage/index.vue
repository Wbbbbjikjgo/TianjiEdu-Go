<template>
  <div class="chat-message" :class="[message.role]">
    <!-- 头像 -->
    <div class="avatar">
      <div v-if="message.role === 'user'" class="avatar-user">
        <el-icon :size="20"><User /></el-icon>
      </div>
      <div v-else class="avatar-ai">🤖</div>
    </div>

    <!-- 消息内容 -->
    <div class="message-content">
      <div class="message-role">
        {{ message.role === 'user' ? '我' : '小天' }}
      </div>

      <!-- 思考过程 -->
      <ThinkingSteps
        v-if="message.role === 'assistant' && message.thinkingSteps && message.thinkingSteps.length > 0"
        :steps="message.thinkingSteps"
        :is-loading="message.loading && !message.content"
      />

      <!-- 工具调用 + 结果展示 -->
      <ToolCallDisplay
        v-if="message.role === 'assistant' && ((message.toolCalls && message.toolCalls.length > 0) || (message.toolResults && message.toolResults.length > 0))"
        :tool-calls="message.toolCalls || []"
        :tool-results="message.toolResults || []"
      />

      <div class="message-body">
        <!-- 加载中 -->
        <div v-if="message.loading && !message.content" class="loading-dots">
          <span></span><span></span><span></span>
        </div>
        <!-- 消息文本 -->
        <div v-else class="message-text" v-html="renderContent(message.content)"></div>
      </div>

      <!-- 操作栏 -->
      <div v-if="message.role === 'assistant' && message.content && !message.loading" class="message-actions">
        <el-button text size="small" @click="handleCopy">
          <el-icon><DocumentCopy /></el-icon>
          复制
        </el-button>
        <el-button text size="small" @click="handleLike">
          <el-icon><Star /></el-icon>
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { User, DocumentCopy, Star } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { ChatMessage } from '@/stores/chat'
import ThinkingSteps from '@/components/ThinkingSteps/index.vue'
import ToolCallDisplay from '@/components/ToolCallDisplay/index.vue'

const props = defineProps<{
  message: ChatMessage
}>()

// 简单的Markdown渲染（支持基本格式）
function renderContent(content: string): string {
  if (!content) return ''
  
  let html = content
    // 代码块
    .replace(/```(\w*)\n([\s\S]*?)```/g, '<pre class="code-block"><code>$2</code></pre>')
    // 行内代码
    .replace(/`([^`]+)`/g, '<code class="inline-code">$1</code>')
    // 粗体
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
    // 斜体
    .replace(/\*(.*?)\*/g, '<em>$1</em>')
    // 换行
    .replace(/\n/g, '<br>')
  
  return html
}

// 复制内容
function handleCopy() {
  navigator.clipboard.writeText(props.message.content).then(() => {
    ElMessage.success('已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

// 点赞
function handleLike() {
  ElMessage.success('感谢反馈！')
}
</script>

<style scoped>
.chat-message {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

.chat-message.user {
  flex-direction: row-reverse;
}

.chat-message.user .message-content {
  align-items: flex-end;
}

.chat-message.user .message-body {
  background: #409eff;
  color: #fff;
  border-radius: 16px 4px 16px 16px;
}

.chat-message.assistant .message-body {
  background: #f4f4f5;
  color: #303133;
  border-radius: 4px 16px 16px 16px;
}

/* 头像 */
.avatar {
  flex-shrink: 0;
}

.avatar-user {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #409eff;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.avatar-ai {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #f0f9ff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
}

/* 消息内容 */
.message-content {
  display: flex;
  flex-direction: column;
  max-width: 70%;
}

.message-role {
  font-size: 12px;
  color: #909399;
  margin-bottom: 4px;
}

.message-body {
  padding: 12px 16px;
  font-size: 14px;
  line-height: 1.6;
  word-break: break-word;
}

.message-text :deep(.code-block) {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 12px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 8px 0;
  font-family: 'Consolas', monospace;
  font-size: 13px;
}

.message-text :deep(.inline-code) {
  background: rgba(0, 0, 0, 0.06);
  padding: 2px 6px;
  border-radius: 4px;
  font-family: 'Consolas', monospace;
  font-size: 13px;
}

/* 加载动画 */
.loading-dots {
  display: flex;
  gap: 4px;
  padding: 4px 0;
}

.loading-dots span {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #909399;
  animation: bounce 1.4s infinite ease-in-out;
}

.loading-dots span:nth-child(1) { animation-delay: -0.32s; }
.loading-dots span:nth-child(2) { animation-delay: -0.16s; }

@keyframes bounce {
  0%, 80%, 100% { transform: scale(0); }
  40% { transform: scale(1); }
}

/* 操作栏 */
.message-actions {
  display: flex;
  gap: 4px;
  margin-top: 4px;
}

.message-actions .el-button {
  color: #909399;
  font-size: 12px;
}
</style>
