package apitools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Registry 管理全部 API 工具，并按模块分组（每个模块 => 一个子 Agent 的工具集）。
type Registry struct {
	exec     *Executor
	routes   []Route
	byModule map[string][]Route
	tools    map[string]*RouteTool
}

func NewRegistry(exec *Executor) *Registry {
	routes := Catalog()
	r := &Registry{
		exec:     exec,
		routes:   routes,
		byModule: GroupByModule(routes),
		tools:    make(map[string]*RouteTool, len(routes)),
	}
	for _, rt := range routes {
		r.tools[rt.ToolName] = &RouteTool{Route: rt, Executor: exec}
	}
	return r
}

// Modules 返回有工具的后端模块（排序后）。
func (r *Registry) Modules() []string {
	mods := make([]string, 0, len(r.byModule))
	for m, routes := range r.byModule {
		if len(routes) > 0 {
			mods = append(mods, m)
		}
	}
	sort.Strings(mods)
	return mods
}

// ModuleTools 返回某模块所有 API 工具。
func (r *Registry) ModuleTools(module string) []tool.BaseTool {
	routes := r.byModule[module]
	out := make([]tool.BaseTool, 0, len(routes))
	for _, rt := range routes {
		out = append(out, r.tools[rt.ToolName])
	}
	return out
}

// RoutesOfModule 返回某模块的全部路由。
func (r *Registry) RoutesOfModule(module string) []Route { return r.byModule[module] }

// Route 按工具名查路由。
func (r *Registry) Route(toolName string) (Route, bool) {
	t, ok := r.tools[toolName]
	if !ok {
		return Route{}, false
	}
	return t.Route, true
}

// Routes 返回全部路由（按模块分组后的稳定顺序）。
func (r *Registry) Routes() []Route { return r.routes }

// ModulesWithDesc 返回模块及职责说明。
func (r *Registry) ModulesWithDesc() []map[string]string {
	mods := r.Modules()
	out := make([]map[string]string, 0, len(mods))
	for _, m := range mods {
		out = append(out, map[string]string{
			"module": m,
			"desc":   ModuleDesc[m],
			"prefix": ModulePrefix[m],
			"count":  fmt.Sprintf("%d", len(r.byModule[m])),
		})
	}
	return out
}

// Descriptor 供前端展示的工具描述。
type Descriptor struct {
	Name    string `json:"name"`
	Module  string `json:"module"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
	Risk    string `json:"risk"`
}

func (r *Registry) Descriptors() []Descriptor {
	out := make([]Descriptor, 0, len(r.routes))
	for _, rt := range r.routes {
		out = append(out, Descriptor{
			Name: rt.ToolName, Module: rt.Module, Method: rt.Method,
			Path: rt.Path, Summary: rt.Summary, Risk: rt.Risk,
		})
	}
	return out
}

// ===== 通用函数式工具（图表、技能加载、外部 MCP 桥接等复用） =====

// FuncTool 用函数快速定义一个 eino InvokableTool。
type FuncTool struct {
	Name   string
	Desc   string
	Params map[string]*schema.ParameterInfo
	Run    func(ctx context.Context, args map[string]any) (any, error)
}

func (t *FuncTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	info := &schema.ToolInfo{Name: t.Name, Desc: t.Desc}
	if len(t.Params) > 0 {
		info.ParamsOneOf = schema.NewParamsOneOfByParams(t.Params)
	}
	return info, nil
}

func (t *FuncTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := map[string]any{}
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("参数解析失败: %w", err)
		}
	}
	res, err := t.Run(ctx, args)
	if err != nil {
		return "", err
	}
	switch v := res.(type) {
	case string:
		return v, nil
	default:
		b, _ := json.Marshal(v)
		return string(b), nil
	}
}

// ChartTool 生成图表（ECharts 配置 + QuickChart 图片链接），作为工具而非独立 Agent。
func ChartTool() *FuncTool {
	strArr := &schema.ParameterInfo{Type: schema.Array, ElemInfo: &schema.ParameterInfo{Type: schema.String}, Desc: "X 轴标签/分类"}
	numArr := &schema.ParameterInfo{Type: schema.Array, ElemInfo: &schema.ParameterInfo{Type: schema.Number}, Desc: "数值"}
	return &FuncTool{
		Name: "generate_chart",
		Desc: "根据标签和数值生成图表（bar/line/area/pie/doughnut），返回 ECharts 配置和图片链接。",
		Params: map[string]*schema.ParameterInfo{
			"chart_type": {Type: schema.String, Desc: "bar/line/area/pie/doughnut", Required: true},
			"title":      {Type: schema.String, Desc: "图表标题"},
			"labels":     strArr,
			"values":     numArr,
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			chartType := strings.ToLower(str(args["chart_type"]))
			switch chartType {
			case "bar", "line", "area", "pie", "doughnut":
			default:
				chartType = "bar"
			}
			labels := strList(args["labels"])
			values := numList(args["values"])
			if len(labels) == 0 || len(values) == 0 {
				return nil, fmt.Errorf("缺少图表数据(labels/values)")
			}
			title := str(args["title"])
			return map[string]any{
				"chartType": chartType, "title": title, "labels": labels, "values": values,
				"echarts":  buildECharts(chartType, title, labels, values),
				"imageUrl": buildQuickChartURL(chartType, title, labels, values),
			}, nil
		},
	}
}

func buildECharts(chartType, title string, labels []string, values []float64) map[string]any {
	base := map[string]any{"title": map[string]any{"text": title, "left": "center"}}
	if chartType == "pie" || chartType == "doughnut" {
		data := make([]map[string]any, 0, len(labels))
		for i, l := range labels {
			v := 0.0
			if i < len(values) {
				v = values[i]
			}
			data = append(data, map[string]any{"name": l, "value": v})
		}
		series := map[string]any{"type": "pie", "data": data, "radius": "65%"}
		if chartType == "doughnut" {
			series["radius"] = []string{"40%", "70%"}
		}
		base["series"] = []map[string]any{series}
		base["tooltip"] = map[string]any{"trigger": "item"}
		base["legend"] = map[string]any{"bottom": 0}
		return base
	}
	series := map[string]any{"type": "bar", "data": values}
	if chartType == "line" || chartType == "area" {
		series["type"] = "line"
		series["smooth"] = true
	}
	if chartType == "area" {
		series["areaStyle"] = map[string]any{}
	}
	base["tooltip"] = map[string]any{"trigger": "axis"}
	base["xAxis"] = map[string]any{"type": "category", "data": labels}
	base["yAxis"] = map[string]any{"type": "value"}
	base["series"] = []map[string]any{series}
	return base
}

func buildQuickChartURL(chartType, title string, labels []string, values []float64) string {
	t := chartType
	if t == "area" {
		t = "line"
	}
	cfg := map[string]any{
		"type":    t,
		"data":    map[string]any{"labels": labels, "datasets": []map[string]any{{"label": title, "data": values}}},
		"options": map[string]any{"plugins": map[string]any{"title": map[string]any{"display": title != "", "text": title}}},
	}
	raw, _ := json.Marshal(cfg)
	return "https://quickchart.io/chart?w=900&h=500&c=" + url.QueryEscape(string(raw))
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func strList(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, x := range t {
			out = append(out, fmt.Sprintf("%v", x))
		}
		return out
	case string:
		parts := strings.Split(t, ",")
		out := make([]string, 0, len(parts))
		for _, s := range parts {
			out = append(out, strings.TrimSpace(s))
		}
		return out
	}
	return nil
}

func numList(v any) []float64 {
	switch t := v.(type) {
	case []float64:
		return t
	case []any:
		out := make([]float64, 0, len(t))
		for _, x := range t {
			switch n := x.(type) {
			case float64:
				out = append(out, n)
			case int:
				out = append(out, float64(n))
			case int64:
				out = append(out, float64(n))
			}
		}
		return out
	}
	return nil
}
