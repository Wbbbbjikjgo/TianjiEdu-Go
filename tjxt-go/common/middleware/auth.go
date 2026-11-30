package middleware

import (
	"net/http"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/errorx"
	"tjxt/common/core/response"
)

// RequireLogin 对齐 Java LoginAuthInterceptor：
// 网关校验 token 后注入 user-info 头，UserInfo 中间件写入 context；
// 这里检查 context 中是否存在用户，未登录则返回 401。
func RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ctxdata.GetUserId(r.Context()) == 0 {
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "未登录用户无法访问！")
			return
		}
		next(w, r)
	}
}
