package skill

import (
	"context"
	"fmt"
	"sync"

	"github.com/zeromicro/go-zero/core/logx"
)

// MCPServer 已连接的MCP服务器信息
type MCPServer struct {
	Name     string      `json:"name"`
	Endpoint string      `json:"endpoint"`
	Status   string      `json:"status"` // connected / disconnected
	Tools    []MCPToolInfo `json:"tools"`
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

// AddServer 添加并连接MCP服务器（运行时动态添加）
func (r *MCPRegistry) AddServer(ctx context.Context, name, endpoint string) (*MCPServer, error) {
	client := NewMCPClient(name, endpoint)

	// 尝试连接并发现工具
	tools, err := client.ListTools(ctx)
	if err != nil {
		// 连接失败也注册（标记为disconnected），后续可重试
		entry := &mcpServerEntry{
			info: MCPServer{
				Name:     name,
				Endpoint: endpoint,
				Status:   "disconnected",
				Tools:    []MCPToolInfo{},
			},
			client: client,
		}
		r.mu.Lock()
		r.servers[name] = entry
		r.mu.Unlock()
		logx.Infof("[MCP] 注册服务器 %s (%s) - 连接失败: %v", name, endpoint, err)
		return &entry.info, fmt.Errorf("连接失败: %w", err)
	}

	entry := &mcpServerEntry{
		info: MCPServer{
			Name:     name,
			Endpoint: endpoint,
			Status:   "connected",
			Tools:    tools,
		},
		client: client,
	}

	r.mu.Lock()
	r.servers[name] = entry
	r.mu.Unlock()

	logx.Infof("[MCP] 连接服务器 %s (%s) - 发现 %d 个工具", name, endpoint, len(tools))
	return &entry.info, nil
}

// RemoveServer 移除MCP服务器
func (r *MCPRegistry) RemoveServer(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.servers[name]; !ok {
		return fmt.Errorf("MCP服务器不存在: %s", name)
	}
	delete(r.servers, name)
	logx.Infof("[MCP] 移除服务器: %s", name)
	return nil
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

// CallTool 调用MCP工具（自动路由到对应服务器）
func (r *MCPRegistry) CallTool(ctx context.Context, serverName, toolName string, args map[string]interface{}) (interface{}, error) {
	r.mu.RLock()
	entry, ok := r.servers[serverName]
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("MCP服务器不存在: %s", serverName)
	}
	if entry.info.Status != "connected" {
		// 尝试重连
		tools, err := entry.client.ListTools(ctx)
		if err != nil {
			return nil, fmt.Errorf("MCP服务器 %s 未连接", serverName)
		}
		entry.info.Status = "connected"
		entry.info.Tools = tools
	}

	return entry.client.CallTool(ctx, toolName, args)
}

// GetAllTools 获取所有MCP服务器的所有工具（给子Agent看）
func (r *MCPRegistry) GetAllTools() []ToolDescription {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tools []ToolDescription
	for _, entry := range r.servers {
		if entry.info.Status != "connected" {
			continue
		}
		for _, t := range entry.info.Tools {
			tools = append(tools, ToolDescription{
				Server:      entry.info.Name,
				Name:        t.Name,
				Description: t.Description,
				Type:        "mcp",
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

// ToolDescription 工具描述（统一的工具信息格式）
type ToolDescription struct {
	Server      string `json:"server"`      // 所属服务器（internal / mcp名称）
	Name        string `json:"name"`        // 工具名
	Description string `json:"description"` // 描述
	Type        string `json:"type"`        // internal / mcp
}
