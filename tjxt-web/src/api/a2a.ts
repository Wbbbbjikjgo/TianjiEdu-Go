// A2A 多智能体接口（直接使用 fetch，A2A / 注册中心返回原生 JSON）
const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:10010'

export interface AgentInfo {
  name: string
  agentName: string
  description: string
  version: string
  url: string
  skills: string[]
  source?: string
}

export interface AgentTool {
  name: string
  description: string
  required?: string[]
  sensitive?: boolean
  risk?: string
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

// 从 A2A 注册中心发现在线 Agent
export async function getAgents(): Promise<AgentInfo[]> {
  const data = await getJSON<{ agents: any[] }>('/aigc/a2a/registry/agents')
  const agents = data.agents || []
  return agents.map((a) => ({
    name: a.name,
    agentName: a.name,
    description: a.description || '',
    version: '1.0.0',
    url: a.url,
    skills: (a.skills || []).map((s: any) => (typeof s === 'string' ? s : s.name || s.id || '')),
    source: a.source,
  }))
}

// 通过网关代理获取远程 AgentCard，取 skills 作为工具列表
export async function getAgentTools(name: string): Promise<AgentTool[]> {
  const card = await getJSON<any>(`/aigc/a2a/registry/agents/${name}/card`)
  const skills = card.skills || []
  return skills.map((s: any) => ({
    name: s.id || s.name,
    description: s.description || '',
    risk: s.risk,
    sensitive: !!s.sensitive,
  }))
}
