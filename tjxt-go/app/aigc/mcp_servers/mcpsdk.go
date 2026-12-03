package mcp_servers

import (
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCPSDKServer 把本模块的工具构建成标准 MCP Server（使用官方 mcp-go SDK）。
// 这是「把本系统后端包装成 MCP」，与「加载外部市场 MCP」是两回事：
// 外部客户端（Claude Desktop / mcp 市场工具）可以通过 stdio 连接它。
func (s *Server) MCPSDKServer() *server.MCPServer {
	sdk := server.NewMCPServer("tianji-"+s.module+"-mcp", "1.0.0", server.WithToolCapabilities(false))
	for _, d := range s.ListTools() {
		schema := d.InputSchema
		if len(schema) == 0 {
			schema = map[string]any{"type": "object"}
		}
		raw, _ := json.Marshal(schema)
		tool := mcp.NewToolWithRawSchema(d.Name, d.Description, raw)
		name := d.Name
		sdk.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			res, err := s.CallTool(ctx, name, req.GetArguments())
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultJSON(res)
		})
	}
	return sdk
}

// ServeStdio 以标准 MCP stdio 协议对外提供本模块工具。
func (s *Server) ServeStdio() error {
	return server.ServeStdio(s.MCPSDKServer())
}
