package a2a

import (
	"encoding/json"
	"net/http"
	"strings"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCPHandler POST /a2a/mcp —— 标准 MCP(JSON-RPC 2.0) 服务，暴露所有 Agent 工具
func MCPHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req mcpRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, map[string]any{"jsonrpc": "2.0", "id": nil, "error": mcpError{-32700, "parse error"}})
			return
		}

		var result any
		var rerr *mcpError
		switch req.Method {
		case "initialize":
			result = map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "tianji-edu-a2a-mcp", "version": "1.0.0"},
			}
		case "ping":
			result = map[string]any{}
		case "tools/list":
			result = map[string]any{"tools": rt.mcpTools()}
		case "tools/call":
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil {
				rerr = &mcpError{-32602, "invalid params"}
				break
			}
			agentName, skill, ok := splitToolName(p.Name)
			if !ok {
				rerr = &mcpError{-32602, "invalid tool name, want agent.skill"}
				break
			}
			task := Task{Skill: skill, Parameters: p.Arguments}
			if p.Arguments != nil {
				if c, ok := p.Arguments["confirm"].(bool); ok {
					task.Confirm = c
				}
			}
			res := rt.Registry.Invoke(r.Context(), agentName, task)
			result = mcpToolContent(res)
		default:
			rerr = &mcpError{-32601, "method not found"}
		}

		resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		if rerr != nil {
			resp["error"] = rerr
		} else {
			resp["result"] = result
		}
		writeJSON(w, resp)
	}
}

func (rt *Runtime) mcpTools() []map[string]any {
	tools := make([]map[string]any, 0)
	for _, name := range rt.Registry.Names() {
		agent, _ := rt.Registry.Get(name)
		for _, spec := range agent.Specs() {
			tools = append(tools, map[string]any{
				"name":        name + "." + spec.Name,
				"description": spec.Description,
				"inputSchema": map[string]any{
					"type":       "object",
					"properties": spec.Parameters,
					"required":   spec.Required,
				},
			})
		}
	}
	return tools
}

func splitToolName(name string) (string, string, bool) {
	parts := strings.SplitN(name, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func mcpToolContent(res TaskResult) map[string]any {
	if !res.Success {
		msg := res.Message
		if msg == "" {
			msg = res.Error
		}
		if msg == "" {
			msg = "tool execution failed"
		}
		return map[string]any{
			"content":      []map[string]any{{"type": "text", "text": msg}},
			"isError":      true,
			"missingSlots": res.MissingSlots,
			"needConfirm":  res.NeedConfirm,
		}
	}
	data, _ := json.Marshal(res.Data)
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(data)}},
		"isError": false,
	}
}
