package orchestrator

import (
	"testing"

	"tjxt/app/aigc/core"
)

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
