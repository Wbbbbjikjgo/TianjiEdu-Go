package orchestrator

import (
	"context"
	"strings"
	"testing"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/mockmodel"
	"tjxt/app/aigc/skill"
)

// 验证「没有任何 API Key」时（AI.Mock 使用的内置模拟模型）也能跑通全链路。
func TestOfflineMockModelChain(t *testing.T) {
	mgr := skill.InitManager(t.TempDir())
	exec := apitools.NewExecutor("", true) // 后端接口 mock
	reg := apitools.NewRegistry(exec)

	main := NewMainAgent(context.Background(), MainAgentConfig{
		ChatModel: mockmodel.New(),
		Tools:     reg,
		Skills:    mgr,
		Context:   core.NewContextManager(),
	})

	// 1) 普通查询
	res := main.HandleInput(context.Background(), "offline-1", 1, Input{Question: "帮我查一下Go课程"})
	if res.SlotFill != nil {
		t.Fatalf("unexpected slot fill: %+v", res.SlotFill)
	}
	if res.Agent != "main_react" || strings.TrimSpace(res.Answer) == "" {
		t.Fatalf("expected mock react answer, got agent=%s answer=%q", res.Agent, res.Answer)
	}

	// 2) 缺槽 → 弹窗；补槽后 resume
	r2 := main.HandleInput(context.Background(), "offline-2", 1, Input{Question: "查一下我的学习进度"})
	if r2.SlotFill == nil {
		t.Fatalf("expected slot fill for learning progress, got %+v", r2)
	}
	r3 := main.HandleInput(context.Background(), "offline-2", 1, Input{
		Question: "已补充", Slots: map[string]any{"courseId": int64(1)},
	})
	if r3.SlotFill != nil || strings.TrimSpace(r3.Answer) == "" {
		t.Fatalf("expected resumed answer, got slotFill=%+v answer=%q", r3.SlotFill, r3.Answer)
	}
}
