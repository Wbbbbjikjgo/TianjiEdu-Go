package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tjxt/app/aigc/rpc/internal/svc"
	pb "tjxt/rpc/aigc"
)

// RPC 的 ChatText 必须调用 aigc-api 的对话编排入口（与前端同一条主 Agent 链路），
// 而不是自己 new 一个 ChatModel/Agent。
func TestChatTextCallsApiOrchestrate(t *testing.T) {
	var gotPath string
	var gotUser string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotUser = r.Header.Get("user-info")
		var req apiChatReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Question == "" {
			t.Errorf("empty question")
		}
		_ = json.NewEncoder(w).Encode(apiChatResp{
			Answer:         "这是主Agent的回答",
			ConversationID: req.ConversationID,
			Agent:          "main_react",
			Intent:         "course",
		})
	}))
	defer srv.Close()

	l := NewAigcServiceServer(&svc.ServiceContext{
		ApiBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	})
	resp, err := l.ChatText(context.Background(), &pb.ChatReq{
		Question: "帮我查课程", UserId: 123, ConversationId: "conv-1",
	})
	if err != nil {
		t.Fatalf("ChatText: %v", err)
	}
	if gotPath != "/a2a/orchestrate" {
		t.Fatalf("expected to call api orchestrator, got path %q", gotPath)
	}
	if gotUser != "123" {
		t.Fatalf("user-info not forwarded: %q", gotUser)
	}
	if resp.Answer != "这是主Agent的回答" || resp.ConversationId != "conv-1" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
}
