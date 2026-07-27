import request from '@/utils/request'

// AI对话相关接口
export interface ChatRequest {
  question: string
  conversationId?: string
}

export interface ChatResponse {
  answer: string
  conversationId: string
}

export interface Session {
  id: string
  conversationId: string
  userId: number
  title: string
  createTime: number
  updateTime: number
}

export interface HotQuestion {
  id: number
  question: string
  category: string
  sort: number
}

export interface ChatHistoryMsg {
  role: 'user' | 'assistant'
  content: string
}

export interface CourseCard {
  id: number
  name: string
  coverUrl: string
  price: number
  free: number
  score: number
  sectionNum: number
  mediaDuration: number
}

export interface OrderResult {
  orderId: number
  courseName: string
  price: number
  status: string
}

// AI对话（非流式）
export function chatText(data: ChatRequest): Promise<ChatResponse> {
  return request.post('/aigc/chat/text', data)
}

// 获取会话列表
export function getSessionList(): Promise<Session[]> {
  return request.get('/aigc/session/list')
}

// 获取会话聊天历史
export function getChatHistory(conversationId: string): Promise<ChatHistoryMsg[]> {
  return request.get(`/aigc/session/${conversationId}/history`)
}

// 删除会话
export function deleteSession(id: string): Promise<void> {
  return request.delete(`/aigc/session/${id}`)
}

// 获取热门问题
export function getHotQuestions(): Promise<HotQuestion[]> {
  return request.get('/aigc/hot-questions')
}

// 创建订单（AI助手购买）
export function createOrder(courseId: number): Promise<OrderResult> {
  return request.post('/aigc/order/create', { courseId })
}
