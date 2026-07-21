// SSE (Server-Sent Events) 流式请求封装
// 用于对接Go后端的AI流式对话接口

interface SSEOptions {
  url: string
  data: Record<string, any>
  onMessage: (data: any) => void
  onError?: (error: Error) => void
  onDone?: () => void
  headers?: Record<string, string>
}

export function createSSE(options: SSEOptions): AbortController {
  const controller = new AbortController()
  const { url, data, onMessage, onError, onDone, headers } = options

  const token = localStorage.getItem('token')
  const requestHeaders: Record<string, string> = {
    'Content-Type': 'application/json',
    ...headers,
  }
  if (token) {
    requestHeaders['Authorization'] = `Bearer ${token}`
  }

  fetch(url, {
    method: 'POST',
    headers: requestHeaders,
    body: JSON.stringify(data),
    signal: controller.signal,
  })
    .then(async (response) => {
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const reader = response.body?.getReader()
      if (!reader) {
        throw new Error('No reader available')
      }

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

            // 检查结束标记
            if (dataStr === '[DONE]') {
              onDone?.()
              return
            }

            try {
              const parsed = JSON.parse(dataStr)
              onMessage(parsed)
            } catch {
              // 非JSON数据，直接传递
              onMessage({ content: dataStr })
            }
          }
        }
      }

      onDone?.()
    })
    .catch((error) => {
      if (error.name === 'AbortError') return
      onError?.(error)
    })

  return controller
}

// 便捷方法：发送AI对话流式请求
export function chatStream(
  question: string,
  conversationId: string | undefined,
  onChunk: (content: string) => void,
  onDone: () => void,
  onError?: (error: Error) => void
): AbortController {
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010'
  return createSSE({
    url: `${baseUrl}/aigc/chat/stream`,
    data: { question, conversationId },
    onMessage: (data) => {
      if (data.content) {
        onChunk(data.content)
      }
    },
    onDone,
    onError,
  })
}
