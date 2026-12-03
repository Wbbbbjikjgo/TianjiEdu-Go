package a2a

import (
	"context"
	"testing"

	"tjxt/app/aigc/apitools"
)

func TestAgentMissingParams(t *testing.T) {
	a := NewAgent("CourseAgent", "test", "1.0.0")
	a.Register(&ToolSpec{Name: "get_course_info", Required: []string{"courseId"}}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"courseId": p["courseId"]}, nil
	})

	res := a.HandleTask(context.Background(), Task{Skill: "get_course_info", Parameters: map[string]any{}})
	if len(res.MissingSlots) != 1 || res.MissingSlots[0] != "courseId" {
		t.Fatalf("missing = %v, want [courseId]", res.MissingSlots)
	}
	if res.Success {
		t.Fatal("expected failure when required param missing")
	}
}

func TestSensitiveRequiresConfirm(t *testing.T) {
	a := NewAgent("TradeAgent", "test", "1.0.0")
	executed := false
	a.Register(&ToolSpec{Name: "place_order", Required: []string{"courseId"}, Sensitive: true}, func(ctx context.Context, p map[string]any) (any, error) {
		executed = true
		return map[string]any{"ok": true}, nil
	})

	res := a.HandleTask(context.Background(), Task{Skill: "place_order", Parameters: map[string]any{"courseId": int64(1)}})
	if !res.NeedConfirm || executed {
		t.Fatalf("expected need-confirm and no execution, got %+v executed=%v", res, executed)
	}

	res2 := a.HandleTask(context.Background(), Task{Skill: "place_order", Parameters: map[string]any{"courseId": int64(1)}, Confirm: true})
	if !res2.Success || !executed {
		t.Fatalf("expected execution after confirm, got %+v", res2)
	}
}

// 每个后端模块 = 一个 Agent，且工具 = 该模块所有 API 路由（mock 执行）。
func TestBuildRuntimeModuleAgents(t *testing.T) {
	exec := apitools.NewExecutor("", true) // mock 模式
	rt := BuildRuntime(exec, "http://localhost:8094")
	if len(rt.Registry.Names()) < 8 {
		t.Fatalf("expected many module agents, got %v", rt.Registry.Names())
	}
	course, ok := rt.Registry.Get("course")
	if !ok {
		t.Fatal("course agent missing")
	}
	if len(course.Specs()) == 0 {
		t.Fatal("course agent should expose its API routes as tools")
	}

	// 调用一个只读接口，应返回 mock 数据
	res := rt.Registry.Invoke(context.Background(), "course", Task{
		Skill:      "course_GET_courses_page",
		Parameters: map[string]any{"pageNo": 1},
	})
	if !res.Success {
		t.Fatalf("invoke course tool failed: %+v", res)
	}
}
