package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestLoadAigcYAML(t *testing.T) {
	var c Config
	conf.MustLoad("../../etc/aigc.yaml", &c)

	if c.API.Gateway == "" {
		t.Fatal("API.Gateway should be set")
	}
	if !c.API.Mock {
		t.Fatal("API.Mock should default to true in yaml")
	}
	if !c.AI.Mock {
		t.Fatal("AI.Mock should be true in yaml for offline run")
	}
	if len(c.MCP) == 0 {
		t.Fatal("MCP servers should be loaded from yaml")
	}
	fetch, ok := c.MCP["fetch"]
	if !ok || fetch.Command == "" {
		t.Fatalf("fetch MCP server not parsed: %+v", c.MCP)
	}
	if _, ok := c.MCP["alphavantage"]; !ok {
		t.Fatal("alphavantage example MCP server missing")
	}
}
