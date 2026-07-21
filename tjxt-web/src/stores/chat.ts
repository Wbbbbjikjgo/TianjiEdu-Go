import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Session } from '@/api/aigc'
import { getSessionList, deleteSession as deleteSessionApi } from '@/api/aigc'

// 消息类型
export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  timestamp: number
  loading?: boolean
}

export const useChatStore = defineStore('chat', () => {
  // 当前会话ID
  const currentConversationId = ref<string>('')
  // 消息列表
  const messages = ref<ChatMessage[]>([])
  // 会话列表
  const sessions = ref<Session[]>([])
  // 是否正在加载
  const isLoading = ref(false)
  // 流式控制器
  const abortController = ref<AbortController | null>(null)

  // 是否有对话
  const hasConversation = computed(() => messages.value.length > 0)

  // 添加用户消息
  function addUserMessage(content: string) {
    messages.value.push({
      id: Date.now().toString(),
      role: 'user',
      content,
      timestamp: Date.now(),
    })
  }

  // 添加AI消息（占位）
  function addAssistantPlaceholder(): string {
    const id = (Date.now() + 1).toString()
    messages.value.push({
      id,
      role: 'assistant',
      content: '',
      timestamp: Date.now(),
      loading: true,
    })
    return id
  }

  // 更新AI消息内容（流式追加）
  function appendAssistantContent(id: string, chunk: string) {
    const msg = messages.value.find(m => m.id === id)
    if (msg) {
      msg.content += chunk
      msg.loading = false
    }
  }

  // 完成AI消息
  function finishAssistantMessage(id: string) {
    const msg = messages.value.find(m => m.id === id)
    if (msg) {
      msg.loading = false
    }
    isLoading.value = false
  }

  // 新建对话
  function newConversation() {
    currentConversationId.value = ''
    messages.value = []
    isLoading.value = false
  }

  // 切换会话
  function switchConversation(conversationId: string) {
    currentConversationId.value = conversationId
    // 这里可以从后端加载历史消息
    messages.value = []
  }

  // 加载会话列表
  async function loadSessions() {
    try {
      const data = await getSessionList()
      sessions.value = data || []
    } catch {
      sessions.value = []
    }
  }

  // 删除会话
  async function removeSession(conversationId: string) {
    try {
      await deleteSessionApi(conversationId)
      sessions.value = sessions.value.filter(s => s.conversationId !== conversationId)
      if (currentConversationId.value === conversationId) {
        newConversation()
      }
    } catch {
      // ignore
    }
  }

  // 停止生成
  function stopGeneration() {
    if (abortController.value) {
      abortController.value.abort()
      abortController.value = null
    }
    isLoading.value = false
  }

  return {
    currentConversationId,
    messages,
    sessions,
    isLoading,
    abortController,
    hasConversation,
    addUserMessage,
    addAssistantPlaceholder,
    appendAssistantContent,
    finishAssistantMessage,
    newConversation,
    switchConversation,
    loadSessions,
    removeSession,
    stopGeneration,
  }
})
