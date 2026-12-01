package agents

import (
	"fmt"
	"time"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/registry"

	"github.com/cloudwego/eino/components/model"
)

// Started 已启动的 Agent 与其注册上报器
type Started struct {
	Server   *Server
	Reporter *registry.Reporter
}

// StartAll 把 a2a.Runtime 里的每个模块 Agent 暴露成独立 A2A HTTP 服务，并注册到注册中心。
// 返回按 agent key 索引的静态 URL 映射，供 orchestrator 静态回退使用。
func StartAll(runtime *a2a.Runtime, chatModel model.ToolCallingChatModel, host, registryURL string, basePort int, heartbeat time.Duration) ([]*Started, map[string]string) {
	names := runtime.Registry.Names()
	started := make([]*Started, 0, len(names))
	urls := make(map[string]string, len(names))

	for i, key := range names {
		agent, ok := runtime.Registry.Get(key)
		if !ok {
			continue
		}
		port := basePort + i
		addr := fmt.Sprintf("%s:%d", host, port)
		url := fmt.Sprintf("http://%s:%d", host, port)

		card := buildCard(key, agent, url)
		executor := NewExecutor(agent, chatModel, card.Description)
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

		started = append(started, &Started{Server: server, Reporter: reporter})
		urls[key] = url
	}
	return started, urls
}

func buildCard(key string, agent *a2a.BaseAgent, url string) AgentCard {
	specs := agent.Specs()
	skills := make([]Skill, 0, len(specs))
	for _, spec := range specs {
		skills = append(skills, Skill{
			ID:          spec.Name,
			Name:        spec.Name,
			Description: spec.Description,
			Tags:        spec.Tags,
		})
	}
	desc := agent.Description()
	return AgentCard{
		Name:               key,
		Description:        desc,
		URL:                url,
		Version:            agent.Version(),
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
