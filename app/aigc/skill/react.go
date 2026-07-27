package skill

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReAct配置
const (
	MaxToolRetries  = 2 // 单个工具最大重试次数
	MaxToolAttempts = 3 // 最多尝试不同工具数量
)

// ReActStep ReAct循环中的一步
type ReActStep struct {
	Type    string `json:"type"`    // think / act / observe / retry / switch / finish
	Content string `json:"content"` // 描述
}

// ReActResult ReAct执行最终结果
type ReActResult struct {
	Success    bool          `json:"success"`
	ToolName   string        `json:"toolName"`
	Result     *ToolResult   `json:"result"`
	MCPResult  interface{}   `json:"mcpResult"`
	Steps      []ReActStep   `json:"steps"`
	Summary    string        `json:"summary"`
	Attempts   int           `json:"attempts"`
}

// EventCallback SSE事件回调
type EventCallback func(eventType string, data interface{})

// ReActExecutor ReAct循环执行器
// 子Agent用ReAct思想：思考→执行→观察→不对就换→失败就重试
type ReActExecutor struct {
	toolRegistry *ToolRegistry
	mcpRegistry  *MCPRegistry
	skillManager *Manager
}

// NewReActExecutor 创建ReAct执行器
func NewReActExecutor() *ReActExecutor {
	return &ReActExecutor{
		toolRegistry: GetToolRegistry(),
		mcpRegistry:  GetMCPRegistry(),
		skillManager: GetManager(),
	}
}

// Execute 执行ReAct循环
// question: 用户问题
// candidateTools: 候选内部工具列表（按优先级排序）
// sendEvent: SSE事件回调
func (e *ReActExecutor) Execute(ctx context.Context, question string, candidateTools []*InternalTool, sendEvent EventCallback) *ReActResult {
	result := &ReActResult{Steps: make([]ReActStep, 0)}

	// ===== Think: 分析可用方案 =====
	thinkMsg := fmt.Sprintf("子Agent思考: 分析问题「%s」，找到%d个候选工具", question, len(candidateTools))

	// 检查MCP工具
	mcpTools := e.mcpRegistry.FindTool(question)
	if len(mcpTools) > 0 {
		thinkMsg += fmt.Sprintf("，%d个MCP外部工具", len(mcpTools))
	}
	result.Steps = append(result.Steps, ReActStep{Type: "think", Content: thinkMsg})
	sendEvent("thinking", map[string]string{"step": "react_think", "content": thinkMsg})

	// ===== Act + Observe 循环 =====
	attempts := 0
	var lastErr error

	// 尝试内部工具
	for _, tool := range candidateTools {
		if attempts >= MaxToolAttempts {
			break
		}
		attempts++

		// Think: 选择当前工具
		selectMsg := fmt.Sprintf("子Agent决策: 尝试工具 [%s] - %s", tool.Name, tool.Description)
		result.Steps = append(result.Steps, ReActStep{Type: "think", Content: selectMsg})
		sendEvent("thinking", map[string]string{"step": "react_select", "content": selectMsg})

		// Act: 执行工具（带重试）
		toolResult, err := e.executeWithRetry(ctx, tool, question, sendEvent)
		if err != nil {
			// Observe: 执行失败
			lastErr = err
			observeMsg := fmt.Sprintf("子Agent观察: 工具[%s]执行失败(%v)，尝试下一个方案", tool.Name, err)
			result.Steps = append(result.Steps, ReActStep{Type: "switch", Content: observeMsg})
			sendEvent("thinking", map[string]string{"step": "react_switch", "content": observeMsg})
			continue
		}

		// Observe: 验证结果是否有效
		if e.isValidResult(toolResult) {
			// 成功！
			result.Success = true
			result.ToolName = tool.Name
			result.Result = toolResult
			result.Summary = toolResult.Summary
			result.Attempts = attempts

			finishMsg := fmt.Sprintf("子Agent确认: 工具[%s]返回有效结果(%d条数据)，任务完成", tool.Name, toolResult.Count)
			result.Steps = append(result.Steps, ReActStep{Type: "finish", Content: finishMsg})
			sendEvent("thinking", map[string]string{"step": "react_done", "content": finishMsg})
			return result
		}

		// 结果无效，换方案
		switchMsg := fmt.Sprintf("子Agent观察: 工具[%s]结果无效(空数据)，切换方案", tool.Name)
		result.Steps = append(result.Steps, ReActStep{Type: "switch", Content: switchMsg})
		sendEvent("thinking", map[string]string{"step": "react_switch", "content": switchMsg})
	}

	// 尝试MCP外部工具
	for _, mt := range mcpTools {
		if attempts >= MaxToolAttempts {
			break
		}
		attempts++

		selectMsg := fmt.Sprintf("子Agent决策: 尝试MCP工具 [%s:%s] - %s", mt.Server, mt.Name, mt.Description)
		result.Steps = append(result.Steps, ReActStep{Type: "think", Content: selectMsg})
		sendEvent("thinking", map[string]string{"step": "react_select", "content": selectMsg})

		// Act: 调用MCP工具（带重试）
		mcpResult, err := e.executeMCPWithRetry(ctx, mt, question, sendEvent)
		if err != nil {
			lastErr = err
			observeMsg := fmt.Sprintf("子Agent观察: MCP工具[%s]调用失败(%v)", mt.Name, err)
			result.Steps = append(result.Steps, ReActStep{Type: "switch", Content: observeMsg})
			sendEvent("thinking", map[string]string{"step": "react_switch", "content": observeMsg})
			continue
		}

		// 成功
		result.Success = true
		result.ToolName = mt.Name
		result.MCPResult = mcpResult
		result.Summary = fmt.Sprintf("MCP工具[%s]返回: %v", mt.Name, mcpResult)
		result.Attempts = attempts

		finishMsg := fmt.Sprintf("子Agent确认: MCP工具[%s]返回有效结果，任务完成", mt.Name)
		result.Steps = append(result.Steps, ReActStep{Type: "finish", Content: finishMsg})
		sendEvent("thinking", map[string]string{"step": "react_done", "content": finishMsg})
		return result
	}

	// 所有方案都失败
	result.Attempts = attempts
	if lastErr != nil {
		result.Summary = fmt.Sprintf("所有工具尝试失败(共%d次): %v", attempts, lastErr)
	} else {
		result.Summary = "未找到合适的工具处理此问题"
	}
	result.Steps = append(result.Steps, ReActStep{Type: "finish", Content: "子Agent: 所有方案已尝试完毕"})
	return result
}

// executeWithRetry 执行内部工具（失败重试）
func (e *ReActExecutor) executeWithRetry(ctx context.Context, tool *InternalTool, question string, sendEvent EventCallback) (*ToolResult, error) {
	var lastErr error

	for retry := 0; retry <= MaxToolRetries; retry++ {
		if retry > 0 {
			// 重试通知
			retryMsg := fmt.Sprintf("子Agent重试: 工具[%s]第%d次重试(最多%d次)", tool.Name, retry, MaxToolRetries)
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": retryMsg})
		}

		// 发送 tool_call 事件
		sendEvent("tool_call", map[string]interface{}{
			"tool":   tool.Name,
			"label":  fmt.Sprintf("调用 %s", tool.Description),
			"api":    tool.API,
			"params": map[string]string{"keyword": question},
			"retry":  retry,
		})

		// 执行
		result, err := e.toolRegistry.Execute(ctx, tool.Name, map[string]interface{}{
			"keyword": question,
			"userId":  "1",
		})

		if err != nil {
			lastErr = err
			logx.Infof("[ReAct] 工具%s执行失败(第%d次): %v", tool.Name, retry+1, err)

			sendEvent("tool_result", map[string]interface{}{
				"tool": tool.Name, "label": tool.Description,
				"render": "empty", "count": 0,
				"result": fmt.Sprintf("执行失败(第%d次): %v", retry+1, err),
			})
			continue
		}

		// 发送 tool_result 事件
		sendEvent("tool_result", map[string]interface{}{
			"tool": tool.Name, "label": result.Label,
			"render": result.Render, "count": result.Count, "result": result.Data,
		})

		return result, nil
	}

	return nil, fmt.Errorf("工具[%s]重试%d次后仍失败: %w", tool.Name, MaxToolRetries, lastErr)
}

// executeMCPWithRetry 执行MCP工具（失败重试）
func (e *ReActExecutor) executeMCPWithRetry(ctx context.Context, tool ToolDescription, question string, sendEvent EventCallback) (interface{}, error) {
	var lastErr error

	for retry := 0; retry <= MaxToolRetries; retry++ {
		if retry > 0 {
			retryMsg := fmt.Sprintf("子Agent重试: MCP工具[%s]第%d次重试", tool.Name, retry)
			sendEvent("thinking", map[string]string{"step": "react_retry", "content": retryMsg})
		}

		sendEvent("tool_call", map[string]interface{}{
			"tool":   tool.Name,
			"label":  fmt.Sprintf("MCP[%s]: %s", tool.Server, tool.Description),
			"api":    fmt.Sprintf("MCP://%s/%s", tool.Server, tool.Name),
			"params": map[string]string{"input": question},
			"retry":  retry,
		})

		result, err := e.mcpRegistry.CallTool(ctx, tool.Server, tool.Name, map[string]interface{}{"input": question})
		if err != nil {
			lastErr = err
			sendEvent("tool_result", map[string]interface{}{
				"tool": tool.Name, "label": tool.Description,
				"render": "empty", "count": 0,
				"result": fmt.Sprintf("MCP调用失败(第%d次): %v", retry+1, err),
			})
			continue
		}

		sendEvent("tool_result", map[string]interface{}{
			"tool": tool.Name, "label": tool.Description,
			"render": "json", "count": 1, "result": result,
		})

		return result, nil
	}

	return nil, fmt.Errorf("MCP工具[%s]重试%d次后仍失败: %w", tool.Name, MaxToolRetries, lastErr)
}

// isValidResult 验证工具结果是否有效
func (e *ReActExecutor) isValidResult(result *ToolResult) bool {
	if result == nil {
		return false
	}
	// 空结果视为无效（触发换方案）
	if result.Render == "empty" {
		return false
	}
	if result.Count == 0 && result.Summary == "" {
		return false
	}
	// 检查summary是否包含"未找到"等无效标志
	if strings.Contains(result.Summary, "未找到") || strings.Contains(result.Summary, "暂无") {
		return false
	}
	return true
}
