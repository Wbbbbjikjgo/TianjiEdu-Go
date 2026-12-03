package orchestrator

import (
	"context"
	"strings"
	"sync"
	"testing"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/moduleagents"
	"tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type recorder struct {
	mu      sync.Mutex
	sawHint bool
}

func (r *recorder) markHint() {
	r.mu.Lock()
	r.sawHint = true
	r.mu.Unlock()
}
func (r *recorder) hintSeen() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sawHint
}

// scriptModel 模拟一个会「逐轮反应」的模型：主 Agent 调模块子 Agent，子 Agent 调 API 工具。
type scriptModel struct {
	tools []*schema.ToolInfo
	rec   *recorder
}

func (s *scriptModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	cp := *s
	cp.tools = tools
	return &cp, nil
}

func (s *scriptModel) Stream(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := s.Generate(ctx, in, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{msg}), nil
}

func (s *scriptModel) Generate(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var sys, all strings.Builder
	hasToolResult := false
	for _, m := range in {
		if m.Role == schema.System {
			sys.WriteString(m.Content)
		}
		if m.Role == schema.Tool {
			hasToolResult = true
		}
		all.WriteString(m.Content)
		all.WriteString("\n")
	}
	text := all.String()

	if strings.Contains(text, "检测到可能相关的技能") {
		s.rec.markHint()
	}

	// 意图识别
	if strings.Contains(text, "分层的意图/工具规划器") {
		q := between(text, "用户输入：", "\n\n要求：")
		return assistant(intentJSON(q)), nil
	}
	// 技能挑选
	if strings.Contains(text, "技能选择器") {
		return assistant(`{"skills":[]}`), nil
	}
	// 模块 Agent（每个模块自己的提示词里都有「模块 Agent」）
	if strings.Contains(sys.String(), "模块 Agent") {
		if !hasToolResult {
			name := pickSafeTool(s.tools, "")
			if name == "" {
				return assistant("该模块无可用接口"), nil
			}
			return assistantToolCall(name, `{}`), nil
		}
		return assistant("模块查询完成：Go 微服务实战、Java 并发编程 等 3 门课程。"), nil
	}
	// 主 Agent
	if strings.Contains(sys.String(), "主控 AI") {
		if !hasToolResult {
			return assistantToolCall("module_course", `{"instruction":"帮用户查询 Go 课程"}`), nil
		}
		return assistant("已为你查到课程：Go 微服务实战、Java 并发编程 等。"), nil
	}
	return assistant("ok"), nil
}

func assistant(text string) *schema.Message {
	return schema.AssistantMessage(text, nil)
}

func assistantToolCall(name, args string) *schema.Message {
	return schema.AssistantMessage("", []schema.ToolCall{{
		ID: "call_1", Type: "function",
		Function: schema.FunctionCall{Name: name, Arguments: args},
	}})
}

func intentJSON(q string) string {
	switch {
	case strings.Contains(q, "买") || strings.Contains(q, "下单") || strings.Contains(q, "购买"):
		return `{"tools":[{"module":"trade","tool":"trade_POST_orders_placeOrder","params":{}}]}`
	case strings.Contains(q, "学习进度"):
		return `{"tools":[{"module":"learning","tool":"learning_GET_learning_records_course_courseId","params":{}}]}`
	case strings.Contains(q, "订单"):
		return `{"tools":[{"module":"trade","tool":"trade_GET_orders_page","params":{}}]}`
	case strings.Contains(q, "课程"):
		return `{"tools":[{"module":"course","tool":"course_GET_courses_page","params":{}}]}`
	default:
		return `{"tools":[]}`
	}
}

func between(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	s = s[i+len(start):]
	j := strings.Index(s, end)
	if j < 0 {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[:j])
}

func pickSafeTool(tools []*schema.ToolInfo, module string) string {
	for _, t := range tools {
		if !strings.Contains(t.Name, "_GET_") {
			continue
		}
		if strings.Contains(t.Name, "_id") || strings.Contains(t.Name, "Id") {
			continue
		}
		if module == "" || strings.Contains(t.Name, module) {
			return t.Name
		}
	}
	return ""
}

func newChain(t *testing.T) (*MainAgent, *recorder) {
	t.Helper()
	rec := &recorder{}
	fake := &scriptModel{rec: rec}

	mgr := skill.InitManager(t.TempDir())
	_, err := mgr.Install("course-guide", `# Go 课程指南
Go课程查询与购买 UNIQUE_SKILL_MARKER 指导`, "test")
	if err != nil {
		t.Fatalf("install skill: %v", err)
	}
	mgr.SetChatModel(fake)

	exec := apitools.NewExecutor("", true)
	reg := apitools.NewRegistry(exec)

	main := NewMainAgent(context.Background(), MainAgentConfig{
		ChatModel: fake,
		Tools:     reg,
		Skills:    mgr,
		Context:   core.NewContextManager(),
	})
	return main, rec
}

func TestReactChainEndToEnd(t *testing.T) {
	main, rec := newChain(t)
	res := main.HandleInput(context.Background(), "c1", 1, Input{Question: "帮我查一下Go课程"})
	if res.SlotFill != nil {
		t.Fatalf("unexpected slot fill: %+v", res.SlotFill)
	}
	if !strings.Contains(res.Answer, "Go") {
		t.Fatalf("expected course answer, got %q (agent=%s)", res.Answer, res.Agent)
	}
	if res.Agent != "main_react" {
		t.Fatalf("expected main_react, got %s", res.Agent)
	}
	if !rec.hintSeen() {
		t.Fatal("技能选择未进入链路（主 Agent 应收到相关技能名提示，再由 skill_agent 按需加载）")
	}
}

func TestSlotFillThenResume(t *testing.T) {
	main, _ := newChain(t)
	res := main.HandleInput(context.Background(), "c2", 1, Input{Question: "查一下我的学习进度"})
	if res.SlotFill == nil {
		t.Fatalf("expected slot fill, got %+v", res)
	}
	if res.SlotFill.Fields[0].Name != "courseId" {
		t.Fatalf("expected courseId field, got %+v", res.SlotFill.Fields)
	}

	// 前端弹窗回填 courseId 后 resume
	res2 := main.HandleInput(context.Background(), "c2", 1, Input{
		Question: "已补充", Slots: map[string]any{"courseId": int64(1)},
	})
	if res2.SlotFill != nil {
		t.Fatalf("should not ask again after fill: %+v", res2.SlotFill)
	}
	if res2.Agent != "main_react" || !strings.Contains(res2.Answer, "Go") {
		t.Fatalf("resume should go back through eino graph and run react, got agent=%s answer=%q", res2.Agent, res2.Answer)
	}
}

// ExternalMCPAgent 必须作为独立 Agent 存在（专门调用外部 MCP 工具）。
func TestExternalMCPAgentToolInfo(t *testing.T) {
	reg := skill.InitMCPRegistry()
	ea := &externalMCPTool{mcp: reg, cm: nil}
	info, err := ea.Info(context.Background())
	if err != nil || info.Name != "external_mcp_agent" {
		t.Fatalf("external mcp agent tool info: %+v err=%v", info, err)
	}
}

// 模块 Agent 的提示词里必须注入该模块全部工具的全名（且不混入其它模块）。
func TestModuleToolCatalog(t *testing.T) {
	main, _ := newChain(t)
	cat := moduleagents.ToolCatalog(main.tools, "course")
	if !strings.Contains(cat, "course_GET_courses_page") || !strings.Contains(cat, "course_GET_courses_baseInfo_id") {
		t.Fatalf("course catalog should contain full tool names:\n%s", cat)
	}
	if strings.Contains(cat, "trade_GET_orders_page") {
		t.Fatalf("course catalog should not contain other module tools:\n%s", cat)
	}
}

// SkillAgent 必须作为独立 Agent 存在（按需挑选/下载/加载技能）。
func TestSkillAgentToolInfo(t *testing.T) {
	mgr := skill.InitManager(t.TempDir())
	sa := newSkillAgentTool(mgr, nil)
	info, err := sa.Info(context.Background())
	if err != nil || info.Name != "skill_agent" {
		t.Fatalf("skill agent tool info: %+v err=%v", info, err)
	}
	if !strings.Contains(info.Desc, "按需") {
		t.Fatalf("skill agent should describe on-demand loading: %s", info.Desc)
	}
}

// 每个后端模块都必须是一个显式 Agent：有自己的名字、提示词、且工具=该模块全部接口。
func TestExplicitModuleAgents(t *testing.T) {
	main, _ := newChain(t)
	agents := main.ModuleAgents()
	if len(agents) < 13 {
		t.Fatalf("expected 13 module agents, got %d: %+v", len(agents), agents)
	}
	for _, a := range agents {
		if !strings.HasSuffix(a.Name, "Agent") {
			t.Errorf("module %s should have explicit agent name, got %q", a.Key, a.Name)
		}
		if strings.TrimSpace(a.Prompt) == "" {
			t.Errorf("module %s agent has empty prompt", a.Key)
		}
		if a.ToolCount == 0 {
			t.Errorf("module %s agent has no tools", a.Key)
		}
	}
}

// 意图补槽 Agent、主规划 Agent、外部 MCP Agent、技能 Agent 必须显式存在。
func TestSpecialAgents(t *testing.T) {
	main, _ := newChain(t)
	specials := main.SpecialAgents()
	got := map[string]bool{}
	for _, s := range specials {
		got[s.Name] = true
		if strings.TrimSpace(s.Role) == "" {
			t.Errorf("special agent %s has empty role", s.Name)
		}
	}
	for _, want := range []string{"IntentSlotAgent", "MainPlannerAgent"} {
		if !got[want] {
			t.Errorf("missing special agent %s, got %+v", want, specials)
		}
	}
}

func TestDangerConfirmFlow(t *testing.T) {
	main, _ := newChain(t)
	res := main.HandleInput(context.Background(), "c3", 1, Input{Question: "帮我买课程1"})
	if !res.NeedConfirm || res.Confirm == nil {
		t.Fatalf("expected confirm, got %+v", res)
	}
	res2 := main.HandleInput(context.Background(), "c3", 1, Input{Question: "确认", Confirm: true})
	if res2.NeedConfirm {
		t.Fatalf("should proceed after confirm: %+v", res2)
	}
	if res2.Agent != "main_react" || !strings.Contains(res2.Answer, "Go") {
		t.Fatalf("confirm resume should run react, got agent=%s answer=%q", res2.Agent, res2.Answer)
	}
}
