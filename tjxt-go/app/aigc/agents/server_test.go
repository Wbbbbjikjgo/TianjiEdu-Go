package agents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/mockmodel"
	"tjxt/app/aigc/moduleagents"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	reg := apitools.NewRegistry(apitools.NewExecutor("", true))
	def, ok := moduleagents.Get("course")
	if !ok {
		t.Fatal("course definition not found")
	}
	card := buildCard(def, reg, "http://localhost")
	return NewServer(card, NewExecutor(def, reg, mockmodel.New()), "")
}

func TestAgentCardCORSAndOptions(t *testing.T) {
	s := newTestServer(t)

	// OPTIONS 预检必须 204 且带 CORS 头，否则浏览器拉不到 agent-card.json
	req := httptest.NewRequest(http.MethodOptions, "/.well-known/agent-card.json", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("options status=%d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatalf("missing CORS header: %v", rec.Header())
	}

	// GET 名片
	req = httptest.NewRequest(http.MethodGet, "/.well-known/agent-card.json", nil)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("card status=%d", rec.Code)
	}
	var card AgentCard
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil {
		t.Fatalf("decode card: %v", err)
	}
	if !card.Capabilities.Streaming {
		t.Fatalf("streaming should be true in capabilities: %+v", card.Capabilities)
	}
	if card.Capabilities.PreferredTransport != "jsonrpc" {
		t.Fatalf("bad preferred transport: %+v", card.Capabilities)
	}
}

func TestNonPostReturnsJSONRPCError405(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", rec.Code)
	}
	var resp JSONRPCResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("expected jsonrpc error body, got %q: %v", rec.Body.String(), err)
	}
	if resp.Error == nil || resp.Error.Code != -32600 {
		t.Fatalf("bad rpc error: %+v", resp)
	}
}

func TestMessageStreamEmitsSSEAndReusesContextID(t *testing.T) {
	s := newTestServer(t)
	body := `{"jsonrpc":"2.0","id":"1","method":"message/stream","params":{
		"contextId":"ctx-abc",
		"message":{"role":"user","messageId":"msg-1","parts":[{"kind":"text","text":"查询课程"}]}
	}}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("content-type=%q", ct)
	}
	out := rec.Body.String()
	for _, want := range []string{"event: status-update", TaskStateSubmitted, TaskStateWorking, "artifact-update", TaskStateCompleted} {
		if !strings.Contains(out, want) {
			t.Fatalf("SSE missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, `"contextId":"ctx-abc"`) {
		t.Fatalf("contextId not reused from params:\n%s", out)
	}
	if strings.Contains(out, "msg-1") {
		t.Fatalf("contextId must not use messageId:\n%s", out)
	}
}

func TestMessageStreamDisabledReturnsMethodNotFound(t *testing.T) {
	s := newTestServer(t)
	s.card.Capabilities.Streaming = false
	body := `{"jsonrpc":"2.0","id":"1","method":"message/stream","params":{"message":{"role":"user","parts":[{"kind":"text","text":"hi"}]}}}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var resp JSONRPCResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("body=%q err=%v", rec.Body.String(), err)
	}
	if resp.Error == nil || resp.Error.Code != -32601 {
		t.Fatalf("expected -32601, got %+v", resp)
	}
}
