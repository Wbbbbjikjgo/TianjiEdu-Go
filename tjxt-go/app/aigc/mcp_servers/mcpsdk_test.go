package mcp_servers

import (
	"context"
	"testing"

	"tjxt/app/aigc/a2a"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// 证明「本系统后端包装成 MCP」是标准 MCP Server：用官方 in-process MCP 客户端
// 走标准 initialize/tools/list/tools/call 能连接并调用。
func TestMCPSDKServerStandardProtocol(t *testing.T) {
	reg := a2a.NewRegistry()
	ag := a2a.NewAgent("DemoAgent", "demo", "1.0.0")
	ag.Register(&a2a.ToolSpec{
		Name:       "get_user",
		Parameters: map[string]any{"userId": map[string]any{"type": "integer", "description": "用户ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"ok": true, "userId": p["userId"]}, nil
	})
	reg.Register("demo", ag, "http://demo")

	servers := BuildModuleServers(&a2a.Runtime{Registry: reg})
	srv, ok := servers["demo"]
	if !ok {
		t.Fatal("demo server not built")
	}

	cli, err := client.NewInProcessClient(srv.MCPSDKServer())
	if err != nil {
		t.Fatalf("new in-process client: %v", err)
	}
	ctx := context.Background()
	if _, err := cli.Initialize(ctx, mcp.InitializeRequest{Params: mcp.InitializeParams{
		ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION,
		ClientInfo:      mcp.Implementation{Name: "test-client", Version: "1.0.0"},
	}}); err != nil {
		t.Fatalf("initialize: %v", err)
	}

	tools, err := cli.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "get_user" {
		t.Fatalf("unexpected tools: %+v", tools.Tools)
	}

	res, err := cli.CallTool(ctx, mcp.CallToolRequest{Params: mcp.CallToolParams{
		Name: "get_user", Arguments: map[string]any{"userId": float64(7)},
	}})
	if err != nil {
		t.Fatalf("call tool: %v", err)
	}
	if res.IsError {
		t.Fatalf("tool returned error: %+v", res)
	}
}
