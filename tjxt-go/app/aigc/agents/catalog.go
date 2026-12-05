package agents

import (
	"fmt"
	"time"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/moduleagents"
	"tjxt/app/aigc/registry"

	"github.com/cloudwego/eino/components/model"
	"github.com/zeromicro/go-zero/core/logx"
)

// Started 已启动的 Agent 与其注册上报器
type Started struct {
	Server   *Server
	Reporter *registry.Reporter
}

// StartAll 为每个模块启动一个独立的 A2A HTTP Agent，并注册到注册中心。
// 模块 Agent 直接由 moduleagents.BuildReact 构建（工具=该模块全部 API），不再经过 MCP 中转。
func StartAll(reg *apitools.Registry, chatModel model.ToolCallingChatModel, host, registryURL string, basePort int, heartbeat time.Duration) ([]*Started, map[string]string) {
	defs := moduleagents.All()
	started := make([]*Started, 0, len(defs))
	urls := make(map[string]string, len(defs))

	port := basePort
	for _, def := range defs {
		if len(reg.ModuleTools(def.Key)) == 0 {
			continue
		}
		port++
		st := startOne(def, reg, chatModel, host, port, registryURL, heartbeat)
		if st == nil {
			continue
		}
		started = append(started, st)
		urls[def.Key] = fmt.Sprintf("http://%s:%d", host, port)
	}
	return started, urls
}

// StartOne 在独立进程中只启动一个模块 Agent（供 agentd 使用）
func StartOne(reg *apitools.Registry, chatModel model.ToolCallingChatModel, name, host string, port int, registryURL string, heartbeat time.Duration) (*Started, string, bool) {
	def, ok := moduleagents.Get(name)
	if !ok || len(reg.ModuleTools(def.Key)) == 0 {
		return nil, "", false
	}
	st := startOne(def, reg, chatModel, host, port, registryURL, heartbeat)
	if st == nil {
		return nil, "", false
	}
	return st, fmt.Sprintf("http://%s:%d", host, port), true
}

func startOne(def moduleagents.Definition, reg *apitools.Registry, chatModel model.ToolCallingChatModel, host string, port int, registryURL string, heartbeat time.Duration) *Started {
	addr := fmt.Sprintf("%s:%d", host, port)
	url := fmt.Sprintf("http://%s:%d", host, port)

	card := buildCard(def, reg, url)
	executor := NewExecutor(def, reg, chatModel)
	server := NewServer(card, executor, addr)
	if err := server.Start(); err != nil {
		logx.Errorf("[A2A] 启动模块 Agent [%s] 失败: %v", def.Key, err)
		return nil
	}

	reporter := registry.NewReporter(registryURL, registry.Registration{
		Name:        def.Key,
		URL:         url,
		Description: def.Description,
		Skills:      toRegistrySkills(card.Skills),
		Interval:    int(heartbeat / time.Second),
	}, heartbeat)
	reporter.Start()

	return &Started{Server: server, Reporter: reporter}
}

func buildCard(def moduleagents.Definition, reg *apitools.Registry, url string) AgentCard {
	routes := reg.RoutesOfModule(def.Key)
	skills := make([]Skill, 0, len(routes))
	for _, rt := range routes {
		skills = append(skills, Skill{
			ID:          rt.ToolName,
			Name:        rt.ToolName,
			Description: rt.Summary,
			Tags:        []string{def.Key},
		})
	}
	return AgentCard{
		Name:               def.Name,
		Description:        def.Description,
		URL:                url,
		Version:            "1.0.0",
		DefaultInputModes:  []string{"text"},
		DefaultOutputModes: []string{"text"},
		Capabilities: AgentCapabilities{
			Streaming:              true,
			StateTransitionHistory: true,
			SupportedInterfaces:    []string{"a2a", "jsonrpc"},
			PreferredTransport:     "jsonrpc",
		},
		Skills: skills,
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
