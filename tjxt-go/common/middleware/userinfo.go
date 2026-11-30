package middleware

import (
	"context"
	"net/http"
	"strconv"

	"tjxt/pkg/jwtauth"
)

// UserInfo 对齐 Java UserInfoInterceptor：
// 网关校验 token 后会把用户ID写入 user-info 请求头，这里读出并放入 context。
func UserInfo(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uidStr := r.Header.Get(jwtauth.UserHeader)
		if uidStr == "" {
			// 兼容直接携带 X-User-Id 的调试场景
			uidStr = r.Header.Get("X-User-Id")
		}
		if uidStr == "" {
			next(w, r)
			return
		}

		userId, err := strconv.ParseInt(uidStr, 10, 64)
		if err != nil {
			next(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), "userId", userId)
		if token := r.Header.Get(jwtauth.TokenHeader); token != "" {
			ctx = context.WithValue(ctx, "token", token)
		}
		next(w, r.WithContext(ctx))
	}
}
