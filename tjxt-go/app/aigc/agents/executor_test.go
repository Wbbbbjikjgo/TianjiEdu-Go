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

func TestParseJSON(t *testing.T) {
	var out struct {
		Action string         `json:"action"`
		Skill  string         `json:"skill"`
		Params map[string]any `json:"params"`
	}
	raw := "```json\n{\"action\":\"call\",\"skill\":\"get_course_info\",\"params\":{\"courseId\":123}}\n```"
	if !parseJSON(raw, &out) {
		t.Fatal("should parse fenced json")
	}
	if out.Skill != "get_course_info" || out.Params["courseId"] != float64(123) {
		t.Fatalf("unexpected parse: %+v", out)
	}
	if parseJSON("不是json", &out) {
		t.Fatal("invalid json should fail")
	}
}
