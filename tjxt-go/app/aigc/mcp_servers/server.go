package mcp_servers

import (
	"context"
	"encoding/json"
	"fmt"
)

// ToolDesc MCP 工具描述（tools/list 返回项）
type ToolDesc struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	Risk        string         `json:"risk,omitempty"`
}

// Tool MCP 工具
type Tool struct {
	Desc    ToolDesc
	Handler func(ctx context.Context, args map[string]any) (any, error)
}

// Server 一个模块的 MCP 工具服务器（JSON-RPC 2.0 方法：initialize/ping/tools/list/tools/call）
type Server struct {
	module      string
	description string
	tools       map[string]*Tool
	order       []string
}

func NewServer(module, description string, tools []*Tool) *Server {
	s := &Server{module: module, description: description, tools: make(map[string]*Tool, len(tools))}
	for _, t := range tools {
		s.tools[t.Desc.Name] = t
		s.order = append(s.order, t.Desc.Name)
	}
	return s
}

func (s *Server) Module() string      { return s.module }
func (s *Server) Description() string { return s.description }

func (s *Server) ListTools() []ToolDesc {
	out := make([]ToolDesc, 0, len(s.order))
	for _, name := range s.order {
		if t, ok := s.tools[name]; ok {
			out = append(out, t.Desc)
		}
	}
	return out
}

func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (any, error) {
	t, ok := s.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	if args == nil {
		args = map[string]any{}
	}
	return t.Handler(ctx, args)
}

// RPCError MCP JSON-RPC 错误
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Handle 处理 MCP JSON-RPC 方法
func (s *Server) Handle(ctx context.Context, method string, params json.RawMessage) (any, *RPCError) {
	switch method {
	case "initialize":
		return map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "tianji-" + s.module + "-mcp", "version": "1.0.0"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.ListTools()}, nil
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &RPCError{Code: -32602, Message: "invalid params"}
		}
		res, err := s.CallTool(ctx, p.Name, p.Arguments)
		if err != nil {
			return map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}, nil
		}
		b, _ := json.Marshal(res)
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(b)}},
			// structured 保留原始 Go 类型，供进程内客户端直接使用（标准 MCP 仍是 content 文本）
			"structured": res,
			"isError":    false,
		}, nil
	default:
		return nil, &RPCError{Code: -32601, Message: "method not found"}
	}
}
