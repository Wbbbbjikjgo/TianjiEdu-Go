package core

import (
	"context"
	"encoding/json"
	"fmt"

	mcp "tjxt/app/aigc/mcp_servers"
)

// MCPTool Agent 可见的 MCP 工具
type MCPTool struct {
	Server      string         `json:"server"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	Risk        string         `json:"risk,omitempty"`
}

// ToolClient MCP 工具客户端接口（可替换为 stdio/HTTP 实现）
type ToolClient interface {
	ListTools(ctx context.Context) ([]MCPTool, error)
	CallTool(ctx context.Context, name string, args map[string]any) (any, error)
}

// InProcessMCPClient 连接进程内 MCP Server 的客户端。
// 注意：严格走 MCP JSON-RPC 的 Handle(initialize/tools/list/tools/call)，而不是直接调用内部方法，
// 保证本模块的 MCP 封装和外部 MCP 使用同一套协议语义。
type InProcessMCPClient struct {
	server *mcp.Server
}

func NewInProcessMCPClient(s *mcp.Server) *InProcessMCPClient {
	return &InProcessMCPClient{server: s}
}

func (c *InProcessMCPClient) ListTools(ctx context.Context) ([]MCPTool, error) {
	raw, rpcErr := c.server.Handle(ctx, "tools/list", nil)
	if rpcErr != nil {
		return nil, fmt.Errorf("MCP tools/list 失败: %s", rpcErr.Message)
	}
	b, _ := json.Marshal(raw)
	var resp struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
			Sensitive   bool           `json:"sensitive"`
			Risk        string         `json:"risk"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	out := make([]MCPTool, 0, len(resp.Tools))
	for _, t := range resp.Tools {
		out = append(out, MCPTool{
			Server: c.server.Module(), Name: t.Name, Description: t.Description,
			InputSchema: t.InputSchema, Sensitive: t.Sensitive, Risk: t.Risk,
		})
	}
	return out, nil
}

func (c *InProcessMCPClient) CallTool(ctx context.Context, name string, args map[string]any) (any, error) {
	params, _ := json.Marshal(map[string]any{"name": name, "arguments": args})
	raw, rpcErr := c.server.Handle(ctx, "tools/call", params)
	if rpcErr != nil {
		return nil, fmt.Errorf("MCP tools/call 失败: %s", rpcErr.Message)
	}
	if m, ok := raw.(map[string]any); ok {
		if isErr, _ := m["isError"].(bool); isErr {
			return nil, fmt.Errorf("%v", m["content"])
		}
		// 进程内保留原始 Go 类型（含 __interrupt 等控制字段）
		if v, ok := m["structured"]; ok {
			return v, nil
		}
	}
	return raw, nil
}
