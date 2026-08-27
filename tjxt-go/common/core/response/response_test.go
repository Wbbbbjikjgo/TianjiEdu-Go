package response

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOk(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Set("requestId", "test-123")

	Ok(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 得到 %d", w.Code)
	}
}

func TestOkWithData(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Set("requestId", "test-123")

	data := map[string]string{"name": "test"}
	OkWithData(w, r, data)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 得到 %d", w.Code)
	}
}

func TestFail(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Set("requestId", "test-123")

	Fail(w, r, "测试错误")

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 得到 %d", w.Code)
	}
}

func TestOkPage(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	r.Header.Set("requestId", "test-123")

	list := []string{"item1", "item2"}
	OkPage(w, r, 10, 5, list)

	if w.Code != http.StatusOK {
		t.Errorf("期望状态码 200, 得到 %d", w.Code)
	}
}
