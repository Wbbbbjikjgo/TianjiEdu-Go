package apitools

import (
	"encoding/json"
	"net/http"
	"testing"
)

// 后端有些接口要求顶层 JSON 数组（如批量保存题目关联），
// buildRequest 应把该参数留给 Execute 单独序列化，而不是包成 {"items":[...]}。
func TestBuildRequestRawBodyArray(t *testing.T) {
	r := withRawBody(newRoute("exam", http.MethodPost, "/question-biz/list", "批量保存题目关联", "write",
		b("items", "array", "条目", true, "")), "items")

	path, query, body, err := buildRequest(r, map[string]any{
		"items": []any{
			map[string]any{"bizId": 1, "questionId": 2},
		},
	})
	if err != nil {
		t.Fatalf("buildRequest: %v", err)
	}
	if path != "/question-biz/list" || len(query) != 0 {
		t.Fatalf("unexpected path/query: %s %v", path, query)
	}
	if body != nil {
		t.Fatalf("raw body should not be wrapped into map: %v", body)
	}
	raw, err := json.Marshal([]any{map[string]any{"bizId": 1, "questionId": 2}})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `[{"bizId":1,"questionId":2}]` {
		t.Fatalf("unexpected raw array: %s", raw)
	}
}
