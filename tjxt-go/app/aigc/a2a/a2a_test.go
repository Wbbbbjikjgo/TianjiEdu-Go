package a2a

import (
	"context"
	"testing"

	a2askill "tjxt/app/aigc/skill"
)

func TestAgentMissingParams(t *testing.T) {
	a := NewAgent("CourseAgent", "test", "1.0.0")
	a.Register(&ToolSpec{Name: "get_course_info", Required: []string{"courseId"}}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"courseId": pInt64(p, "courseId")}, nil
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

func TestChartAgent(t *testing.T) {
	reg := NewRegistry()
	buildChartAgent(reg, "http://x")
	res := reg.Invoke(context.Background(), "chart", Task{Skill: "generate_chart", Parameters: map[string]any{
		"chart_type": "bar", "title": "销量", "labels": []any{"A", "B"}, "values": []any{1.0, 2.0},
	}})
	if !res.Success {
		t.Fatalf("chart failed: %+v", res)
	}
	data, _ := res.Data.(map[string]any)
	if data["imageUrl"] == "" || data["echarts"] == nil {
		t.Fatalf("unexpected chart result: %#v", res.Data)
	}
}

func TestSkillAgentSync(t *testing.T) {
	a2askill.InitManager(t.TempDir())
	reg := NewRegistry()
	buildSkillAgent(reg, "http://x")
	res := reg.Invoke(context.Background(), "skill", Task{Skill: "sync_skills", Parameters: map[string]any{}})
	if !res.Success {
		t.Fatalf("skill sync failed: %+v", res)
	}
}
