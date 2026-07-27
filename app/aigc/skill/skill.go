package skill

import (
	"context"
	"fmt"
	"sync"
)

// Skill 技能接口 - 小天的每个能力都是一个Skill
type Skill interface {
	// Name 技能唯一标识
	Name() string
	// Description 技能描述（给LLM看，用于判断是否调用）
	Description() string
	// Agent 归属哪个子Agent模块
	Agent() string
	// API 对应的后端接口路径（展示用）
	API() string
	// Keywords 触发关键词（路由匹配用）
	Keywords() []string
	// Execute 执行技能，返回结构化结果
	Execute(ctx context.Context, params map[string]interface{}) (*Result, error)
}

// Result 技能执行结果
type Result struct {
	// Render 前端渲染类型: course_list / order_list / user_info / stats / status / text / json
	Render string `json:"render"`
	// Label 结果标签
	Label string `json:"label"`
	// Count 结果数量
	Count int `json:"count"`
	// Data 结构化数据（前端渲染用）
	Data interface{} `json:"data"`
	// Summary 文本摘要（给LLM生成回答用）
	Summary string `json:"summary"`
}

// Registry 技能注册表（全局单例）
type Registry struct {
	mu     sync.RWMutex
	skills map[string]Skill
}

var globalRegistry = &Registry{
	skills: make(map[string]Skill),
}

// Global 获取全局技能注册表
func Global() *Registry {
	return globalRegistry
}

// Register 注册技能
func (r *Registry) Register(s Skill) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skills[s.Name()] = s
}

// Get 获取技能
func (r *Registry) Get(name string) (Skill, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.skills[name]
	return s, ok
}

// All 获取所有技能
func (r *Registry) All() []Skill {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]Skill, 0, len(r.skills))
	for _, s := range r.skills {
		list = append(list, s)
	}
	return list
}

// MatchByKeywords 根据用户输入匹配技能（关键词命中）
func (r *Registry) MatchByKeywords(question string) []Skill {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []Skill
	for _, s := range r.skills {
		for _, kw := range s.Keywords() {
			if containsIgnoreCase(question, kw) {
				matched = append(matched, s)
				break
			}
		}
	}
	return matched
}

// ListInfo 技能列表信息（API返回用）
type ListInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Agent       string   `json:"agent"`
	API         string   `json:"api"`
	Keywords    []string `json:"keywords"`
	Type        string   `json:"type"` // "builtin" or "mcp"
}

// List 获取所有技能信息
func (r *Registry) List() []ListInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]ListInfo, 0, len(r.skills))
	for _, s := range r.skills {
		skillType := "builtin"
		if _, ok := s.(*MCPSkill); ok {
			skillType = "mcp"
		}
		list = append(list, ListInfo{
			Name:        s.Name(),
			Description: s.Description(),
			Agent:       s.Agent(),
			API:         s.API(),
			Keywords:    s.Keywords(),
			Type:        skillType,
		})
	}
	return list
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 &&
		(len(s) >= len(substr)) &&
		containsLower(toLower(s), toLower(substr))
}

func toLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 32
		}
	}
	return string(b)
}

func containsLower(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ===== MCP Skill 适配器 =====

// MCPSkill 通过MCP协议连接的外部技能
type MCPSkill struct {
	name        string
	description string
	agent       string
	api         string
	keywords    []string
	mcpClient   *MCPClient
	toolName    string
}

// NewMCPSkill 创建MCP外部技能
func NewMCPSkill(name, desc, agentName, api string, keywords []string, client *MCPClient, toolName string) *MCPSkill {
	return &MCPSkill{
		name:        name,
		description: desc,
		agent:       agentName,
		api:         api,
		keywords:    keywords,
		mcpClient:   client,
		toolName:    toolName,
	}
}

func (m *MCPSkill) Name() string        { return m.name }
func (m *MCPSkill) Description() string { return m.description }
func (m *MCPSkill) Agent() string       { return m.agent }
func (m *MCPSkill) API() string         { return m.api }
func (m *MCPSkill) Keywords() []string  { return m.keywords }

func (m *MCPSkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	if m.mcpClient == nil {
		return nil, fmt.Errorf("MCP客户端未连接")
	}
	result, err := m.mcpClient.CallTool(ctx, m.toolName, params)
	if err != nil {
		return nil, err
	}
	return &Result{
		Render:  "json",
		Label:   m.description,
		Count:   1,
		Data:    result,
		Summary: fmt.Sprintf("MCP工具[%s]返回: %v", m.toolName, result),
	}, nil
}
