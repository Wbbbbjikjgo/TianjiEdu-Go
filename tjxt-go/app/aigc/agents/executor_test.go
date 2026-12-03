package agents

import "testing"

func TestHasConfirmMarker(t *testing.T) {
	if !hasConfirmMarker("用户: 帮我买课程123\n助手: 请确认\n用户: 确认\n[用户已确认该操作，可以执行]") {
		t.Fatal("marker should be detected")
	}
	if hasConfirmMarker("用户: 帮我买课程123") {
		t.Fatal("plain text should not be treated as confirm")
	}
}
