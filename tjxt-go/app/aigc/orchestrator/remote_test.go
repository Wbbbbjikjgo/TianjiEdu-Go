package orchestrator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tjxt/app/aigc/agents"
	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/mockmodel"
	"tjxt/app/aigc/moduleagents"
)

// 主 Agent 的模块工具应优先按注册中心里的 URL 直接请求 Agent（A2A message/send）。
func TestModuleToolCallsRemoteURL(t *testing.T) {
	agentSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req agents.JSONRPCRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		task := &agents.Task{
			ID: "1",
			Status: agents.TaskStatus{
				State:   "completed",
				Message: &agents.Message{Role: "agent", Parts: []agents.Part{{Kind: "text", Text: "REMOTE_OK"}}},
			},
			Artifacts: []agents.Artifact{{Name: "result", Parts: []agents.Part{{Kind: "text", Text: "REMOTE_OK"}}}},
		}
		_ = json.NewEncoder(w).Encode(agents.JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: task})
	}))
	defer agentSrv.Close()

	def, ok := moduleagents.Get("course")
	if !ok {
		t.Fatal("course definition not found")
	}
	reg := apitools.NewRegistry(apitools.NewExecutor("", true))
	dir := NewDirectory("", map[string]string{"course": agentSrv.URL})
	mt := newModuleTool(def, reg, mockmodel.New(), dir)

	ans, err := mt.InvokableRun(context.Background(), `{"instruction":"帮我查Go课程"}`)
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	if !strings.Contains(ans, "REMOTE_OK") {
		t.Fatalf("expected remote URL result, got %q", ans)
	}
}
