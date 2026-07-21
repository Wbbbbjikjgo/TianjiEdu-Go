package response

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// R 统一响应结构（严格对齐Java的 R<T>）
type R[T any] struct {
	Code      int    `json:"code"`      // 业务状态码，200-成功，其它-失败
	Msg       string `json:"msg"`       // 响应消息
	Data      T      `json:"data"`      // 响应数据
	RequestID string `json:"requestId"` // 请求追踪ID
}

// PageDTO 分页响应结构（严格对齐Java的 PageDTO<T>）
type PageDTO[T any] struct {
	Total int64 `json:"total"` // 总条数
	Pages int64 `json:"pages"` // 总页码数
	List  []T   `json:"list"`  // 当前页数据
}

const (
	SuccessCode = 200
	FailedCode  = 0
	SuccessMsg  = "OK"
)

// Ok 成功响应（无数据）
func Ok(w http.ResponseWriter, r *http.Request) {
	httpx.OkJson(w, R[any]{
		Code:      SuccessCode,
		Msg:       SuccessMsg,
		Data:      nil,
		RequestID: r.Header.Get("requestId"),
	})
}

// OkWithData 成功响应（带数据）
func OkWithData(w http.ResponseWriter, r *http.Request, data any) {
	httpx.OkJson(w, R[any]{
		Code:      SuccessCode,
		Msg:       SuccessMsg,
		Data:      data,
		RequestID: r.Header.Get("requestId"),
	})
}

// Fail 失败响应
func Fail(w http.ResponseWriter, r *http.Request, msg string) {
	httpx.OkJson(w, R[any]{
		Code:      FailedCode,
		Msg:       msg,
		Data:      nil,
		RequestID: r.Header.Get("requestId"),
	})
}

// FailWithCode 带错误码的失败响应
func FailWithCode(w http.ResponseWriter, r *http.Request, code int, msg string) {
	httpx.OkJson(w, R[any]{
		Code:      code,
		Msg:       msg,
		Data:      nil,
		RequestID: r.Header.Get("requestId"),
	})
}

// OkPage 分页成功响应
func OkPage[T any](w http.ResponseWriter, r *http.Request, total, pages int64, list []T) {
	OkWithData(w, r, PageDTO[T]{
		Total: total,
		Pages: pages,
		List:  list,
	})
}
