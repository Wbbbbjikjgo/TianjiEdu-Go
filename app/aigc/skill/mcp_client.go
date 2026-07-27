package skill

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// MCPClient MCP协议客户端（JSON-RPC 2.0 over HTTP）
// 用于连接外部MCP服务器，扩展小天的能力
type MCPClient struct {
	name       string
	endpoint   string
	httpClient *http.Client
}

// MCPRequest JSON-RPC 2.0 请求
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// MCPResponse JSON-RPC 2.0 响应
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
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

// NewMCPClient 创建MCP客户端
func NewMCPClient(name, endpoint string) *MCPClient {
	return &MCPClient{
		name:     name,
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name 客户端名称
func (c *MCPClient) Name() string {
	return c.name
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
	return err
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

// call 发送JSON-RPC请求
func (c *MCPClient) call(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	reqBody := MCPRequest{
		JSONRPC: "2.0",
		ID:      int(time.Now().UnixNano() % 100000),
		Method:  method,
		Params:  params,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("MCP请求失败[%s]: %w", c.name, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(respBytes, &mcpResp); err != nil {
		return nil, fmt.Errorf("解析MCP响应失败: %w", err)
	}

	if mcpResp.Error != nil {
		return nil, fmt.Errorf("MCP错误[%d]: %s", mcpResp.Error.Code, mcpResp.Error.Message)
	}

	return mcpResp.Result, nil
}

// Ping 检查MCP服务器是否可达
func (c *MCPClient) Ping(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	err := c.Initialize(ctx)
	return err == nil
}
