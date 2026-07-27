// SSE (Server-Sent Events) 流式请求封装
// 支持结构化事件：thinking / tool_call / tool_result / content / session / error

// 思考步骤
export interface ThinkingStep {
  step: string
  content: string
}

// 工具调用事件
export interface ToolCallEvent {
  tool: string
  label: string
  api?: string
  params?: Record<string, any>
}

// 工具结果事件
export interface ToolResultEvent {
  tool: string
  label: string
  render: string   // 前端渲染类型: course_list / order_info / empty / text
  count?: number
  result: any      // 结构化数据
}

interface StreamCallbacks {
  onSession?: (conversationId: string) => void
  onThinking?: (step: ThinkingStep) => void
  onToolCall?: (event: ToolCallEvent) => void
  onToolResult?: (event: ToolResultEvent) => void
  onContent?: (chunk: string) => void
  onError?: (message: string) => void
  onDone?: () => void
}

// 便捷方法：发送AI对话流式请求（结构化事件版）
export function chatStream(
  question: string,
  conversationId: string | undefined,
  callbacks: StreamCallbacks
): AbortController {
  const controller = new AbortController()
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010'

  const token = localStorage.getItem('token')
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  fetch(`${baseUrl}/aigc/chat/stream`, {
    method: 'POST',
    headers,
    body: JSON.stringify({ question, conversationId }),
    signal: controller.signal,
  })
    .then(async (response) => {
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const reader = response.body?.getReader()
      if (!reader) throw new Error('No reader available')

      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const dataStr = line.slice(6).trim()

            if (dataStr === '[DONE]') {
              callbacks.onDone?.()
              return
            }

            try {
              const parsed = JSON.parse(dataStr)
              handleEvent(parsed, callbacks)
            } catch {
              // 非JSON，当作content
              callbacks.onContent?.(dataStr)
            }
          }
        }
      }

      callbacks.onDone?.()
    })
    .catch((error) => {
      if (error.name === 'AbortError') return
      callbacks.onError?.(error.message || '网络错误')
    })

  return controller
}

// 解析结构化事件
function handleEvent(parsed: any, callbacks: StreamCallbacks) {
  if (!parsed.type) {
    // 兼容旧格式
    if (parsed.conversationId) callbacks.onSession?.(parsed.conversationId)
    else if (parsed.content) callbacks.onContent?.(parsed.content)
    else if (parsed.error) callbacks.onError?.(parsed.error)
    return
  }

  switch (parsed.type) {
    case 'session':
      callbacks.onSession?.(parsed.data?.conversationId || '')
      break
    case 'thinking':
      callbacks.onThinking?.(parsed.data as ThinkingStep)
      break
    case 'tool_call':
      callbacks.onToolCall?.(parsed.data as ToolCallEvent)
      break
    case 'tool_result':
      callbacks.onToolResult?.(parsed.data as ToolResultEvent)
      break
    case 'content':
      callbacks.onContent?.(typeof parsed.data === 'string' ? parsed.data : '')
      break
    case 'error':
      callbacks.onError?.(parsed.data?.message || '未知错误')
      break
  }
}
