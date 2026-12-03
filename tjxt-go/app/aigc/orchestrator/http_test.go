package orchestrator

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func postJSON(t *testing.T, h http.HandlerFunc, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// HTTP 全链路：首次返回 slotFill，回填 slots 后 resume 得到答案。
func TestChatHTTPSlotFillThenResume(t *testing.T) {
	main, _ := newChain(t)
	h := Chat(main)

	rec := postJSON(t, h, map[string]any{"question": "查一下我的学习进度"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var first map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	fill, ok := first["slotFill"].(map[string]any)
	if !ok {
		t.Fatalf("expected slotFill, got %s", rec.Body.String())
	}
	fields, _ := fill["fields"].([]any)
	if len(fields) == 0 {
		t.Fatalf("expected popup fields, got %s", rec.Body.String())
	}
	convID, _ := first["conversationId"].(string)

	// 前端弹窗回填后提交
	rec2 := postJSON(t, h, map[string]any{
		"question":       "已补充",
		"conversationId": convID,
		"slots":          map[string]any{"courseId": 1},
	})
	var second map[string]any
	if err := json.Unmarshal(rec2.Body.Bytes(), &second); err != nil {
		t.Fatalf("decode2: %v body=%s", err, rec2.Body.String())
	}
	if second["slotFill"] != nil {
		t.Fatalf("should not ask again: %s", rec2.Body.String())
	}
	if ans, _ := second["answer"].(string); !strings.Contains(ans, "Go") {
		t.Fatalf("expected resumed answer, got %s", rec2.Body.String())
	}
}

func TestDemoPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/aigc/demo", nil)
	rec := httptest.NewRecorder()
	DemoPage()(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "slot_fill") || !strings.Contains(body, "submitSlots") {
		t.Fatalf("demo page should implement slot popup + resume, got: %s", body[:200])
	}
}

// SSE 全链路：缺槽时推送 slot_fill 事件。
func TestStreamHTTPEmitsSlotFill(t *testing.T) {
	main, _ := newChain(t)
	h := Stream(main)

	rec := postJSON(t, h, map[string]any{"question": "查一下我的学习进度"})
	body := rec.Body.String()
	if !strings.Contains(body, `"type":"slot_fill"`) {
		t.Fatalf("expected slot_fill SSE event, got: %s", body)
	}
	if !strings.Contains(body, `"fields"`) {
		t.Fatalf("slot_fill should contain fields, got: %s", body)
	}
}
