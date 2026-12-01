package registry

// AgentSkill A2A AgentCard 中的一个技能
type AgentSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Examples    []string `json:"examples,omitempty"`
}

// Registration Agent 向注册中心提交的注册信息
type Registration struct {
	Name        string       `json:"name"`
	URL         string       `json:"url"`
	Description string       `json:"description,omitempty"`
	Skills      []AgentSkill `json:"skills,omitempty"`
	Interval    int          `json:"interval,omitempty"`
}

// AgentEntry 注册中心中的一条记录
type AgentEntry struct {
	Name        string       `json:"name"`
	URL         string       `json:"url"`
	Description string       `json:"description,omitempty"`
	Skills      []AgentSkill `json:"skills,omitempty"`
	LastSeen    int64        `json:"lastSeen"`
	Source      string       `json:"source,omitempty"`
}
