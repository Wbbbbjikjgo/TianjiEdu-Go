package a2a

import (
	"context"
	"testing"

	a2askill "tjxt/app/aigc/skill"
)

func TestSlotFiller(t *testing.T) {
	slots := NewSlotFiller().Fill("帮我买课程123，再查订单456，要有免费的")
	if v, _ := slots["courseId"].(int64); v != 123 {
		t.Fatalf("courseId = %v, want 123", slots["courseId"])
	}
	if v, _ := slots["orderId"].(int64); v != 456 {
		t.Fatalf("orderId = %v, want 456", slots["orderId"])
	}
	if free, _ := slots["free"].(bool); !free {
		t.Fatalf("free = %v, want true", slots["free"])
	}
}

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

func TestRouterMissingThenFill(t *testing.T) {
	reg := NewRegistry()
	course := NewAgent("CourseAgent", "test", "1.0.0")
	course.Register(&ToolSpec{Name: "get_course_info", Required: []string{"courseId"}}, func(ctx context.Context, p map[string]any) (any, error) {
		return map[string]any{"courseId": pInt64(p, "courseId")}, nil
	})
	reg.Register("course", course, "http://localhost/a2a/agents/course")

	cm := NewContextManager()
	router := NewRouter(reg, NewIntentRecognizer(nil), NewSlotFiller(), cm, NewAudit(10), NewGuard())

	res := router.Route(context.Background(), "conv-1", "查课程详情", 1, false)
	if len(res.Missing) != 1 || res.Missing[0] != "courseId" {
		t.Fatalf("first turn missing = %v, want [courseId]", res.Missing)
	}

	res2 := router.Route(context.Background(), "conv-1", "123", 1, false)
	if !res2.Success {
		t.Fatalf("second turn should succeed after slot fill: %+v", res2)
	}
	data, ok := res2.Data.(map[string]any)
	if !ok || data["courseId"] != int64(123) {
		t.Fatalf("unexpected data: %#v", res2.Data)
	}
}

func TestAuditMask(t *testing.T) {
	a := NewAudit(10)
	a.Record(AuditRecord{Agent: "message", Skill: "send_sms", Params: map[string]any{"phone": "13800000000", "templateCode": "S1"}})
	recs := a.List(1)
	if len(recs) != 1 {
		t.Fatal("expected one audit record")
	}
	if recs[0].Params["phone"] != "***" {
		t.Fatalf("phone not masked: %v", recs[0].Params["phone"])
	}
}

func TestIsConfirm(t *testing.T) {
	for _, s := range []string{"确认", "确定", "继续", "好的", "yes"} {
		if !IsConfirm(s) {
			t.Fatalf("%q should be confirm", s)
		}
	}
	if IsConfirm("不要") {
		t.Fatal("不要 should not be confirm")
	}
}

func TestIntentEval(t *testing.T) {
	cases := map[string]string{
		"推荐Go课程":   "course_query",
		"查课程详情":    "course_detail",
		"我的订单":     "order_query",
		"我要买课程123": "order_create",
		"学习进度":     "learning_progress",
		"查题目":      "exam_query",
		"有没有优惠券":   "coupon_query",
		"发送短信":     "message_send",
		"查角色":      "role_query",
		"我的信息":     "user_info",
		"搜索Go课程":   "search_course",
		"你好":       "general_qa",
	}
	for q, want := range cases {
		if got := ruleRecognize(q).Intent; got != want {
			t.Errorf("%q => %s, want %s", q, got, want)
		}
	}
}

func TestKnowledgeIntent(t *testing.T) {
	r := NewIntentRecognizer(nil)
	for _, q := range []string{"怎么退款", "平台介绍靠谱吗", "客服联系方式"} {
		if got := r.Recognize(context.Background(), q).Intent; got != "knowledge_query" {
			t.Errorf("%q => %s, want knowledge_query", q, got)
		}
	}
	if got := r.Recognize(context.Background(), "我要买课程123").Intent; got == "knowledge_query" {
		t.Errorf("order_create should not be overridden to knowledge_query")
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
