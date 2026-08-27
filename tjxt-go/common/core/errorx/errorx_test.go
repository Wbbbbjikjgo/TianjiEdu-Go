package errorx

import "testing"

func TestCommonError(t *testing.T) {
	err := NewCommonError(400, "参数错误")
	if err.Code != 400 {
		t.Errorf("期望错误码 400, 得到 %d", err.Code)
	}
	if err.Message != "参数错误" {
		t.Errorf("期望消息 '参数错误', 得到 '%s'", err.Message)
	}
	if err.Error() != "[400] 参数错误" {
		t.Errorf("期望 '[400] 参数错误', 得到 '%s'", err.Error())
	}
}

func TestGetErrorCode(t *testing.T) {
	tests := []struct {
		err      error
		expected int
	}{
		{NewCommonError(500, "内部错误"), 500},
		{NewBadRequestError("参数错误"), 400},
		{NewUnauthorizedError("未登录"), 401},
		{NewForbiddenError("无权限"), 403},
		{NewNotFoundError("不存在"), 404},
	}

	for _, tt := range tests {
		code := GetErrorCode(tt.err)
		if code != tt.expected {
			t.Errorf("期望错误码 %d, 得到 %d", tt.expected, code)
		}
	}
}

func TestGetErrorMessage(t *testing.T) {
	err := NewCommonError(500, "服务器错误")
	msg := GetErrorMessage(err)
	if msg != "服务器错误" {
		t.Errorf("期望 '服务器错误', 得到 '%s'", msg)
	}
}
