package registry

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 注册时只给 name+url，注册中心去拉 AgentCard，用卡里的 description/skills 落库。
func TestRegisterEnrichesFromAgentCard(t *testing.T) {
	card := `{"name":"CourseAgent","description":"card-desc","skills":[{"id":"course_GET_courses_page","name":"course_GET_courses_page","description":"分页查询课程","tags":["course"]}]}`
	agentSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/agent-card.json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(card))
			return
		}
		http.NotFound(w, r)
	}))
	defer agentSrv.Close()

	s := NewServer(90 * time.Second)

	body := `{"name":"course","url":"` + agentSrv.URL + `"}`
	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("register status=%d body=%s", rec.Code, rec.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodGet, "/.well-known/agents", nil)
	rec2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec2, req2)

	var entries []AgentEntry
	if err := json.Unmarshal(rec2.Body.Bytes(), &entries); err != nil {
		t.Fatalf("decode agents: %v body=%s", err, rec2.Body.String())
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(entries))
	}
	e := entries[0]
	if e.Name != "course" || e.Description != "card-desc" {
		t.Fatalf("unexpected entry: %+v", e)
	}
	if len(e.Skills) != 1 || e.Skills[0].ID != "course_GET_courses_page" {
		t.Fatalf("skills not taken from agent card: %+v", e.Skills)
	}
}
