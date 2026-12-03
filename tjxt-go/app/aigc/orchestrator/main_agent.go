package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/moduleagents"
	"tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/zeromicro/go-zero/core/logx"
)

// Confirm 需要用户确认的敏感操作载荷（前端弹确认框）。
type Confirm struct {
	Tool    string `json:"tool"`
	Module  string `json:"module"`
	Summary string `json:"summary"`
	Message string `json:"message"`
}

// Result 主 Agent 结果
type Result struct {
	Answer      string            `json:"answer"`
	Agent       string            `json:"agent"`
	Intent      string            `json:"intent"`
	Found       bool              `json:"found"`
	Summary     string            `json:"summary,omitempty"`
	SlotFill    *core.SlotFill    `json:"slotFill,omitempty"`
	NeedConfirm bool              `json:"needConfirm,omitempty"`
	Confirm     *Confirm          `json:"confirm,omitempty"`
	Plan        []core.ToolIntent `json:"plan,omitempty"`
}

// Input 一次对话输入（支持前端提交结构化槽位/确认）。
type Input struct {
	Question string         `json:"question"`
	Slots    map[string]any `json:"slots,omitempty"`
	Confirm  bool           `json:"confirm,omitempty"`
}

// MainAgentConfig 主 Agent 依赖
type MainAgentConfig struct {
	ChatModel  model.ToolCallingChatModel
	Tools      *apitools.Registry
	Skills     *skill.Manager
	MCP        *skill.MCPRegistry
	Context    *core.ContextManager
	Persist    func(convId, question, answer string)
	ExtraTools []tool.BaseTool // 额外工具（如知识库 RAG、Markdown）
}

// MainAgent 主 Agent：意图识别 → eino 补槽/确认中断 → ReAct 规划执行各模块 Agent。
type MainAgent struct {
	chatModel   model.ToolCallingChatModel
	tools       *apitools.Registry
	skills      *skill.Manager
	mcp         *skill.MCPRegistry
	ctxmgr      *core.ContextManager
	intentAgent *IntentSlotAgent
	Persist     func(convId, question, answer string)
	extra       []tool.BaseTool

	moduleAgents map[string]*moduleTool
	mainReact    *react.Agent

	// eino 编排图（带 checkpoint，可中断/恢复）
	store    *memCheckpointStore
	runGraph compose.Runnable[*agentInput, *schema.Message]
	buildErr error
}

func NewMainAgent(ctx context.Context, cfg MainAgentConfig) *MainAgent {
	ctxmgr := cfg.Context
	if ctxmgr == nil {
		ctxmgr = core.NewContextManager()
	}
	m := &MainAgent{
		chatModel:    cfg.ChatModel,
		tools:        cfg.Tools,
		skills:       cfg.Skills,
		mcp:          cfg.MCP,
		ctxmgr:       ctxmgr,
		Persist:      cfg.Persist,
		extra:        cfg.ExtraTools,
		moduleAgents: map[string]*moduleTool{},
	}
	m.intentAgent = NewIntentSlotAgent(cfg.ChatModel, cfg.Tools)
	if err := m.build(ctx); err != nil {
		m.buildErr = err
		logx.Errorf("[MainAgent] 构建失败，将回退到通用回答: %v", err)
	}
	return m
}

// Reset 清空会话上下文
func (m *MainAgent) Reset(convId string) { m.ctxmgr.Reset(convId) }

// build 构建每个模块的子 Agent + 主 ReAct Agent + eino 编排图。
func (m *MainAgent) build(ctx context.Context) error {
	if m.chatModel == nil || m.tools == nil {
		return fmt.Errorf("chatModel/tools 未配置")
	}

	// 每个后端模块 = 一个显式定义的 Agent（名字/提示词见 package moduleagents）。
	for _, def := range moduleagents.All() {
		if len(m.tools.ModuleTools(def.Key)) == 0 {
			continue
		}
		mt, err := m.buildModuleAgent(ctx, def)
		if err != nil {
			return fmt.Errorf("构建模块 %s Agent 失败: %w", def.Key, err)
		}
		m.moduleAgents[def.Key] = mt
	}

	// 主 Agent 工具：各模块子 Agent + 技能工具 + 图表 + Markdown + 外部 MCP Agent
	var tools []tool.BaseTool
	for _, key := range m.moduleKeys() {
		tools = append(tools, m.moduleAgents[key])
	}
	if m.skills != nil {
		// 技能交给专门的 SkillAgent 按需挑选/下载/加载，主提示词不塞全部技能内容
		tools = append(tools, newSkillAgentTool(m.skills, m.chatModel))
	}
	tools = append(tools, apitools.ChartTool())
	tools = append(tools, apitools.MarkdownTool(""))
	tools = append(tools, m.extra...)
	if m.mcp != nil {
		tools = append(tools, &externalMCPTool{mcp: m.mcp, cm: m.chatModel})
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: m.chatModel,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          16,
		MessageModifier:  react.NewPersonaModifier(m.mainPersona()),
		GraphName:        "TianjiMainAgent",
	})
	if err != nil {
		return err
	}
	m.mainReact = agent

	// eino 编排图：补槽/确认用原生 Interrupt/Resume
	if err := m.buildGraph(ctx); err != nil {
		return fmt.Errorf("构建 eino 编排图失败: %w", err)
	}
	return nil
}

func (m *MainAgent) buildModuleAgent(ctx context.Context, def moduleagents.Definition) (*moduleTool, error) {
	// 模块 Agent 的工具严格等于「该模块的全部 API」，技能工具只给主 Agent 按需使用。
	tools := m.tools.ModuleTools(def.Key)
	// 把该模块「全部工具的全名 + 方法 路径 + 说明 + 必填参数」动态注入提示词，
	// 保证模型能按全名准确选择工具，且不会与路由目录漂移。
	persona := def.Prompt +
		"\n\n本模块可用工具清单（选择工具时必须使用下列「工具全称」，禁止自造或使用简称）:\n" +
		m.moduleToolCatalog(def.Key) + `
通用约束：
- 你必须调用提供给你的工具获取真实数据，禁止编造。
- 根据每一次工具的真实返回决定下一步，不要一次性盲调所有接口。
- 写操作（下单/退款/发短信等）属于敏感操作，执行前必须让用户确认。
- 参数不足时明确说明缺哪些字段，不要编造。用简洁中文总结。`

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: m.chatModel,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          10,
		MessageModifier:  react.NewPersonaModifier(persona),
		GraphName:        "Tianji" + def.Name,
	})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(tools))
	for _, t := range tools {
		if info, err := t.Info(ctx); err == nil {
			names = append(names, info.Name)
		}
	}
	return &moduleTool{module: def.Key, def: def, agent: agent, toolNames: names}, nil
}

// moduleToolCatalog 从同一份路由目录生成某模块「全部工具全名」清单，
// 注入到模块 Agent 的提示词里，避免手写工具名与代码漂移。
func (m *MainAgent) moduleToolCatalog(module string) string {
	var sb strings.Builder
	for _, rt := range m.tools.Routes() {
		if rt.Module != module {
			continue
		}
		req := make([]string, 0)
		for _, p := range rt.Params {
			if p.Required {
				req = append(req, p.Name)
			}
		}
		reqStr := "无"
		if len(req) > 0 {
			reqStr = strings.Join(req, ",")
		}
		sb.WriteString(fmt.Sprintf("- %s | %s %s | %s | 必填:%s\n",
			rt.ToolName, rt.Method, rt.Path, rt.Summary, reqStr))
	}
	return sb.String()
}

func (m *MainAgent) moduleKeys() []string {
	keys := make([]string, 0, len(m.moduleAgents))
	for k := range m.moduleAgents {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ModuleAgentInfo 供接口展示：一个模块 Agent 的定义与工具。
type ModuleAgentInfo struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Prompt      string   `json:"prompt"`
	Tools       []string `json:"tools"`
	ToolCount   int      `json:"toolCount"`
}

// SpecialAgentInfo 非模块类 Agent（意图补槽、主规划、外部 MCP）的描述。
type SpecialAgentInfo struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// SpecialAgents 返回意图补槽 Agent、主规划 Agent、外部 MCP Agent。
func (m *MainAgent) SpecialAgents() []SpecialAgentInfo {
	out := []SpecialAgentInfo{
		{Name: "IntentSlotAgent", Role: "意图识别（模块→API 路由→参数）+ 槽位缺失检测，缺失时触发 eino interrupt 弹窗补槽"},
		{Name: "MainPlannerAgent", Role: "主 ReAct Agent：按每一步工具返回自适应规划并调用各模块 Agent"},
	}
	if m.mcp != nil {
		out = append(out, SpecialAgentInfo{Name: "ExternalMCPAgent", Role: "加载并调用外部 MCP 市场工具（按需）"})
	}
	if m.skills != nil {
		out = append(out, SpecialAgentInfo{Name: "SkillAgent", Role: "技能按需挑选/加载/从 URL 下载到本地"})
	}
	return out
}

// ModuleAgents 返回所有模块 Agent（显式定义 + 实际绑定的工具）。
func (m *MainAgent) ModuleAgents() []ModuleAgentInfo {
	out := make([]ModuleAgentInfo, 0, len(m.moduleAgents))
	for _, key := range m.moduleKeys() {
		mt := m.moduleAgents[key]
		out = append(out, ModuleAgentInfo{
			Key: key, Name: mt.def.Name, Description: mt.def.Description,
			Prompt: mt.def.Prompt, Tools: mt.toolNames, ToolCount: len(mt.toolNames),
		})
	}
	return out
}

func (m *MainAgent) mainPersona() string {
	var sb strings.Builder
	sb.WriteString("你是天机学堂的主控 AI「小天」，负责理解用户复杂任务、规划步骤并调用各业务模块的子 Agent。\n可调用的模块子 Agent：\n")
	for _, key := range m.moduleKeys() {
		def := m.moduleAgents[key].def
		sb.WriteString(fmt.Sprintf("- module_%s：%s（%s）\n", key, def.Name, def.Description))
	}
	sb.WriteString(`
工作方式（必须遵守）：
1) 复杂任务拆成步骤，逐步调用对应模块子 Agent；每一步拿到结果后再决定下一步（ReAct：思考→行动→观察→再思考），不要一开始就把所有步骤全部执行。
2) 一个用户问题可能涉及多个模块，可以调用多个子 Agent。
3) 需要业务技能支持时用 skill_agent（它会按需挑选/下载/加载 SKILL.md，不要把技能内容全部塞进上下文）；需要外部信息时用 external_mcp_agent；需要画图用 generate_chart；需要写 Markdown 用 create_markdown。
4) 不要编造数据，最终用简洁中文总结。`)
	return sb.String()
}

// ===== Handle =====

// Handle 处理一次对话（兼容旧签名）。
func (m *MainAgent) Handle(ctx context.Context, convId string, userID int64, question string) Result {
	return m.HandleInput(ctx, convId, userID, Input{Question: question})
}

// HandleInput 处理一次对话（支持结构化补槽/确认）。
func (m *MainAgent) HandleInput(ctx context.Context, convId string, userID int64, in Input) Result {
	if convId == "" {
		convId = "default"
	}
	ctx = apitools.WithIdentity(ctx, userID, tokenFromCtx(ctx))
	question := strings.TrimSpace(in.Question)
	m.ctxmgr.AddMessage(convId, "user", question)
	sess := m.ctxmgr.GetOrCreate(convId)
	if sess.Slots == nil {
		sess.Slots = map[string]any{}
	}

	// 合并结构化补槽 + 文本槽位
	filled := core.NewSlotFiller().Fill(question)
	for k, v := range in.Slots {
		sess.Slots[k] = v
	}
	for k, v := range filled {
		if cur, ok := sess.Slots[k]; !ok || isEmptyAny(cur) {
			sess.Slots[k] = v
		}
	}
	if in.Confirm || core.IsConfirm(question) {
		sess.Confirmed = true
	}
	bare := assignBareValues(question, sess)

	input := &agentInput{ConvID: convId, UserID: userID, Token: tokenFromCtx(ctx)}
	gotNew := len(in.Slots) > 0 || len(filled) > 0 || in.Confirm || core.IsConfirm(question) || bare

	// 有 eino 断点：补槽/确认后用它原生 resume
	if sess.InterruptID != "" {
		if !gotNew {
			// 用户换了新话题，丢弃旧断点
			sess.InterruptID = ""
			sess.Pending = false
			sess.AwaitConfirm = false
			sess.PendingTools = nil
			sess.Missing = nil
			sess.Confirmed = false
			m.ctxmgr.Save(sess)
			if m.store != nil {
				m.store.delete(checkpointID(convId))
			}
		} else {
			data := map[string]any{}
			for k, v := range sess.Slots {
				data[k] = v
			}
			if sess.Confirmed {
				data["confirm"] = true
			}
			resp, intr, err := m.resumeGraph(ctx, input, sess.InterruptID, data)
			return m.finish(ctx, convId, question, sess, resp, intr, err)
		}
	}

	// 新任务：分层意图识别（模块→接口→参数）
	ir := m.intentAgent.Recognize(ctx, question, sess.Slots)
	if len(ir.Tools) == 0 && len(sess.PendingTools) > 0 {
		ir.Tools = revalidateTools(sess.PendingTools, sess.Slots, m.intentAgent)
		if len(ir.Tools) > 0 {
			ir.Intent = ir.Tools[0].Module
		}
	}
	sess.Question = question
	sess.Intent = ir.Intent
	sess.PendingTools = ir.Tools
	sess.Slots = mergeSlots(sess.Slots, ir.Slots)
	m.ctxmgr.Save(sess)

	resp, intr, err := m.invokeGraph(ctx, input)
	return m.finish(ctx, convId, question, sess, resp, intr, err)
}

// finish 统一处理 eino 中断（补槽/确认）与正常结果。
func (m *MainAgent) finish(ctx context.Context, convId, question string, sess *core.Session, resp *schema.Message, intr *interruptPayload, err error) Result {
	if err != nil {
		logx.Errorf("[MainAgent] 执行失败: %v", err)
		answer := m.general(ctx, convId)
		m.ctxmgr.AddMessage(convId, "assistant", answer)
		return Result{Answer: answer, Agent: "general", Intent: sess.Intent, Plan: sess.PendingTools}
	}

	if intr != nil {
		sess.InterruptID = intr.ID
		sess.Pending = true
		m.ctxmgr.Save(sess)
		switch p := intr.Info.(type) {
		case *core.SlotFill:
			m.ctxmgr.AddMessage(convId, "assistant", p.Message)
			return Result{Answer: p.Message, Agent: "slot_fill", Intent: sess.Intent, SlotFill: p, Plan: sess.PendingTools}
		case *Confirm:
			m.ctxmgr.AddMessage(convId, "assistant", p.Message)
			return Result{Answer: p.Message, Agent: "confirm", Intent: sess.Intent, NeedConfirm: true, Confirm: p, Plan: sess.PendingTools}
		default:
			msg := "需要补充信息后继续。"
			m.ctxmgr.AddMessage(convId, "assistant", msg)
			return Result{Answer: msg, Agent: "interrupt", Intent: sess.Intent, Plan: sess.PendingTools}
		}
	}

	found := len(sess.PendingTools) > 0
	intent := sess.Intent
	// 完成：清理断点状态
	sess.Pending = false
	sess.InterruptID = ""
	sess.AwaitConfirm = false
	sess.PendingTools = nil
	sess.Missing = nil
	sess.Confirmed = false
	m.ctxmgr.Save(sess)
	if m.store != nil {
		m.store.delete(checkpointID(convId))
	}

	answer := ""
	if resp != nil {
		answer = resp.Content
	}
	agent := "main_react"
	if strings.TrimSpace(answer) == "" {
		answer = m.general(ctx, convId)
		agent = "general"
	}
	m.ctxmgr.AddMessage(convId, "assistant", answer)
	if m.Persist != nil && answer != "" {
		m.Persist(convId, question, answer)
	}
	return Result{Answer: answer, Agent: agent, Intent: intent, Found: found}
}

func (m *MainAgent) runReactNode(ctx context.Context, question string, ir core.IntentResult) (*schema.Message, error) {
	if m.mainReact == nil {
		return nil, fmt.Errorf("主 ReAct Agent 未构建")
	}
	// 只给「相关技能名提示」，不把技能内容全部塞进提示词；真正内容由 SkillAgent 按需加载。
	var sys strings.Builder
	if m.skills != nil {
		matchText := question
		if ops := m.intentAgent.PlanSummaries(ir); len(ops) > 0 {
			matchText = question + "\n要执行的操作：" + strings.Join(ops, "；")
		}
		if matched := m.skills.MatchSkillsCtx(ctx, matchText); len(matched) > 0 {
			names := make([]string, 0, len(matched))
			for _, s := range matched {
				names = append(names, s.Name)
			}
			sys.WriteString("检测到可能相关的技能: " + strings.Join(names, ", ") +
				"。如确实需要，请调用 skill_agent 按需加载（不要把全部技能内容塞进上下文）。\n")
		}
	}
	if len(ir.Tools) > 0 {
		b, _ := json.Marshal(ir.Tools)
		sys.WriteString(fmt.Sprintf("系统预识别的可能工具计划（可参考，但请根据真实返回自适应调整）：%s\n", string(b)))
	}
	resp, err := m.mainReact.Generate(ctx, []*schema.Message{
		schema.UserMessage(sys.String() + "用户请求：" + question),
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// general 通用对话（ReAct 不可用时的兜底）
func (m *MainAgent) general(ctx context.Context, convId string) string {
	if m.chatModel == nil {
		return "我是天机学堂智能助手，可以帮你查课程、订单、学习进度、优惠券等。"
	}
	msgs := []*schema.Message{schema.SystemMessage(
		"你是天机学堂的AI助手“小天”，友好专业。可帮用户查询课程、订单、学习进度、考试题目、优惠券等；涉及下单/支付/短信等敏感操作需先确认。简洁中文回答。",
	)}
	for _, mm := range m.ctxmgr.Messages(convId, 8) {
		role, _ := mm["role"].(string)
		content, _ := mm["content"].(string)
		if content == "" {
			continue
		}
		if role == "assistant" {
			msgs = append(msgs, schema.AssistantMessage(content, nil))
		} else {
			msgs = append(msgs, schema.UserMessage(content))
		}
	}
	resp, err := m.chatModel.Generate(ctx, msgs)
	if err != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
		return fmt.Sprintf("暂时无法回答：%v", err)
	}
	return resp.Content
}

// ===== 子 Agent / 外部 MCP Agent 作为工具 =====

type moduleTool struct {
	module    string
	def       moduleagents.Definition
	agent     *react.Agent
	toolNames []string
}

func (t *moduleTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "module_" + t.module,
		Desc: fmt.Sprintf("调用 %s（%s）。把用户在该模块要做的事用自然语言作为 instruction 传入。该 Agent 可使用本模块全部接口：%s",
			t.def.Name, t.def.Description, strings.Join(t.toolNames, ", ")),
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"instruction": {Type: schema.String, Desc: "交给该模块子 Agent 的自然语言指令，包含已知参数", Required: true},
		}),
	}, nil
}

func (t *moduleTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	instruction := extractInstruction(argumentsInJSON)
	if instruction == "" {
		return "", fmt.Errorf("缺少 instruction")
	}
	resp, err := t.agent.Generate(ctx, []*schema.Message{schema.UserMessage(instruction)})
	if err != nil || resp == nil {
		return "", fmt.Errorf("模块 %s 执行失败: %w", t.module, err)
	}
	return resp.Content, nil
}

// externalMCPTool 专门使用外部 MCP 的子 Agent（懒加载当前可用的外部 MCP 工具）。
type externalMCPTool struct {
	mcp   *skill.MCPRegistry
	cm    model.ToolCallingChatModel
	mu    sync.Mutex
	agent *react.Agent
}

func (t *externalMCPTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	names := t.toolNames(ctx)
	desc := "调用外部 MCP 工具（来自 mcpmarket 等外部 MCP 服务器）。把要完成的事情作为 instruction 传入。"
	if len(names) > 0 {
		desc += "可用外部工具：" + strings.Join(names, ", ")
	} else {
		desc += "当前没有已连接的外部 MCP 工具。"
	}
	return &schema.ToolInfo{
		Name: "external_mcp_agent",
		Desc: desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"instruction": {Type: schema.String, Desc: "交给外部 MCP Agent 的指令", Required: true},
		}),
	}, nil
}

func (t *externalMCPTool) toolNames(ctx context.Context) []string {
	tools := t.mcp.EinoTools()
	names := make([]string, 0, len(tools))
	for _, tl := range tools {
		if info, err := tl.Info(ctx); err == nil {
			names = append(names, info.Name)
		}
	}
	return names
}

func (t *externalMCPTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	instruction := extractInstruction(argumentsInJSON)
	tools := t.mcp.EinoTools()
	if len(tools) == 0 {
		return "当前没有可用的外部 MCP 工具（检查 MCP 配置或服务器是否启动）。", nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cm == nil {
		return "", fmt.Errorf("外部 MCP Agent 未配置模型")
	}
	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: t.cm,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          8,
		MessageModifier:  react.NewPersonaModifier("你是外部 MCP 工具专家，只能使用提供的外部 MCP 工具完成任务，不要编造结果。"),
		GraphName:        "TianjiExternalMCPAgent",
	})
	if err != nil {
		return "", err
	}
	t.agent = agent
	resp, err := agent.Generate(ctx, []*schema.Message{schema.UserMessage(instruction)})
	if err != nil || resp == nil {
		return "", fmt.Errorf("外部 MCP 执行失败: %w", err)
	}
	return resp.Content, nil
}

// ===== 辅助函数 =====

func extractInstruction(argumentsInJSON string) string {
	args := map[string]any{}
	if argumentsInJSON != "" {
		_ = json.Unmarshal([]byte(argumentsInJSON), &args)
	}
	if s, ok := args["instruction"].(string); ok && strings.TrimSpace(s) != "" {
		return s
	}
	if s, ok := args["input"].(string); ok && strings.TrimSpace(s) != "" {
		return s
	}
	if len(args) > 0 {
		b, _ := json.Marshal(args)
		return string(b)
	}
	return ""
}

func buildSlotFill(ir core.IntentResult, reg *apitools.Registry) *core.SlotFill {
	var fills []core.ToolSlotFill
	for _, t := range ir.Tools {
		if len(t.Missing) == 0 {
			continue
		}
		summary := ""
		if reg != nil {
			if rt, ok := reg.Route(t.Tool); ok {
				summary = rt.Summary
			}
		}
		fills = append(fills, core.ToolSlotFill{
			Tool: t.Tool, Module: t.Module, Summary: summary,
			Fields: core.BuildSlotFields(t.Missing),
		})
	}
	if len(fills) == 0 {
		return nil
	}
	fill := &core.SlotFill{
		Tool:    fills[0].Tool,
		Module:  fills[0].Module,
		Summary: fills[0].Summary,
		Fields:  fills[0].Fields,
		Message: "还需要补充以下信息才能继续，请在弹窗中填写。",
	}
	if len(fills) > 1 {
		fill.Fills = fills
		fill.Message = "该任务涉及多个操作，还需要补充以下信息，请在弹窗中填写。"
	}
	return fill
}

func buildConfirm(ir core.IntentResult, reg *apitools.Registry, confirmed bool) *Confirm {
	if confirmed || reg == nil {
		return nil
	}
	for _, t := range ir.Tools {
		rt, ok := reg.Route(t.Tool)
		if !ok || rt.Risk != "danger" {
			continue
		}
		return &Confirm{
			Tool: t.Tool, Module: t.Module, Summary: rt.Summary,
			Message: fmt.Sprintf("「%s」（%s %s）属于敏感操作，请确认是否继续。", rt.Summary, rt.Method, rt.Path),
		}
	}
	return nil
}

func collectMissing(tools []core.ToolIntent) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tools {
		for _, m := range t.Missing {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

func mergeSlots(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if v != nil {
			out[k] = v
		}
	}
	return out
}

// assignBareValues 待补槽且只缺一个字段时，允许用户直接输入值（如直接回 "1"）。
func assignBareValues(question string, sess *core.Session) bool {
	if sess == nil || len(sess.Missing) != 1 {
		return false
	}
	q := strings.TrimSpace(question)
	if q == "" || strings.ContainsAny(q, "，。,.?？!！ ") {
		return false
	}
	key := sess.Missing[0]
	if sess.Slots == nil {
		sess.Slots = map[string]any{}
	}
	if _, exists := sess.Slots[key]; exists {
		return false
	}
	switch key {
	case "courseId", "orderId", "couponId", "roleId", "userId", "id", "status":
		var v int64
		if _, err := fmt.Sscanf(q, "%d", &v); err == nil {
			sess.Slots[key] = v
			return true
		}
		return false
	default:
		sess.Slots[key] = q
		return true
	}
}

func revalidateTools(pending []core.ToolIntent, slots map[string]any, ir *IntentSlotAgent) []core.ToolIntent {
	out := make([]core.ToolIntent, 0, len(pending))
	for _, t := range pending {
		params := map[string]any{}
		for k, v := range t.Params {
			params[k] = v
		}
		for k, v := range slots {
			params[k] = v
		}
		nt := core.ToolIntent{Module: t.Module, Tool: t.Tool, Params: params, Reason: t.Reason}
		nt.Missing = ir.MissingFor(nt.Tool, params)
		out = append(out, nt)
	}
	return out
}

func tokenFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value("token").(string); ok {
		return v
	}
	return ""
}

func isEmptyAny(v any) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s) == ""
	}
	return false
}
