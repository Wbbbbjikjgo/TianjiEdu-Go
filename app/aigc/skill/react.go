package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/zeromicro/go-zero/core/logx"
)

// ReAct配置
const (
	MaxToolRetries = 2 // 单个工具最大重试次数
	MaxPlanSteps   = 4 // 计划最多步骤数
)

// EventCallback SSE事件回调
type EventCallback func(eventType string, data interface{})

// PlanStep 子Agent生成的计划步骤
type PlanStep struct {
	Step     int                    `json:"step"`     // 步骤序号
	Action   string                 `json:"action"`   // 动作: call_tool / call_mcp / read_skill / respond
	Target   string                 `json:"target"`   // 目标: 工具名/skill名/mcp工具名
	Params   map[string]interface{} `json:"params"`   // 工具调用参数（LLM根据inputSchema生成）
	Reason   string                 `json:"reason"`   // 为什么这么做
	Status   string                 `json:"status"`   // pending / running / done / failed
	Result   string                 `json:"result"`   // 执行结果摘要
}

// ReActResult ReAct执行最终结果
type ReActResult struct {
	Success  bool       `json:"success"`
	Plan     []PlanStep `json:"plan"`
	Context  string     `json:"context"` // 所有工具结果汇总（给LLM生成回答）
	Attempts int        `json:"attempts"`
}

// ReActExecutor ReAct循环执行器
// 子Agent: 思考→决策→加载→计划→执行→观察→调整
type ReActExecutor struct {
	toolRegistry *ToolRegistry
	mcpRegistry  *MCPRegistry
	skillManager *Manager
	chatModel    model.ToolCallingChatModel
}

// NewReActExecutor 创建ReAct执行器
func NewReActExecutor(chatModel model.ToolCallingChatModel) *ReActExecutor {
	return &ReActExecutor{
		toolRegistry: GetToolRegistry(),
		mcpRegistry:  GetMCPRegistry(),
		skillManager: GetManager(),
		chatModel:    chatModel,
	}
}

// Execute 执行ReAct循环（LLM自主决策）
func (e *ReActExecutor) Execute(ctx context.Context, question string, sendEvent EventCallback) *ReActResult {
	result := &ReActResult{Plan: make([]PlanStep, 0)}

	// ===== 第1步：子Agent思考 - 只看名称列表，决定需要什么 =====
	sendEvent("thinking", map[string]string{"step": "react_think", "content": "子Agent: 分析任务，决策需要加载什么..."})

	// 构建可用能力摘要（只给名称+描述，不给全部内容）
	capabilitySummary := e.buildCapabilitySummary()

	// 让LLM决策: 需要什么skill + 什么tool + 执行计划
	plan, err := e.llmPlan(ctx, question, capabilitySummary)
	if err != nil {
		logx.Infof("[ReAct] LLM规划失败: %v, 回退到关键词匹配", err)
		// 回退: 用关键词匹配工具
		return e.fallbackExecute(ctx, question, sendEvent)
	}

	// 广播计划给前端
	for i, step := range plan {
		sendEvent("thinking", map[string]string{
			"step":    fmt.Sprintf("plan_%d", i+1),
			"content": fmt.Sprintf("计划%d: [%s] %s (%s)", step.Step, step.Action, step.Target, step.Reason),
		})
	}

	// ===== 第2步：按计划逐步执行 =====
	var toolContext strings.Builder

	for i := range plan {
		step := &plan[i]
		step.Status = "running"

		switch step.Action {
		case "read_skill":
			// 按需加载Skill（不是全部加载，只加载决策的那个）
			sendEvent("thinking", map[string]string{"step": "react_load", "content": fmt.Sprintf("子Agent: 加载Skill[%s]...", step.Target)})
			if s, ok := e.skillManager.Get(step.Target); ok {
				toolContext.WriteString(fmt.Sprintf("【Skill指导: %s】\n%s\n\n", s.Name, s.Content))
				step.Status = "done"
				step.Result = "Skill加载成功"
			} else {
				step.Status = "failed"
				step.Result = "Skill不存在"
			}

		case "call_tool":
			// 执行内部工具（带重试）
			toolResult, err := e.executeToolWithRetry(ctx, step.Target, question, sendEvent)
			if err != nil {
				step.Status = "failed"
				step.Result = err.Error()
			} else {
				step.Status = "done"
				step.Result = toolResult.Summary
				toolContext.WriteString(toolResult.Summary + "\n")
			}

		case "call_mcp":
			// 执行MCP工具（带重试，使用LLM生成的参数）
			mcpResult, err := e.executeMCPWithRetry(ctx, step.Target, step.Params, sendEvent)
			if err != nil {
				step.Status = "failed"
				step.Result = err.Error()
			} else {
				step.Status = "done"
				step.Result = fmt.Sprintf("%v", mcpResult)
				toolContext.WriteString(fmt.Sprintf("MCP[%s]结果: %v\n", step.Target, mcpResult))
			}

		case "respond":
			// 直接回答（不需要工具）
			step.Status = "done"
			step.Result = "直接基于知识回答"
		}

		result.Attempts++
	}

	result.Plan = plan
	result.Context = toolContext.String()
	result.Success = true
	return result
}

// buildCapabilitySummary 构建可用能力摘要（只给LLM看名称+描述，不给全部内容）
func (e *ReActExecutor) buildCapabilitySummary() string {
	var sb strings.Builder

	// Skill列表（只有名称+描述）
	skills := e.skillManager.List()
	if len(skills) > 0 {
		sb.WriteString("可用Skill(指令文档):\n")
		for _, s := range skills {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", s.Name, s.Description))
		}
	} else {
		sb.WriteString("可用Skill: 无\n")
	}

	// 内部工具列表
	tools := e.toolRegistry.ListTools()
	if len(tools) > 0 {
		sb.WriteString("可用Tool(内部接口):\n")
		for _, t := range tools {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", t.Name, t.Description))
		}
	}

	// MCP工具列表（明确告知是否有，包含inputSchema让LLM知道参数结构）
	mcpTools := e.mcpRegistry.GetAllTools()
	if len(mcpTools) > 0 {
		sb.WriteString("可用MCP(外部工具):\n")
		for _, t := range mcpTools {
			sb.WriteString(fmt.Sprintf("- %s:%s: %s\n", t.Server, t.Name, t.Description))
			if t.InputSchema != nil {
				schemaJSON, _ := json.Marshal(t.InputSchema)
				sb.WriteString(fmt.Sprintf("  inputSchema: %s\n", string(schemaJSON)))
			}
		}
	} else {
		sb.WriteString("可用MCP: 无（没有连接任何外部MCP服务器，不要编造MCP工具）\n")
	}

	return sb.String()
}

// llmPlan 让LLM决策并生成执行计划
func (e *ReActExecutor) llmPlan(ctx context.Context, question, capabilities string) ([]PlanStep, error) {
	planPrompt := fmt.Sprintf(`你是一个任务规划器。根据用户问题，决定需要加载什么Skill、调用什么Tool来完成。

以下是当前系统中实际可用的能力（只能使用这些，绝对不能编造不存在的工具）:
%s

用户问题: %s

请返回JSON格式的执行计划（最多%d步），格式:
[{"step":1,"action":"read_skill/call_tool/call_mcp/respond","target":"名称","params":{},"reason":"原因"}]

严格规则:
- 只能使用上面列出的工具，绝对不能编造不存在的工具名
- 如果没有合适的工具能完成任务，直接用action=respond回答
- 只选择真正需要的，不要全部加载
- 如果需要Skill指导，action=read_skill，target=skill名称
- 如果需要查数据，action=call_tool，target=工具名
- 如果有MCP工具且需要外部服务，action=call_mcp，target=服务器:工具名
- 对于call_mcp，必须根据工具的inputSchema在params中提供正确的参数（不要只传input）
- 如果不需要任何工具就能回答，action=respond，target=direct
- 只返回JSON数组，不要其他文字`, capabilities, question, MaxPlanSteps)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个JSON计划生成器，只输出JSON数组。"),
		schema.UserMessage(planPrompt),
	}

	resp, err := e.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	// 解析JSON计划
	content := resp.Content
	// 提取JSON部分
	start := strings.Index(content, "[")
	end := strings.LastIndex(content, "]")
	if start < 0 || end < 0 || end <= start {
		return nil, fmt.Errorf("LLM未返回有效JSON")
	}
	jsonStr := content[start : end+1]

	var plan []PlanStep
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return nil, fmt.Errorf("解析计划失败: %w", err)
	}

	// 验证计划: 过滤掉不存在的工具（防止LLM幻觉）
	validPlan := make([]PlanStep, 0, len(plan))
	for _, step := range plan {
		switch step.Action {
		case "read_skill":
			if _, ok := e.skillManager.Get(step.Target); !ok {
				logx.Infof("[ReAct] 跳过不存在的Skill: %s", step.Target)
				continue
			}
		case "call_tool":
			if _, ok := e.toolRegistry.GetTool(step.Target); !ok {
				logx.Infof("[ReAct] 跳过不存在的Tool: %s", step.Target)
				continue
			}
		case "call_mcp":
			// target格式: "server:tool"
			parts := strings.SplitN(step.Target, ":", 2)
			if len(parts) != 2 || !e.mcpRegistry.HasServer(parts[0]) {
				logx.Infof("[ReAct] 跳过不存在的MCP: %s", step.Target)
				continue
			}
		}
		validPlan = append(validPlan, step)
	}

	// 如果所有步骤都被过滤了，回退为直接回答
	if len(validPlan) == 0 {
		validPlan = []PlanStep{{Step: 1, Action: "respond", Target: "direct", Reason: "无可用工具"}}
	}

	// 初始化状态
	for i := range validPlan {
		validPlan[i].Step = i + 1
		validPlan[i].Status = "pending"
	}

	logx.Infof("[ReAct] LLM生成计划: %d步(验证后%d步)", len(plan), len(validPlan))
	return validPlan, nil
}

// executeToolWithRetry 执行内部工具（失败重试）
func (e *ReActExecutor) executeToolWithRetry(ctx context.Context, toolName, question string, sendEvent EventCallback) (*ToolResult, error) {
	tool, ok := e.toolRegistry.GetTool(toolName)
	if !ok {
		return nil, fmt.Errorf("工具不存在: %s", toolName)
	}

	var lastErr error
	for retry := 0; retry <= MaxToolRetries; retry++ {
		if retry > 0 {
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": fmt.Sprintf("子Agent: 工具[%s]第%d次重试", toolName, retry)})
		}

		sendEvent("tool_call", map[string]interface{}{
			"tool": tool.Name, "label": tool.Description,
			"api": tool.API, "params": map[string]string{"keyword": question}, "retry": retry,
		})

		result, err := e.toolRegistry.Execute(ctx, toolName, map[string]interface{}{"keyword": question, "userId": "1"})
		if err != nil {
			lastErr = err
			sendEvent("tool_result", map[string]interface{}{
				"tool": toolName, "label": tool.Description,
				"render": "empty", "count": 0, "result": fmt.Sprintf("失败(第%d次): %v", retry+1, err),
			})
			continue
		}

		sendEvent("tool_result", map[string]interface{}{
			"tool": toolName, "label": result.Label,
			"render": result.Render, "count": result.Count, "result": result.Data,
		})
		return result, nil
	}
	return nil, fmt.Errorf("工具[%s]重试%d次后仍失败: %w", toolName, MaxToolRetries, lastErr)
}

// executeMCPWithRetry 执行MCP工具（失败重试，使用LLM生成的参数）
func (e *ReActExecutor) executeMCPWithRetry(ctx context.Context, target string, params map[string]interface{}, sendEvent EventCallback) (interface{}, error) {
	// target格式: "server:toolName"
	parts := strings.SplitN(target, ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("MCP目标格式错误: %s (应为 server:tool)", target)
	}
	serverName, toolName := parts[0], parts[1]

	// 如果没有提供参数，回退到默认
	if params == nil {
		params = map[string]interface{}{}
	}

	var lastErr error
	for retry := 0; retry <= MaxToolRetries; retry++ {
		if retry > 0 {
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": fmt.Sprintf("子Agent: MCP[%s]第%d次重试", target, retry)})
		}

		sendEvent("tool_call", map[string]interface{}{
			"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
			"api": fmt.Sprintf("MCP://%s", target), "params": params, "retry": retry,
		})

		result, err := e.mcpRegistry.CallTool(ctx, serverName, toolName, params)
		if err != nil {
			lastErr = err
			sendEvent("tool_result", map[string]interface{}{
				"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
				"render": "empty", "count": 0, "result": fmt.Sprintf("MCP失败(第%d次): %v", retry+1, err),
			})
			continue
		}

		sendEvent("tool_result", map[string]interface{}{
			"tool": toolName, "label": fmt.Sprintf("MCP[%s]", serverName),
			"render": "json", "count": 1, "result": result,
		})
		return result, nil
	}
	return nil, fmt.Errorf("MCP[%s]重试%d次后仍失败: %w", target, MaxToolRetries, lastErr)
}

// fallbackExecute 回退方案：关键词匹配工具执行
func (e *ReActExecutor) fallbackExecute(ctx context.Context, question string, sendEvent EventCallback) *ReActResult {
	result := &ReActResult{Plan: make([]PlanStep, 0)}
	matched := e.toolRegistry.MatchTools(question)
	if len(matched) == 0 {
		result.Context = ""
		return result
	}

	// 只执行第一个匹配的工具
	tool := matched[0]
	toolResult, err := e.executeToolWithRetry(ctx, tool.Name, question, sendEvent)
	if err != nil {
		result.Context = fmt.Sprintf("工具执行失败: %v", err)
		return result
	}

	result.Success = true
	result.Context = toolResult.Summary
	result.Plan = append(result.Plan, PlanStep{
		Step: 1, Action: "call_tool", Target: tool.Name,
		Reason: "关键词匹配", Status: "done", Result: toolResult.Summary,
	})
	return result
}
