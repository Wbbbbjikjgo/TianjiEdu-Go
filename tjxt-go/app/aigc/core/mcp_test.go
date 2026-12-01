package core

import (
	"context"
	"testing"

	"tjxt/app/aigc/a2a"
	mcp "tjxt/app/aigc/mcp_servers"
)

func buildDemoClient(t *testing.T) *InProcessMCPClient {
	t.Helper()
	reg := a2a.NewRegistry()
	ag := a2a.NewAgent("DemoAgent", "demo", "1.0.0")
	ag.Register(&a2a.ToolSpec{
		Name:       "get_user",
		Required:   []string{"userId"},
		Parameters: map[string]any{"userId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"uid": p["userId"]}, nil
	})
	ag.Register(&a2a.ToolSpec{
		Name:      "delete_everything",
		Sensitive: true,
		Risk:      "danger",
	}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"deleted": true}, nil
	})
	reg.Register("demo", ag, "http://demo")

	servers := mcp.BuildModuleServers(&a2a.Runtime{Registry: reg})
	srv, ok := servers["demo"]
	if !ok {
		t.Fatal("demo MCP server not built")
	}
	return NewInProcessMCPClient(srv)
}

func TestMCPToolsListAndUserIDInjection(t *testing.T) {
	client := buildDemoClient(t)
	ctx := context.Background()

	tools, err := client.ListTools(ctx)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools) != 2 || tools[0].Server != "demo" {
		t.Fatalf("unexpected tools: %+v", tools)
	}

	// get_user 必填 userId：没有显式参数，但上下文带登录用户，应自动补齐而不是报缺参
	res, err := client.CallTool(mcp.WithUserID(ctx, 42), "get_user", map[string]any{})
	if err != nil {
		t.Fatalf("call get_user: %v", err)
	}
	m, _ := res.(map[string]any)
	if m["uid"] != int64(42) {
		t.Fatalf("userId not injected, got %+v", res)
	}
}

func TestMCPSensitiveInterrupt(t *testing.T) {
	client := buildDemoClient(t)
	ctx := context.Background()

	res, err := client.CallTool(ctx, "delete_everything", map[string]any{})
	if err != nil {
		t.Fatalf("call sensitive: %v", err)
	}
	m, _ := res.(map[string]any)
	if m["__interrupt"] != "confirm" {
		t.Fatalf("expected confirm interrupt, got %+v", res)
	}

	res, err = client.CallTool(ctx, "delete_everything", map[string]any{"confirm": true})
	if err != nil {
		t.Fatalf("confirmed call: %v", err)
	}
	m, _ = res.(map[string]any)
	if m["deleted"] != true {
		t.Fatalf("expected executed after confirm, got %+v", res)
	}
}
