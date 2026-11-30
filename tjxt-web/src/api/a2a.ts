// A2A 多智能体接口（直接使用 fetch，因为 A2A 返回原生 JSON 协议）
const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010'

export interface AgentInfo {
  name: string
  agentName: string
  description: string
  version: string
  url: string
  skills: string[]
}

export interface AgentTool {
  name: string
  description: string
  tags?: string[]
  required?: string[]
  sensitive?: boolean
  parameters?: Record<string, any>
}

async function getJSON<T>(path: string): Promise<T> {
  const token = localStorage.getItem('token')
  const res = await fetch(`${baseUrl}${path}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  return res.json()
}

export async function getAgents(): Promise<AgentInfo[]> {
  const data = await getJSON<{ agents: AgentInfo[] }>('/aigc/a2a/agents')
  return data.agents || []
}

export async function getAgentTools(name: string): Promise<AgentTool[]> {
  const data = await getJSON<{ tools: AgentTool[] }>(`/aigc/a2a/agents/${name}/tools`)
  return data.tools || []
}

export async function getMetrics(): Promise<Record<string, any>> {
  return getJSON('/aigc/a2a/metrics')
}
