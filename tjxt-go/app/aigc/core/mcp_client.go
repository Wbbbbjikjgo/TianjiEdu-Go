package core

import (
	"context"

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

// InProcessMCPClient 连接进程内 MCP Server 的客户端
type InProcessMCPClient struct {
	server *mcp.Server
}

func NewInProcessMCPClient(s *mcp.Server) *InProcessMCPClient {
	return &InProcessMCPClient{server: s}
}

func (c *InProcessMCPClient) ListTools(ctx context.Context) ([]MCPTool, error) {
	descs := c.server.ListTools()
	out := make([]MCPTool, 0, len(descs))
	for _, d := range descs {
		out = append(out, MCPTool{
			Server: c.server.Module(), Name: d.Name, Description: d.Description,
			InputSchema: d.InputSchema, Sensitive: d.Sensitive, Risk: d.Risk,
		})
	}
	return out, nil
}

func (c *InProcessMCPClient) CallTool(ctx context.Context, name string, args map[string]any) (any, error) {
	return c.server.CallTool(ctx, name, args)
}
