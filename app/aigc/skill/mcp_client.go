package skill

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// MCPClient MCP协议客户端（JSON-RPC 2.0 over stdio）
// 通过启动子进程(npx/docker等) + stdin/stdout通信
type MCPClient struct {
	name    string
	command string            // 启动命令: npx / docker / node
	args    []string          // 命令参数
	env     map[string]string // 环境变量

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader

	mu      sync.Mutex
	running bool
	reqID   atomic.Int64

	// 响应等待队列
	pending   map[int64]chan *MCPResponse
	pendingMu sync.Mutex
}

// MCPRequest JSON-RPC 2.0 请求
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// MCPResponse JSON-RPC 2.0 响应
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *MCPError       `json:"error,omitempty"`
}

// MCPError JSON-RPC 错误
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCPToolInfo MCP工具声明
type MCPToolInfo struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"`
}

// NewMCPClient 创建MCP客户端（子进程模式）
func NewMCPClient(name, command string, args []string, env map[string]string) *MCPClient {
	return &MCPClient{
		name:    name,
		command: command,
		args:    args,
		env:     env,
		pending: make(map[int64]chan *MCPResponse),
	}
}

// Name 客户端名称
func (c *MCPClient) Name() string {
	return c.name
}

// Start 启动MCP服务器子进程
func (c *MCPClient) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return nil
	}

	c.cmd = exec.Command(c.command, c.args...)

	// 设置环境变量
	if len(c.env) > 0 {
		env := c.cmd.Environ()
		for k, v := range c.env {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		c.cmd.Env = env
	}

	// 获取stdin/stdout
	var err error
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("创建stdin管道失败: %w", err)
	}

	stdoutPipe, err := c.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建stdout管道失败: %w", err)
	}
	c.stdout = bufio.NewReader(stdoutPipe)

	// 启动进程
	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("启动MCP服务器失败[%s %v]: %w", c.command, c.args, err)
	}

	c.running = true
	logx.Infof("[MCP] 启动服务器: %s (PID: %d, 命令: %s %v)", c.name, c.cmd.Process.Pid, c.command, c.args)

	// 后台读取stdout响应
	go c.readLoop()

	// 监控进程退出
	go func() {
		c.cmd.Wait()
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
		logx.Infof("[MCP] 服务器退出: %s", c.name)
	}()

	return nil
}

// Stop 停止MCP服务器子进程
func (c *MCPClient) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return
	}

	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		c.cmd.Process.Kill()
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

// Initialize 初始化MCP连接（握手）
func (c *MCPClient) Initialize(ctx context.Context) error {
	params := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "tianji-xiaotian",
			"version": "1.0.0",
		},
	}
	_, err := c.call(ctx, "initialize", params)
	if err != nil {
		return err
	}

	// 发送 initialized 通知
	c.notify("notifications/initialized", nil)
	return nil
}

// ListTools 列出MCP服务器提供的所有工具
func (c *MCPClient) ListTools(ctx context.Context) ([]MCPToolInfo, error) {
	result, err := c.call(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Tools []MCPToolInfo `json:"tools"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("解析工具列表失败: %w", err)
	}
	return resp.Tools, nil
}

// CallTool 调用MCP工具
func (c *MCPClient) CallTool(ctx context.Context, toolName string, arguments map[string]interface{}) (interface{}, error) {
	params := map[string]interface{}{
		"name":      toolName,
		"arguments": arguments,
	}
	result, err := c.call(ctx, "tools/call", params)
	if err != nil {
		return nil, err
	}

	var resp interface{}
	if err := json.Unmarshal(result, &resp); err != nil {
		return string(result), nil
	}
	return resp, nil
}

// call 发送JSON-RPC请求并等待响应
func (c *MCPClient) call(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	if !c.IsRunning() {
		return nil, fmt.Errorf("MCP服务器[%s]未运行", c.name)
	}

	id := c.reqID.Add(1)

	// 注册响应等待通道
	respCh := make(chan *MCPResponse, 1)
	c.pendingMu.Lock()
	c.pending[id] = respCh
	c.pendingMu.Unlock()

	defer func() {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
	}()

	// 发送请求
	reqBody := MCPRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	c.mu.Lock()
	_, err = c.stdin.Write(append(data, '\n'))
	c.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("写入stdin失败[%s]: %w", c.name, err)
	}

	// 等待响应（带超时）
	timeout := time.After(180 * time.Second)
	select {
	case resp := <-respCh:
		if resp.Error != nil {
			return nil, fmt.Errorf("MCP错误[%d]: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	case <-timeout:
		return nil, fmt.Errorf("MCP请求超时[%s]: %s", c.name, method)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// notify 发送通知（不需要响应）
func (c *MCPClient) notify(method string, params interface{}) {
	msg := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil {
		msg["params"] = params
	}
	data, _ := json.Marshal(msg)
	c.mu.Lock()
	if c.stdin != nil {
		c.stdin.Write(append(data, '\n'))
	}
	c.mu.Unlock()
}

// readLoop 后台读取stdout响应
func (c *MCPClient) readLoop() {
	for {
		line, err := c.stdout.ReadBytes('\n')
		if err != nil {
			return // 进程退出或管道关闭
		}

		if len(line) == 0 {
			continue
		}

		var resp MCPResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			continue // 跳过非JSON行
		}

		// 路由到对应的等待者
		c.pendingMu.Lock()
		ch, ok := c.pending[resp.ID]
		c.pendingMu.Unlock()

		if ok {
			ch <- &resp
		}
	}
}
