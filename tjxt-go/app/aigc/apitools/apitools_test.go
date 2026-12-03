package apitools

import (
	"context"
	"strings"
	"testing"
)

func TestCatalogCoversAllModules(t *testing.T) {
	routes := Catalog()
	if len(routes) < 100 {
		t.Fatalf("expected all backend routes (>100), got %d", len(routes))
	}
	reg := NewRegistry(NewExecutor("", true))
	for _, m := range []string{"auth", "user", "course", "search", "message", "trade", "learning", "remark", "media", "exam", "pay", "promotion", "data"} {
		if len(reg.ModuleTools(m)) == 0 {
			t.Errorf("module %s has no API tools", m)
		}
	}
	// 工具名唯一
	seen := map[string]bool{}
	for _, rt := range routes {
		if seen[rt.ToolName] {
			t.Errorf("duplicate tool name: %s", rt.ToolName)
		}
		seen[rt.ToolName] = true
	}
}

func TestMockExecute(t *testing.T) {
	exec := NewExecutor("", true)
	reg := NewRegistry(exec)
	rt, ok := reg.Route("course_GET_courses_page")
	if !ok {
		t.Fatal("course page tool not found")
	}
	out, err := exec.Execute(context.Background(), rt, map[string]any{"pageNo": 1})
	if err != nil {
		t.Fatalf("mock exec: %v", err)
	}
	if !strings.Contains(out, "Go 微服务实战") {
		t.Fatalf("unexpected mock result: %s", out)
	}
}

func TestRouteToolSchemaAndConfirm(t *testing.T) {
	exec := NewExecutor("", true)
	reg := NewRegistry(exec)
	page, _ := reg.Route("course_GET_courses_page")
	tool := &RouteTool{Route: page, Executor: exec}
	info, err := tool.Info(context.Background())
	if err != nil || info.Name != "course_GET_courses_page" || info.ParamsOneOf == nil {
		t.Fatalf("bad tool info: %+v err=%v", info, err)
	}

	// 危险操作未确认 → 返回 __interrupt: confirm
	place, _ := reg.Route("trade_POST_orders_placeOrder")
	danger := &RouteTool{Route: place, Executor: exec}
	res, err := danger.InvokableRun(context.Background(), `{"courseId":1}`)
	if err != nil {
		t.Fatalf("danger run: %v", err)
	}
	if !strings.Contains(res, "__interrupt") || !strings.Contains(res, "confirm") {
		t.Fatalf("expected confirm interrupt, got %s", res)
	}
	// 确认后可执行（mock）
	res, err = danger.InvokableRun(context.Background(), `{"courseId":1,"confirm":true}`)
	if err != nil || !strings.Contains(res, "mock") {
		t.Fatalf("confirmed run: %v %s", err, res)
	}
}

func TestChartTool(t *testing.T) {
	tl := ChartTool()
	res, err := tl.InvokableRun(context.Background(), `{"chart_type":"bar","title":"销量","labels":["A","B"],"values":[1,2]}`)
	if err != nil {
		t.Fatalf("chart: %v", err)
	}
	if !strings.Contains(res, "imageUrl") || !strings.Contains(res, "echarts") {
		t.Fatalf("unexpected chart: %s", res)
	}
}
