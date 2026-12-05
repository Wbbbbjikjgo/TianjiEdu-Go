package registry

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 注册中心必须直接使用 Reporter 上报的 Registration（含 description/skills），
// 不允许再去请求 AgentCard（每个心跳都会多一次远端请求）。
func TestRegisterUsesReportedRegistrationDirectly(t *testing.T) {
	// 该服务如果被访问则说明注册中心又去回拉 AgentCard 了。
	agentSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("registry must not fetch agent card, got request %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	defer agentSrv.Close()

	s := NewServer(90 * time.Second)

	body := `{
		"name":"course",
		"url":"` + agentSrv.URL + `",
		"description":"课程模块能力",
		"skills":[{"id":"course_GET_courses_page","name":"分页查询课程","description":"分页查询课程","tags":["course"]}]
	}`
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
	if e.Name != "course" || e.Description != "课程模块能力" {
		t.Fatalf("unexpected entry: %+v", e)
	}
	if len(e.Skills) != 1 || e.Skills[0].ID != "course_GET_courses_page" {
		t.Fatalf("skills should come from registration: %+v", e.Skills)
	}
}
