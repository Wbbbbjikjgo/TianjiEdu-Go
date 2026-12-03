package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
)

var mcpNameSanitizer = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

// ExposedToolName 生成对模型可见的工具名：server__tool（只保留安全字符）。
func ExposedToolName(server, toolName string) string {
	name := server + "__" + toolName
	name = mcpNameSanitizer.ReplaceAllString(name, "_")
	name = strings.Trim(name, "_")
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}

// mcpTool 把外部 MCP 工具包装成 eino InvokableTool。
type mcpTool struct {
	reg         *MCPRegistry
	server      string
	tool        string
	exposed     string
	desc        string
	inputSchema map[string]interface{}
}

func (t *mcpTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	info := &schema.ToolInfo{
		Name: t.exposed,
		Desc: fmt.Sprintf("[外部MCP:%s] %s", t.server, t.desc),
	}
	if len(t.inputSchema) > 0 {
		if raw, err := json.Marshal(t.inputSchema); err == nil {
			var js jsonschema.Schema
			if err := json.Unmarshal(raw, &js); err == nil {
				info.ParamsOneOf = schema.NewParamsOneOfByJSONSchema(&js)
			}
		}
	}
	return info, nil
}

func (t *mcpTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := map[string]interface{}{}
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("参数解析失败: %w", err)
		}
	}
	res, err := t.reg.CallTool(ctx, t.server, t.tool, args)
	if err != nil {
		return "", err
	}
	if s, ok := res.(string); ok {
		return s, nil
	}
	b, _ := json.Marshal(res)
	return string(b), nil
}
