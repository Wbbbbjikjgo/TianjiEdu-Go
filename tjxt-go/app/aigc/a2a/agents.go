package a2a

import (
	"context"
	"strings"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/moduleagents"
)

// Runtime aigc 工具运行时：每个后端模块一个 Agent，Agent 的工具 = 该模块全部 API 路由。
type Runtime struct {
	Registry *Registry
}

// BuildRuntime 依据后端 API 目录构建所有模块 Agent。
// 每个模块（course/trade/user/...）对应一个 Agent，其工具即该模块所有 HTTP 接口。
func BuildRuntime(exec *apitools.Executor, baseURL string) *Runtime {
	reg := NewRegistry()
	toolRegistry := apitools.NewRegistry(exec)
	url := func(name string) string { return strings.TrimRight(baseURL, "/") + "/a2a/agents/" + name }

	// 显式遍历每个模块 Agent 定义（CourseAgent/TradeAgent/...），工具 = 该模块全部 API。
	for _, def := range moduleagents.All() {
		routes := routesOf(toolRegistry, def.Key)
		if len(routes) == 0 {
			continue
		}
		a := NewAgent(def.Name, def.Description, "1.0.0")
		for _, rt := range routes {
			route := rt // 捕获当前路由
			spec := &ToolSpec{
				Name:        route.ToolName,
				Description: route.Summary,
				Tags:        []string{def.Key},
				Required:    requiredParams(route),
				Parameters:  paramSchema(route),
				Sensitive:   route.Risk == "danger",
				Risk:        route.Risk,
			}
			a.Register(spec, func(ctx context.Context, p map[string]any) (any, error) {
				return exec.Execute(ctx, route, p)
			})
		}
		reg.Register(def.Key, a, url(def.Key))
	}

	return &Runtime{Registry: reg}
}

func routesOf(reg *apitools.Registry, module string) []apitools.Route {
	var out []apitools.Route
	for _, rt := range reg.Routes() {
		if rt.Module == module {
			out = append(out, rt)
		}
	}
	return out
}

func requiredParams(rt apitools.Route) []string {
	var out []string
	for _, p := range rt.Params {
		if p.Required {
			out = append(out, p.Name)
		}
	}
	return out
}

func paramSchema(rt apitools.Route) map[string]any {
	out := make(map[string]any, len(rt.Params))
	for _, p := range rt.Params {
		item := map[string]any{"type": p.Type, "description": p.Desc}
		if p.Type == "array" {
			item["items"] = map[string]any{"type": "string"}
		}
		out[p.Name] = item
	}
	return out
}
