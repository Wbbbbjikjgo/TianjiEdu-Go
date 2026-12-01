package orchestrator

import (
	"testing"

	"tjxt/app/aigc/core"
)

func TestLooksLikeInterrupt(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"要执行「place_order」还需要以下信息：课程ID。请补充后我再继续。", true},
		{"属于敏感操作，请确认是否继续（回复“确认”）。", true},
		{"课程《Go》价格 99 元，讲师张三。", false},
		{"", false},
	}
	for _, c := range cases {
		if got := looksLikeInterrupt(c.text); got != c.want {
			t.Errorf("looksLikeInterrupt(%q)=%v want %v", c.text, got, c.want)
		}
	}
}

func TestRouteAgentResume(t *testing.T) {
	sess := &core.Session{Agent: "course", Pending: true}

	// 用户补充参数（无明确意图）→ 续接到上一轮 Agent
	if key, resume := routeAgent("", sess, "123", true); !resume || key != "course" {
		t.Fatalf("supplement resume: key=%q resume=%v", key, resume)
	}
	// 用户确认敏感操作（意图识别为 general）→ 续接
	if key, resume := routeAgent("", sess, "确认", true); !resume || key != "course" {
		t.Fatalf("confirm resume: key=%q resume=%v", key, resume)
	}
	// 非 pending 时正常按意图路由
	if key, resume := routeAgent("trade", sess, "确认", false); resume || key != "trade" {
		t.Fatalf("normal route: key=%q resume=%v", key, resume)
	}
}

func TestIsConfirm(t *testing.T) {
	for _, s := range []string{"确认", "确定", "好的", "继续", "ok", "yes", "确认下单"} {
		if !core.IsConfirm(s) {
			t.Errorf("IsConfirm(%q) should be true", s)
		}
	}
	for _, s := range []string{"", "查一下课程", "123", "有什么好课程", "可以查课程吗"} {
		if core.IsConfirm(s) {
			t.Errorf("IsConfirm(%q) should be false", s)
		}
	}
}
