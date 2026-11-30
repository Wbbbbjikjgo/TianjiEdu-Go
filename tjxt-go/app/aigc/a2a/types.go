package a2a

import "context"

// Skill 对齐 A2A AgentCard 中的技能
type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"`
}

// ToolSpec 工具/技能定义：参数 schema、必填项、是否敏感操作
type ToolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Tags        []string       `json:"tags,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
	Required    []string       `json:"required,omitempty"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	// Risk 风险等级：read / write / danger（借鉴 ERP-AGENT 的工具策略）
	Risk string `json:"risk,omitempty"`
	// Denied 是否被策略禁止调用
	Denied bool `json:"denied,omitempty"`
}

// FormField 结构化补参/确认表单字段（借鉴 ERP-AGENT HITL）
type FormField struct {
	Key         string              `json:"key"`
	Label       string              `json:"label"`
	Type        string              `json:"type"`
	Required    bool                `json:"required"`
	Placeholder string              `json:"placeholder,omitempty"`
	Help        string              `json:"help,omitempty"`
	Options     []map[string]string `json:"options,omitempty"`
}

// Interrupt 人工介入（确认/补参）
type Interrupt struct {
	Type        string      `json:"type"` // approval | supplement
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	Agent       string      `json:"agent"`
	Skill       string      `json:"skill"`
	Action      string      `json:"action,omitempty"`
	Fields      []FormField `json:"fields,omitempty"`
	Missing     []string    `json:"missing,omitempty"`
	Risk        string      `json:"risk,omitempty"`
}

// AgentCard A2A 协议中的 Agent 名片
type AgentCard struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Version      string         `json:"version"`
	URL          string         `json:"url"`
	Skills       []Skill        `json:"skills"`
	Capabilities map[string]any `json:"capabilities"`
}

// Task A2A 任务请求
type Task struct {
	Skill      string         `json:"skill"`
	Parameters map[string]any `json:"parameters"`
	Confirm    bool           `json:"confirm"`
}

// TaskResult A2A 任务结果
type TaskResult struct {
	Success      bool     `json:"success"`
	Data         any      `json:"data,omitempty"`
	Error        string   `json:"error,omitempty"`
	Message      string   `json:"message,omitempty"`
	MissingSlots []string `json:"missingSlots,omitempty"`
	NeedConfirm  bool     `json:"needConfirm,omitempty"`
	Sensitive    bool     `json:"sensitive,omitempty"`
}

// Handler 技能执行函数
type Handler func(ctx context.Context, params map[string]any) (any, error)

// Session 会话上下文（多轮补槽用）
type Session struct {
	ID       string           `json:"id"`
	Intent   string           `json:"intent"`
	Agent    string           `json:"agent"`
	Skill    string           `json:"skill"`
	Slots    map[string]any   `json:"slots"`
	Missing  []string         `json:"missing"`
	Pending  bool             `json:"pending"`
	Messages []map[string]any `json:"messages"`
}
