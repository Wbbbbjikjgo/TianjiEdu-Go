package apitools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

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

// ===== 技能沙箱工具：脚本执行 + 文件增删改查 =====
//
// 技能目录里除了 SKILL.md，还可能有 scripts/、assets/、references/ 等文件。
// 只把 SKILL.md 内容塞给模型是不够的：模型还需要真正「运行脚本」「读写文件」。
// 这里以技能根目录为沙箱，提供受路径约束的一组工具，随主 Agent 一起注册
// （在 MainAgent.build 中通过 tools = append(tools, m.extra...) 加入）。

// SkillSandboxTools 返回绑定到技能根目录的脚本/文件工具集。
func SkillSandboxTools(baseDir string) []tool.BaseTool {
	if strings.TrimSpace(baseDir) == "" {
		baseDir = "app/aigc/skills"
	}
	sb, _ := newSkillSandbox(baseDir)
	if sb == nil {
		return nil
	}
	return []tool.BaseTool{
		sb.listTool(),
		sb.readTool(),
		sb.writeTool(),
		sb.deleteTool(),
		sb.mkdirTool(),
		sb.runScriptTool(),
	}
}

type skillSandbox struct {
	root string
}

func newSkillSandbox(baseDir string) (*skillSandbox, error) {
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	return &skillSandbox{root: filepath.Clean(abs)}, nil
}

// resolve 把相对路径解析到沙箱内，越界直接拒绝（防止 ../ 或绝对路径逃逸）。
func (s *skillSandbox) resolve(rel string) (string, error) {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", fmt.Errorf("路径不能为空")
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("只允许技能目录内的相对路径")
	}
	full := filepath.Clean(filepath.Join(s.root, filepath.FromSlash(rel)))
	rootWithSep := s.root + string(os.PathSeparator)
	if full != s.root && !strings.HasPrefix(full, rootWithSep) {
		return "", fmt.Errorf("路径越界: %s", rel)
	}
	return full, nil
}

func (s *skillSandbox) listTool() *FuncTool {
	return &FuncTool{
		Name: "skill_list_files",
		Desc: "列出技能目录内的文件。path 缺省为技能根目录；只返回相对路径，便于后续 read/write/run_skill_script。",
		Params: map[string]*schema.ParameterInfo{
			"path": {Type: schema.String, Desc: "技能目录内的相对路径，缺省为根目录"},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			if rel == "" {
				rel = "."
			}
			dir, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]any, 0, len(entries))
			for _, e := range entries {
				info, _ := e.Info()
				item := map[string]any{"name": e.Name(), "dir": e.IsDir()}
				if info != nil {
					item["size"] = info.Size()
					item["modified"] = info.ModTime().Format(time.RFC3339)
				}
				out = append(out, item)
			}
			return map[string]any{"path": rel, "total": len(out), "files": out}, nil
		},
	}
}

func (s *skillSandbox) readTool() *FuncTool {
	return &FuncTool{
		Name: "skill_read_file",
		Desc: "读取技能目录内的文本文件内容（脚本、说明、配置等）。",
		Params: map[string]*schema.ParameterInfo{
			"path": {Type: schema.String, Desc: "技能目录内的相对文件路径", Required: true},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			full, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			data, err := os.ReadFile(full)
			if err != nil {
				return nil, err
			}
			return map[string]any{"path": rel, "size": len(data), "content": string(data)}, nil
		},
	}
}

func (s *skillSandbox) writeTool() *FuncTool {
	return &FuncTool{
		Name: "skill_write_file",
		Desc: "在技能目录内创建/覆盖/追加文本文件（可用于生成脚本或写入中间结果）。",
		Params: map[string]*schema.ParameterInfo{
			"path":    {Type: schema.String, Desc: "技能目录内的相对文件路径", Required: true},
			"content": {Type: schema.String, Desc: "写入的文本内容", Required: true},
			"append":  {Type: schema.Boolean, Desc: "true=追加，false/缺省=覆盖"},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			content, _ := args["content"].(string)
			appendMode := false
			if b, ok := args["append"].(bool); ok {
				appendMode = b
			}
			full, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				return nil, err
			}
			flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
			if appendMode {
				flag = os.O_CREATE | os.O_WRONLY | os.O_APPEND
			}
			f, err := os.OpenFile(full, flag, 0o644)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			n, err := f.WriteString(content)
			if err != nil {
				return nil, err
			}
			return map[string]any{"path": rel, "bytesWritten": n, "append": appendMode}, nil
		},
	}
}

func (s *skillSandbox) deleteTool() *FuncTool {
	return &FuncTool{
		Name: "skill_delete_file",
		Desc: "删除技能目录内的文件（危险操作，目录不会被递归删除）。",
		Params: map[string]*schema.ParameterInfo{
			"path": {Type: schema.String, Desc: "技能目录内的相对文件路径", Required: true},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			full, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			info, err := os.Stat(full)
			if err != nil {
				return nil, err
			}
			if info.IsDir() {
				return nil, fmt.Errorf("不能删除目录: %s", rel)
			}
			if err := os.Remove(full); err != nil {
				return nil, err
			}
			return map[string]any{"path": rel, "deleted": true}, nil
		},
	}
}

func (s *skillSandbox) mkdirTool() *FuncTool {
	return &FuncTool{
		Name: "skill_make_dir",
		Desc: "在技能目录内创建目录。",
		Params: map[string]*schema.ParameterInfo{
			"path": {Type: schema.String, Desc: "技能目录内的相对目录路径", Required: true},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			full, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			if err := os.MkdirAll(full, 0o755); err != nil {
				return nil, err
			}
			return map[string]any{"path": rel, "created": true}, nil
		},
	}
}

func (s *skillSandbox) runScriptTool() *FuncTool {
	return &FuncTool{
		Name: "run_skill_script",
		Desc: "执行技能目录内的脚本（.sh/.ps1/.bat/.cmd/.py/.js/.go 自动选择解释器，其他按可执行文件运行），返回 stdout/stderr 与退出码。工作目录为脚本所在目录。",
		Params: map[string]*schema.ParameterInfo{
			"path":    {Type: schema.String, Desc: "技能目录内的脚本相对路径，如 scripts/setup-opencli.sh", Required: true},
			"args":    {Type: schema.Array, Desc: "命令行参数列表", ElemInfo: &schema.ParameterInfo{Type: schema.String}},
			"timeout": {Type: schema.Integer, Desc: "超时秒数，默认 60，最大 300"},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			rel, _ := args["path"].(string)
			full, err := s.resolve(rel)
			if err != nil {
				return nil, err
			}
			if info, err := os.Stat(full); err != nil || info.IsDir() {
				return nil, fmt.Errorf("脚本不存在: %s", rel)
			}
			var cmdArgs []string
			if raw, ok := args["args"]; ok {
				cmdArgs = strList(raw)
			}
			timeout := 60
			if n, ok := toInt(args["timeout"]); ok && n > 0 {
				timeout = n
			}
			if timeout > 300 {
				timeout = 300
			}
			runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
			defer cancel()

			name, argv := scriptCommand(full, cmdArgs)
			cmd := exec.CommandContext(runCtx, name, argv...)
			cmd.Dir = filepath.Dir(full)
			out, err := cmd.CombinedOutput()
			exitCode := 0
			if err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					exitCode = ee.ExitCode()
				} else {
					exitCode = -1
				}
			}
			res := map[string]any{
				"path":     rel,
				"command":  append([]string{name}, argv...),
				"output":   string(out),
				"exitCode": exitCode,
				"success":  err == nil,
			}
			if runCtx.Err() == context.DeadlineExceeded {
				res["timeout"] = true
				res["success"] = false
			}
			return res, nil
		},
	}
}

// scriptCommand 根据扩展名选择解释器。
func scriptCommand(path string, args []string) (string, []string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".sh":
		return "bash", append([]string{path}, args...)
	case ".ps1":
		return "powershell", append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", path}, args...)
	case ".bat", ".cmd":
		return "cmd", append([]string{"/C", path}, args...)
	case ".py":
		return "python", append([]string{path}, args...)
	case ".js", ".mjs", ".cjs":
		return "node", append([]string{path}, args...)
	case ".go":
		return "go", append([]string{"run", path}, args...)
	default:
		return path, args
	}
}

func toInt(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int64:
		return int(t), true
	case float64:
		return int(t), true
	case json.Number:
		n, err := t.Int64()
		return int(n), err == nil
	}
	return 0, false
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
