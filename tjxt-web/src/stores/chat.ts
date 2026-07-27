import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Session, ChatHistoryMsg } from '@/api/aigc'
import { getSessionList, deleteSession as deleteSessionApi, getChatHistory } from '@/api/aigc'
import type { ThinkingStep, ToolCallEvent, ToolResultEvent } from '@/utils/sse'

// 消息类型
export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  timestamp: number
  loading?: boolean
  thinkingSteps?: ThinkingStep[]   // 思考过程
  toolCalls?: ToolCallEvent[]      // 工具调用记录
  toolResults?: ToolResultEvent[]  // 工具返回结果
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
      thinkingSteps: [],
      toolCalls: [],
      toolResults: [],
    })
    return id
  }

  // 添加思考步骤
  function addThinkingStep(id: string, step: ThinkingStep) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.thinkingSteps) {
      msg.thinkingSteps.push(step)
    }
  }

  // 添加工具调用事件
  function addToolCall(id: string, event: ToolCallEvent) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.toolCalls) {
      msg.toolCalls.push(event)
    }
  }

  // 添加工具结果事件
  function addToolResult(id: string, event: ToolResultEvent) {
    const msg = messages.value.find(m => m.id === id)
    if (msg && msg.toolResults) {
      msg.toolResults.push(event)
    }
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

  // 切换会话（加载历史消息）
  async function switchConversation(conversationId: string) {
    currentConversationId.value = conversationId
    messages.value = []
    isLoading.value = true

    try {
      const history: ChatHistoryMsg[] = await getChatHistory(conversationId)
      messages.value = history.map((msg, idx) => ({
        id: `${conversationId}-${idx}`,
        role: msg.role,
        content: msg.content,
        timestamp: Date.now() - (history.length - idx) * 1000,
      }))
    } catch {
      messages.value = []
    } finally {
      isLoading.value = false
    }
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
    addThinkingStep,
    addToolCall,
    addToolResult,
    appendAssistantContent,
    finishAssistantMessage,
    newConversation,
    switchConversation,
    loadSessions,
    removeSession,
    stopGeneration,
  }
})
