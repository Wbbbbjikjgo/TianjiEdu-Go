package mcp_servers

import (
	"context"
	"fmt"

	"tjxt/app/aigc/a2a"
)

// BuildModuleServers 把 a2a.Runtime 的每个模块 Agent 的内置工具，构建成一个 MCP Server。
// Agent 通过 MCP 协议（tools/list、tools/call）获取并调用这些工具。
func BuildModuleServers(rt *a2a.Runtime) map[string]*Server {
	out := make(map[string]*Server)
	for _, name := range rt.Registry.Names() {
		agent, ok := rt.Registry.Get(name)
		if !ok {
			continue
		}
		specs := agent.Specs()
		tools := make([]*Tool, 0, len(specs))
		for skillName, spec := range specs {
			sk := skillName
			schema := map[string]any{
				"type":       "object",
				"properties": spec.Parameters,
				"required":   spec.Required,
			}
			tools = append(tools, &Tool{
				Desc: ToolDesc{
					Name: sk, Description: spec.Description, InputSchema: schema,
					Sensitive: spec.Sensitive, Risk: spec.Risk,
				},
				Handler: func(ctx context.Context, args map[string]any) (any, error) {
					confirm := false
					if v, ok := args["confirm"].(bool); ok {
						confirm = v
					}
					params := make(map[string]any, len(args))
					for k, v := range args {
						if k != "confirm" {
							params[k] = v
						}
					}
					// 当前登录用户自动注入（模型未显式给出 userId 时），避免跨 A2A 边界丢失身份
					if uid := UserIDFrom(ctx); uid > 0 && isEmptyUserID(params["userId"]) {
						params["userId"] = uid
					}
					res := agent.HandleTask(ctx, a2a.Task{Skill: sk, Parameters: params, Confirm: confirm})
					if res.NeedConfirm {
						return map[string]any{"__interrupt": "confirm", "message": res.Message}, nil
					}
					if len(res.MissingSlots) > 0 {
						return map[string]any{
							"__interrupt": "supplement", "message": res.Message, "missing": res.MissingSlots,
						}, nil
					}
					if !res.Success {
						if res.Message != "" {
							return nil, fmt.Errorf("%s", res.Message)
						}
						return nil, fmt.Errorf("%s", res.Error)
					}
					return res.Data, nil
				},
			})
		}
		out[name] = NewServer(name, agent.Description(), tools)
	}
	return out
}

func isEmptyUserID(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case int:
		return t <= 0
	case int64:
		return t <= 0
	case float64:
		return t <= 0
	case string:
		return t == "" || t == "0"
	}
	return false
}
