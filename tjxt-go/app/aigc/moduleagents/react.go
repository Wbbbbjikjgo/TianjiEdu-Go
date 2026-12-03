package moduleagents

import (
	"context"
	"fmt"
	"strings"

	"tjxt/app/aigc/apitools"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
)

// BuildReact 用「该模块全部 API 工具 + 该模块自己的提示词」构建一个 eino ReAct Agent。
//
// 这是模块 Agent 的唯一实现：orchestrator 的模块子 Agent 和 A2A HTTP Agent 都复用它，
// 不再经过 a2a.ToolSpec → MCP Server → InProcessClient 的多层包装。
func BuildReact(ctx context.Context, def Definition, reg *apitools.Registry, cm model.ToolCallingChatModel) (*react.Agent, error) {
	tools := reg.ModuleTools(def.Key)

	persona := def.Prompt +
		"\n\n本模块可用工具清单（选择工具时必须使用下列「工具全称」，禁止自造或使用简称）:\n" +
		ToolCatalog(reg, def.Key) + `
通用约束：
- 你必须调用提供给你的工具获取真实数据，禁止编造。
- 根据每一次工具的真实返回决定下一步，不要一次性盲调所有接口。
- 写操作（下单/退款/发短信等）属于敏感操作，执行前必须让用户确认。
- 参数不足时明确说明缺哪些字段，不要编造。用简洁中文总结。`

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cm,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          10,
		MessageModifier:  react.NewPersonaModifier(persona),
		GraphName:        "Tianji" + def.Name,
	})
	if err != nil {
		return nil, err
	}
	return agent, nil
}

// ToolCatalog 从路由目录生成某模块「全部工具全名 + 方法路径 + 说明 + 必填参数」清单。
func ToolCatalog(reg *apitools.Registry, module string) string {
	var sb strings.Builder
	for _, rt := range reg.RoutesOfModule(module) {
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
