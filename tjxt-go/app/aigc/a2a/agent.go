package a2a

import (
	"context"
	"fmt"
	"strings"
)

// BaseAgent 通用 Agent 实现：注册技能后即可通过 A2A 调用
type BaseAgent struct {
	agentName   string
	description string
	version     string
	skills      []Skill
	specs       map[string]*ToolSpec
	handlers    map[string]Handler
}

func NewAgent(name, description, version string) *BaseAgent {
	if version == "" {
		version = "1.0.0"
	}
	return &BaseAgent{
		agentName:   name,
		description: description,
		version:     version,
		specs:       make(map[string]*ToolSpec),
		handlers:    make(map[string]Handler),
	}
}

func (a *BaseAgent) Name() string        { return a.agentName }
func (a *BaseAgent) Description() string { return a.description }
func (a *BaseAgent) Version() string     { return a.version }

// Register 注册技能
func (a *BaseAgent) Register(spec *ToolSpec, h Handler) {
	a.specs[spec.Name] = spec
	a.handlers[spec.Name] = h
	a.skills = append(a.skills, Skill{Name: spec.Name, Description: spec.Description, Tags: spec.Tags})
}

func (a *BaseAgent) GetSpec(skill string) (*ToolSpec, bool) {
	s, ok := a.specs[skill]
	return s, ok
}

func (a *BaseAgent) Specs() map[string]*ToolSpec { return a.specs }

// Card 生成 Agent 名片
func (a *BaseAgent) Card(url string) AgentCard {
	return AgentCard{
		Name:         a.agentName,
		Description:  a.description,
		Version:      a.version,
		URL:          url,
		Skills:       a.skills,
		Capabilities: map[string]any{"streaming": false, "pushNotifications": false},
	}
}

// HandleTask 执行任务（含必填校验、敏感操作确认）
func (a *BaseAgent) HandleTask(ctx context.Context, task Task) TaskResult {
	spec, ok := a.specs[task.Skill]
	if !ok {
		return TaskResult{Success: false, Error: "skill not found: " + task.Skill}
	}
	h, ok := a.handlers[task.Skill]
	if !ok {
		return TaskResult{Success: false, Error: "skill handler not found: " + task.Skill}
	}
	if spec.Denied {
		return TaskResult{Success: false, Error: "[权限拒绝] 工具 " + spec.Name + " 被策略禁止调用"}
	}

	if missing := missingParams(spec, task.Parameters); len(missing) > 0 {
		return TaskResult{
			Success:      false,
			MissingSlots: missing,
			Message:      missingMessage(spec.Name, missing),
		}
	}

	requiresConfirm := spec.Sensitive || spec.Risk == "write" || spec.Risk == "danger"
	if requiresConfirm && !task.Confirm {
		return TaskResult{
			Success:     false,
			NeedConfirm: true,
			Sensitive:   true,
			Message:     confirmMessage(spec.Name, spec.Description),
		}
	}

	data, err := h(ctx, task.Parameters)
	if err != nil {
		return TaskResult{Success: false, Error: err.Error()}
	}
	return TaskResult{Success: true, Data: data}
}

func missingParams(spec *ToolSpec, params map[string]any) []string {
	var missing []string
	for _, key := range spec.Required {
		v, ok := params[key]
		if !ok || isEmpty(v) {
			missing = append(missing, key)
		}
	}
	return missing
}

func isEmpty(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case float64:
		return t == 0
	case int:
		return t == 0
	case int64:
		return t == 0
	case []any:
		return len(t) == 0
	case []int64:
		return len(t) == 0
	case []string:
		return len(t) == 0
	}
	return false
}

func missingMessage(skill string, missing []string) string {
	labels := make([]string, 0, len(missing))
	for _, m := range missing {
		labels = append(labels, slotLabel(m))
	}
	return fmt.Sprintf("要执行「%s」还需要以下信息：%s。请补充后我再继续。", skill, strings.Join(labels, "、"))
}

func confirmMessage(skill, desc string) string {
	return fmt.Sprintf("「%s（%s）」属于敏感操作，可能涉及支付或隐私。请确认是否继续（回复“确认”）。", skill, desc)
}

func slotLabel(key string) string {
	switch key {
	case "courseId":
		return "课程ID"
	case "courseIds":
		return "课程ID列表"
	case "orderId":
		return "订单ID"
	case "couponId", "couponIds":
		return "优惠券ID"
	case "roleId":
		return "角色ID"
	case "userId":
		return "用户ID"
	case "bizIds":
		return "业务ID列表"
	case "questionIds":
		return "题目ID列表"
	case "studentIds":
		return "学生ID列表"
	case "keyword":
		return "关键词"
	case "phone":
		return "手机号"
	case "templateCode":
		return "短信模板编码"
	}
	return key
}
