package apitools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// RouteTool 把一个后端 API 路由实现为 eino 的 InvokableTool。
type RouteTool struct {
	Route    Route
	Executor *Executor
}

func (t *RouteTool) RouteInfo() Route { return t.Route }

// Info 返回工具元信息（名称、描述、参数 JSON Schema）。
func (t *RouteTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	params := make(map[string]*schema.ParameterInfo, len(t.Route.Params))
	for _, p := range t.Route.Params {
		pi := &schema.ParameterInfo{
			Type:     dataType(p.Type),
			Desc:     p.Desc,
			Required: p.Required,
		}
		if pi.Type == schema.Array {
			pi.ElemInfo = &schema.ParameterInfo{Type: schema.String}
		}
		params[p.Name] = pi
	}

	desc := fmt.Sprintf("[%s模块] %s。接口: %s %s", t.Route.Module, t.Route.Summary, t.Route.Method, t.Route.Path)
	if t.Route.Risk == "write" || t.Route.Risk == "danger" {
		desc += "（写操作，执行前需用户确认）"
	}
	return &schema.ToolInfo{
		Name:        t.Route.ToolName,
		Desc:        desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}, nil
}

// InvokableRun 执行工具：把模型给的 JSON 参数交给 HTTP/Mock 执行器。
func (t *RouteTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := map[string]any{}
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("参数解析失败: %w", err)
		}
	}
	if t.Route.Risk == "danger" {
		// 危险操作必须显式确认（参数 confirm 或编排层已通过 eino 确认门注入确认标记）
		if !truthy(args["confirm"]) && !ConfirmedFrom(ctx) {
			b, _ := json.Marshal(map[string]any{
				"__interrupt": "confirm",
				"message":     fmt.Sprintf("「%s」（%s %s）属于敏感操作，请确认是否继续。", t.Route.Summary, t.Route.Method, t.Route.Path),
				"tool":        t.Route.ToolName,
			})
			return string(b), nil
		}
		delete(args, "confirm")
	}
	// 自动补齐当前登录用户
	if id := IdentityFrom(ctx); id.UserID > 0 {
		if _, ok := args["userId"]; !ok {
			args["userId"] = id.UserID
		}
	}
	return t.Executor.Execute(ctx, t.Route, args)
}

func dataType(t string) schema.DataType {
	switch t {
	case "integer":
		return schema.Integer
	case "number":
		return schema.Number
	case "boolean":
		return schema.Boolean
	case "array":
		return schema.Array
	default:
		return schema.String
	}
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1" || t == "yes"
	case float64:
		return t != 0
	case int:
		return t != 0
	}
	return false
}
