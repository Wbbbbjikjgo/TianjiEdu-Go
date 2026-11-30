package a2a

import (
	"context"
	"sort"
)

// Registry Agent 注册中心（对应 A2A agent network）
type Registry struct {
	agents map[string]*BaseAgent
	urls   map[string]string
}

func NewRegistry() *Registry {
	return &Registry{agents: make(map[string]*BaseAgent), urls: make(map[string]string)}
}

func (r *Registry) Register(name string, a *BaseAgent, url string) {
	r.agents[name] = a
	r.urls[name] = url
}

func (r *Registry) Get(name string) (*BaseAgent, bool) {
	a, ok := r.agents[name]
	return a, ok
}

func (r *Registry) URL(name string) string { return r.urls[name] }

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.agents))
	for n := range r.agents {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (r *Registry) List() []map[string]any {
	result := make([]map[string]any, 0, len(r.agents))
	for name, a := range r.agents {
		skills := make([]string, 0, len(a.skills))
		for _, s := range a.skills {
			skills = append(skills, s.Name)
		}
		result = append(result, map[string]any{
			"name":        name,
			"agentName":   a.Name(),
			"description": a.Description(),
			"version":     a.Version(),
			"url":         r.urls[name],
			"skills":      skills,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i]["name"].(string) < result[j]["name"].(string)
	})
	return result
}

func (r *Registry) Tools(name string) ([]*ToolSpec, bool) {
	a, ok := r.agents[name]
	if !ok {
		return nil, false
	}
	specs := make([]*ToolSpec, 0, len(a.specs))
	for _, s := range a.specs {
		specs = append(specs, s)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs, true
}

func (r *Registry) Card(name string) (AgentCard, bool) {
	a, ok := r.agents[name]
	if !ok {
		return AgentCard{}, false
	}
	return a.Card(r.urls[name]), true
}

func (r *Registry) Invoke(ctx context.Context, name string, task Task) TaskResult {
	a, ok := r.agents[name]
	if !ok {
		return TaskResult{Success: false, Error: "agent not found: " + name}
	}
	return a.HandleTask(ctx, task)
}
