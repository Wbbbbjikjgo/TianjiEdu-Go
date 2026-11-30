package skill

import (
	"context"
	"fmt"
	"sync"

	"github.com/zeromicro/go-zero/core/logx"
)

// MCPServerConfig MCP服务器配置（标准格式，兼容Cline/Claude Desktop）
type MCPServerConfig struct {
	Command string            `json:"command"`       // 启动命令: npx / docker / node
	Args    []string          `json:"args"`          // 命令参数
	Env     map[string]string `json:"env,omitempty"` // 环境变量
}

// MCPServer 已连接的MCP服务器信息
type MCPServer struct {
	Name   string          `json:"name"`
	Config MCPServerConfig `json:"config"`
	Status string          `json:"status"` // running / stopped / error
	Tools  []MCPToolInfo   `json:"tools"`
}

// MCPRegistry MCP服务器注册表（动态管理外部工具服务器）
type MCPRegistry struct {
	mu      sync.RWMutex
	servers map[string]*mcpServerEntry
}

type mcpServerEntry struct {
	info   MCPServer
	client *MCPClient
}

var globalMCPRegistry *MCPRegistry

// InitMCPRegistry 初始化MCP注册表
func InitMCPRegistry() *MCPRegistry {
	globalMCPRegistry = &MCPRegistry{
		servers: make(map[string]*mcpServerEntry),
	}
	return globalMCPRegistry
}

// GetMCPRegistry 获取全局MCP注册表
func GetMCPRegistry() *MCPRegistry {
	return globalMCPRegistry
}

// AddServer 添加并启动MCP服务器（子进程模式）
func (r *MCPRegistry) AddServer(ctx context.Context, name string, config MCPServerConfig) (*MCPServer, error) {
	// 如果已存在，先停止
	if old, ok := r.servers[name]; ok {
		old.client.Stop()
	}

	client := NewMCPClient(name, config.Command, config.Args, config.Env)

	// 启动子进程
	if err := client.Start(ctx); err != nil {
		entry := &mcpServerEntry{
			info: MCPServer{
				Name:   name,
				Config: config,
				Status: "error",
				Tools:  []MCPToolInfo{},
			},
			client: client,
		}
		r.mu.Lock()
		r.servers[name] = entry
		r.mu.Unlock()
		return &entry.info, fmt.Errorf("启动失败: %w", err)
	}

	// 初始化握手
	if err := client.Initialize(ctx); err != nil {
		client.Stop()
		entry := &mcpServerEntry{
			info: MCPServer{
				Name:   name,
				Config: config,
				Status: "error",
				Tools:  []MCPToolInfo{},
			},
			client: client,
		}
		r.mu.Lock()
		r.servers[name] = entry
		r.mu.Unlock()
		return &entry.info, fmt.Errorf("初始化失败: %w", err)
	}

	// 发现工具
	tools, err := client.ListTools(ctx)
	if err != nil {
		tools = []MCPToolInfo{}
		logx.Errorf("[MCP] 发现工具失败[%s]: %v", name, err)
	}

	entry := &mcpServerEntry{
		info: MCPServer{
			Name:   name,
			Config: config,
			Status: "running",
			Tools:  tools,
		},
		client: client,
	}

	r.mu.Lock()
	r.servers[name] = entry
	r.mu.Unlock()

	logx.Infof("[MCP] 启动服务器 %s (%s %v) - 发现 %d 个工具", name, config.Command, config.Args, len(tools))
	return &entry.info, nil
}

// RemoveServer 停止并移除MCP服务器
func (r *MCPRegistry) RemoveServer(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, ok := r.servers[name]
	if !ok {
		return fmt.Errorf("MCP服务器不存在: %s", name)
	}

	entry.client.Stop()
	delete(r.servers, name)
	logx.Infof("[MCP] 移除服务器: %s", name)
	return nil
}

// StopAll 停止所有MCP服务器（服务关闭时调用）
func (r *MCPRegistry) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for name, entry := range r.servers {
		entry.client.Stop()
		logx.Infof("[MCP] 停止服务器: %s", name)
	}
}

// ListServers 列出所有MCP服务器
func (r *MCPRegistry) ListServers() []MCPServer {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]MCPServer, 0, len(r.servers))
	for _, entry := range r.servers {
		list = append(list, entry.info)
	}
	return list
}

// HasServer 检查MCP服务器是否存在
func (r *MCPRegistry) HasServer(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.servers[name]
	return ok
}

// CallTool 调用MCP工具
func (r *MCPRegistry) CallTool(ctx context.Context, serverName, toolName string, args map[string]interface{}) (interface{}, error) {
	r.mu.RLock()
	entry, ok := r.servers[serverName]
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("MCP服务器不存在: %s", serverName)
	}
	if entry.info.Status != "running" {
		return nil, fmt.Errorf("MCP服务器[%s]未运行(状态: %s)", serverName, entry.info.Status)
	}

	return entry.client.CallTool(ctx, toolName, args)
}

// GetAllTools 获取所有MCP服务器的所有工具
func (r *MCPRegistry) GetAllTools() []ToolDescription {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tools []ToolDescription
	for _, entry := range r.servers {
		if entry.info.Status != "running" {
			continue
		}
		for _, t := range entry.info.Tools {
			tools = append(tools, ToolDescription{
				Server:      entry.info.Name,
				Name:        t.Name,
				Description: t.Description,
				Type:        "mcp",
				InputSchema: t.InputSchema,
			})
		}
	}
	return tools
}

// FindTool 根据关键词查找可用的MCP工具
func (r *MCPRegistry) FindTool(question string) []ToolDescription {
	all := r.GetAllTools()
	var matched []ToolDescription
	for _, t := range all {
		if containsAnyKeyword(question, t.Description) || containsAnyKeyword(question, t.Name) {
			matched = append(matched, t)
		}
	}
	return matched
}

// ToolDescription 工具描述
type ToolDescription struct {
	Server      string                 `json:"server"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`                  // internal / mcp
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"` // MCP工具的参数schema
}
