package agents

import (
	"fmt"
	"sort"
	"time"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/mcp_servers"
	"tjxt/app/aigc/registry"

	"github.com/cloudwego/eino/components/model"
)

// Started 已启动的 Agent 与其注册上报器
type Started struct {
	Server   *Server
	Reporter *registry.Reporter
}

// StartAll 为每个模块构建 MCP Server + 独立 A2A HTTP Agent，并注册到注册中心。
func StartAll(runtime *a2a.Runtime, chatModel model.ToolCallingChatModel, host, registryURL string, basePort int, heartbeat time.Duration) ([]*Started, map[string]string) {
	servers := mcp_servers.BuildModuleServers(runtime)
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)

	started := make([]*Started, 0, len(names))
	urls := make(map[string]string, len(names))

	for i, key := range names {
		port := basePort + i
		started = append(started, startOne(servers[key], key, chatModel, host, port, registryURL, heartbeat))
		urls[key] = fmt.Sprintf("http://%s:%d", host, port)
	}
	return started, urls
}

// StartOne 在独立进程中只启动一个模块 Agent（供 agentd 使用）
func StartOne(runtime *a2a.Runtime, chatModel model.ToolCallingChatModel, name, host string, port int, registryURL string, heartbeat time.Duration) (*Started, string, bool) {
	servers := mcp_servers.BuildModuleServers(runtime)
	srv, ok := servers[name]
	if !ok {
		return nil, "", false
	}
	st := startOne(srv, name, chatModel, host, port, registryURL, heartbeat)
	return st, fmt.Sprintf("http://%s:%d", host, port), true
}

func startOne(mcpServer *mcp_servers.Server, key string, chatModel model.ToolCallingChatModel, host string, port int, registryURL string, heartbeat time.Duration) *Started {
	client := core.NewInProcessMCPClient(mcpServer)
	addr := fmt.Sprintf("%s:%d", host, port)
	url := fmt.Sprintf("http://%s:%d", host, port)

	card := buildCard(key, mcpServer, url)
	systemPrompt := fmt.Sprintf("你是天机学堂的「%s」。请通过可用的 MCP 工具获取真实数据后用简洁中文回答，不要编造；缺少信息时向用户询问。", mcpServer.Description())
	executor := NewExecutor(client, chatModel, systemPrompt)
	server := NewServer(card, executor, addr)
	server.Start()

	reporter := registry.NewReporter(registryURL, registry.Registration{
		Name:        key,
		URL:         url,
		Description: card.Description,
		Skills:      toRegistrySkills(card.Skills),
		Interval:    int(heartbeat / time.Second),
	}, heartbeat)
	reporter.Start()

	return &Started{Server: server, Reporter: reporter}
}

func buildCard(key string, srv *mcp_servers.Server, url string) AgentCard {
	descs := srv.ListTools()
	skills := make([]Skill, 0, len(descs))
	for _, d := range descs {
		skills = append(skills, Skill{
			ID:          d.Name,
			Name:        d.Name,
			Description: d.Description,
			Tags:        []string{key},
		})
	}
	return AgentCard{
		Name:               key,
		Description:        srv.Description(),
		URL:                url,
		Version:            "1.0.0",
		DefaultInputModes:  []string{"text"},
		DefaultOutputModes: []string{"text"},
		Capabilities:       map[string]any{"streaming": false},
		Skills:             skills,
	}
}

func toRegistrySkills(in []Skill) []registry.AgentSkill {
	out := make([]registry.AgentSkill, 0, len(in))
	for _, s := range in {
		out = append(out, registry.AgentSkill{
			ID: s.ID, Name: s.Name, Description: s.Description, Tags: s.Tags, Examples: s.Examples,
		})
	}
	return out
}
