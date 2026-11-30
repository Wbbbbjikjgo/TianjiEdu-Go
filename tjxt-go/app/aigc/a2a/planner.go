package a2a

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// PlanStep 规划步骤
type PlanStep struct {
	Step   int            `json:"step"`
	Agent  string         `json:"agent"`
	Skill  string         `json:"skill"`
	Params map[string]any `json:"params"`
	Reason string         `json:"reason"`
}

// StepResult 步骤执行结果
type StepResult struct {
	Step        int      `json:"step"`
	Agent       string   `json:"agent"`
	Skill       string   `json:"skill"`
	Success     bool     `json:"success"`
	Data        any      `json:"data,omitempty"`
	Error       string   `json:"error,omitempty"`
	Message     string   `json:"message,omitempty"`
	NeedConfirm bool     `json:"needConfirm,omitempty"`
	Missing     []string `json:"missingSlots,omitempty"`
}

// Planner LLM 多步规划器（多 Agent 协作）
type Planner struct {
	chatModel model.ToolCallingChatModel
	registry  *Registry
	audit     *Audit
}

func NewPlanner(m model.ToolCallingChatModel, reg *Registry, audit *Audit) *Planner {
	return &Planner{chatModel: m, registry: reg, audit: audit}
}

func (p *Planner) catalog() string {
	var sb strings.Builder
	for _, name := range p.registry.Names() {
		agent, _ := p.registry.Get(name)
		for _, skill := range agent.Specs() {
			sb.WriteString(fmt.Sprintf("- agent=%s skill=%s 必填=%v 说明=%s\n",
				name, skill.Name, skill.Required, skill.Description))
		}
	}
	return sb.String()
}

// Plan 让 LLM 根据可用工具生成执行计划
func (p *Planner) Plan(ctx context.Context, question string, userID int64) ([]PlanStep, error) {
	if p.chatModel == nil {
		return p.fallbackPlan(question), nil
	}
	prompt := fmt.Sprintf(`你是任务规划器。请把用户请求拆解为最多 4 步，每步调用一个工具。
可用工具：
%s
用户请求：%s

只返回 JSON 数组，格式：
[{"step":1,"agent":"course","skill":"search_courses","params":{"keyword":"Go"},"reason":"..."}]
规则：只能使用上面列出的 agent/skill；参数名必须匹配；不需要工具时返回 []。`, p.catalog(), question)

	resp, err := p.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个只输出 JSON 数组的规划器。"),
		schema.UserMessage(prompt),
	})
	if err != nil || resp == nil {
		return p.fallbackPlan(question), nil
	}
	content := strings.TrimSpace(resp.Content)
	start, end := strings.Index(content, "["), strings.LastIndex(content, "]")
	if start < 0 || end <= start {
		return p.fallbackPlan(question), nil
	}
	var steps []PlanStep
	if err := json.Unmarshal([]byte(content[start:end+1]), &steps); err != nil {
		return p.fallbackPlan(question), nil
	}

	valid := make([]PlanStep, 0, len(steps))
	for _, s := range steps {
		agent, ok := p.registry.Get(s.Agent)
		if !ok {
			continue
		}
		if _, ok := agent.GetSpec(s.Skill); !ok {
			continue
		}
		if s.Params == nil {
			s.Params = map[string]any{}
		}
		s.Step = len(valid) + 1
		valid = append(valid, s)
		if len(valid) >= 4 {
			break
		}
	}
	if len(valid) == 0 {
		return p.fallbackPlan(question), nil
	}
	return valid, nil
}

func (p *Planner) fallbackPlan(question string) []PlanStep {
	ir := ruleRecognize(question)
	route, ok := intentRoutes[ir.Intent]
	if !ok {
		return nil
	}
	return []PlanStep{{Step: 1, Agent: route.Agent, Skill: route.Skill, Params: map[string]any{}, Reason: "规则兜底"}}
}

// Execute 顺序执行计划
func (p *Planner) Execute(ctx context.Context, convId string, steps []PlanStep, userID int64, confirm bool) []StepResult {
	results := make([]StepResult, 0, len(steps))
	for _, step := range steps {
		params := step.Params
		if params == nil {
			params = map[string]any{}
		}
		if userID > 0 {
			if _, ok := params["userId"]; !ok {
				params["userId"] = userID
			}
		}
		start := nowMillis()
		res := p.registry.Invoke(ctx, step.Agent, Task{Skill: step.Skill, Parameters: params, Confirm: confirm})
		if p.audit != nil {
			p.audit.Record(AuditRecord{
				ConversationID: convId, UserID: userID, Agent: step.Agent, Skill: step.Skill,
				Params: params, Success: res.Success, LatencyMS: nowMillis() - start, Error: res.Error,
			})
		}
		sr := StepResult{
			Step: step.Step, Agent: step.Agent, Skill: step.Skill, Success: res.Success,
			Data: res.Data, Error: res.Error, Message: res.Message,
			NeedConfirm: res.NeedConfirm, Missing: res.MissingSlots,
		}
		results = append(results, sr)
		if !res.Success {
			break
		}
	}
	return results
}

func nowMillis() int64 {
	return time.Now().UnixMilli()
}
