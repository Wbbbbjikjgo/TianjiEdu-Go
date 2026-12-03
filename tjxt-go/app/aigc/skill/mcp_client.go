package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/zeromicro/go-zero/core/logx"
)

// MCPClient 外部 MCP 协议客户端。
// 使用官方 Go MCP SDK（github.com/mark3labs/mcp-go）的 stdio 传输实现，
// 不再自己手写 JSON-RPC；本结构只做生命周期与结果适配。
type MCPClient struct {
	name    string
	command string
	args    []string
	env     map[string]string

	mu      sync.Mutex
	cli     *client.Client
	running bool
}

// MCPToolInfo MCP工具声明
type MCPToolInfo struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"`
}

// NewMCPClient 创建MCP客户端（子进程模式）
func NewMCPClient(name, command string, args []string, env map[string]string) *MCPClient {
	return &MCPClient{name: name, command: command, args: args, env: env}
}

// Name 客户端名称
func (c *MCPClient) Name() string { return c.name }

// Start 启动MCP服务器子进程（标准 stdio 传输）。
func (c *MCPClient) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		return nil
	}
	env := make([]string, 0, len(c.env))
	for k, v := range c.env {
		env = append(env, k+"="+v)
	}
	cli, err := client.NewStdioMCPClientWithOptions(c.command, env, c.args,
		transport.WithCommandFunc(commandFunc))
	if err != nil {
		return fmt.Errorf("启动MCP服务器失败[%s %v]: %w", c.command, c.args, err)
	}
	c.cli = cli
	c.running = true
	logx.Infof("[MCP] 启动服务器: %s (命令: %s %v)", c.name, c.command, c.args)
	return nil
}

// commandFunc 兼容 Windows 下 npx/uvx 等 .cmd/.bat 脚本命令。
func commandFunc(ctx context.Context, command string, env []string, args []string) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		resolved := command
		if p, err := exec.LookPath(command); err == nil {
			resolved = p
		}
		ext := strings.ToLower(filepath.Ext(resolved))
		if ext == ".cmd" || ext == ".bat" {
			cmd = exec.CommandContext(ctx, "cmd", append([]string{"/c", resolved}, args...)...)
		} else {
			cmd = exec.CommandContext(ctx, resolved, args...)
		}
	} else {
		cmd = exec.CommandContext(ctx, command, args...)
	}
	cmd.Env = append(os.Environ(), env...)
	return cmd, nil
}

// Stop 停止MCP服务器子进程
func (c *MCPClient) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running {
		return
	}
	if c.cli != nil {
		_ = c.cli.Close()
	}
	c.running = false
	logx.Infof("[MCP] 停止服务器: %s", c.name)
}

// IsRunning 检查进程是否运行中
func (c *MCPClient) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// Initialize 初始化MCP连接（握手，SDK 内部完成 protocolVersion 协商）
func (c *MCPClient) Initialize(ctx context.Context) error {
	c.mu.Lock()
	cli := c.cli
	c.mu.Unlock()
	if cli == nil {
		return fmt.Errorf("MCP客户端[%s]未启动", c.name)
	}
	req := mcp.InitializeRequest{}
	req.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	req.Params.ClientInfo = mcp.Implementation{Name: "tianji-xiaotian", Version: "1.0.0"}
	_, err := cli.Initialize(ctx, req)
	if err != nil {
		return fmt.Errorf("MCP初始化失败: %w", err)
	}
	return nil
}

// ListTools 列出MCP服务器提供的所有工具
func (c *MCPClient) ListTools(ctx context.Context) ([]MCPToolInfo, error) {
	c.mu.Lock()
	cli := c.cli
	c.mu.Unlock()
	if cli == nil {
		return nil, fmt.Errorf("MCP客户端[%s]未启动", c.name)
	}
	res, err := cli.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("列出MCP工具失败: %w", err)
	}
	out := make([]MCPToolInfo, 0, len(res.Tools))
	for _, t := range res.Tools {
		out = append(out, MCPToolInfo{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: toolInputSchema(t),
		})
	}
	return out, nil
}

// CallTool 调用MCP工具
func (c *MCPClient) CallTool(ctx context.Context, toolName string, arguments map[string]interface{}) (interface{}, error) {
	c.mu.Lock()
	cli := c.cli
	c.mu.Unlock()
	if cli == nil {
		return nil, fmt.Errorf("MCP客户端[%s]未启动", c.name)
	}
	req := mcp.CallToolRequest{}
	req.Params.Name = toolName
	if arguments == nil {
		arguments = map[string]interface{}{}
	}
	req.Params.Arguments = arguments
	res, err := cli.CallTool(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("调用MCP工具[%s]失败: %w", toolName, err)
	}
	text := contentText(res.Content)
	if res.IsError {
		return nil, fmt.Errorf("%s", text)
	}
	if res.StructuredContent != nil {
		return res.StructuredContent, nil
	}
	var v interface{}
	if json.Unmarshal([]byte(text), &v) == nil {
		return v, nil
	}
	return text, nil
}

// toolInputSchema 把 SDK 的 Tool 转成 map（兼容 InputSchema 与 RawInputSchema）。
func toolInputSchema(t mcp.Tool) map[string]interface{} {
	raw, err := json.Marshal(t)
	if err != nil {
		return nil
	}
	var m map[string]interface{}
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	if s, ok := m["inputSchema"].(map[string]interface{}); ok {
		return s
	}
	return nil
}

func contentText(contents []mcp.Content) string {
	var sb strings.Builder
	for _, c := range contents {
		switch v := c.(type) {
		case mcp.TextContent:
			sb.WriteString(v.Text)
		case *mcp.TextContent:
			sb.WriteString(v.Text)
		default:
			if b, err := json.Marshal(v); err == nil {
				sb.Write(b)
			}
		}
	}
	return sb.String()
}
