package skill

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/zeromicro/go-zero/core/logx"
)

// MCPServerConfig MCP服务器配置（标准格式，兼容 Cline / Claude Desktop / mcpmarket.cn）
//
//	{
//	  "mcpServers": {
//	    "alphavantage": { "command": "uvx", "args": ["av-mcp", "YOUR_API_KEY"] }
//	  }
//	}
type MCPServerConfig struct {
	Command string            `json:"command" yaml:"command"`
	Args    []string          `json:"args" yaml:"args"`
	Env     map[string]string `json:"env,omitempty" yaml:"env"`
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
	globalMCPRegistry = &MCPRegistry{servers: make(map[string]*mcpServerEntry)}
	return globalMCPRegistry
}

// GetMCPRegistry 获取全局MCP注册表
func GetMCPRegistry() *MCPRegistry { return globalMCPRegistry }

// LoadConfigs 批量启动配置中的外部 MCP 服务器（失败只记录日志，不影响主流程）。
func (r *MCPRegistry) LoadConfigs(ctx context.Context, cfgs map[string]MCPServerConfig) {
	for name, cfg := range cfgs {
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_, err := r.AddServer(cctx, name, cfg)
		cancel()
		if err != nil {
			logx.Errorf("[MCP] 启动外部服务器 %s 失败: %v", name, err)
		}
	}
}

// AddServer 添加并启动MCP服务器（子进程模式），启动后立即握手并发现工具。
func (r *MCPRegistry) AddServer(ctx context.Context, name string, config MCPServerConfig) (*MCPServer, error) {
	r.mu.RLock()
	old, exists := r.servers[name]
	r.mu.RUnlock()
	if exists && old.client != nil {
		old.client.Stop()
	}

	client := NewMCPClient(name, config.Command, config.Args, config.Env)
	entry := &mcpServerEntry{
		info:   MCPServer{Name: name, Config: config, Status: "error", Tools: []MCPToolInfo{}},
		client: client,
	}

	if err := client.Start(ctx); err != nil {
		r.store(name, entry)
		return &entry.info, fmt.Errorf("启动失败: %w", err)
	}
	if err := client.Initialize(ctx); err != nil {
		client.Stop()
		r.store(name, entry)
		return &entry.info, fmt.Errorf("初始化失败: %w", err)
	}

	tools, err := client.ListTools(ctx)
	if err != nil {
		entry.info.Status = "running"
		entry.info.Tools = []MCPToolInfo{}
		r.store(name, entry)
		return &entry.info, fmt.Errorf("发现工具失败: %w", err)
	}

	entry.info.Status = "running"
	entry.info.Tools = tools
	r.store(name, entry)
	logx.Infof("[MCP] 服务器 %s 就绪，命令=%s %v，发现 %d 个工具", name, config.Command, config.Args, len(tools))
	return &entry.info, nil
}

func (r *MCPRegistry) store(name string, entry *mcpServerEntry) {
	r.mu.Lock()
	r.servers[name] = entry
	r.mu.Unlock()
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
	if args == nil {
		args = map[string]interface{}{}
	}
	return entry.client.CallTool(ctx, toolName, args)
}

// EinoTools 把所有外部 MCP 工具桥接成 eino 工具，可直接绑定给 Agent。
func (r *MCPRegistry) EinoTools() []tool.BaseTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []tool.BaseTool
	for _, entry := range r.servers {
		if entry.info.Status != "running" {
			continue
		}
		for _, t := range entry.info.Tools {
			out = append(out, &mcpTool{
				reg:         r,
				server:      entry.info.Name,
				tool:        t.Name,
				exposed:     ExposedToolName(entry.info.Name, t.Name),
				desc:        t.Description,
				inputSchema: t.InputSchema,
			})
		}
	}
	return out
}
