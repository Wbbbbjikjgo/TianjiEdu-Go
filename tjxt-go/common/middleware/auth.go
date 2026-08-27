package middleware

import (
	"context"
	"net/http"
	"strings"

	"tjxt/common/core/errorx"
	"tjxt/common/core/response"

	"github.com/golang-jwt/jwt/v5"
)

// JWT 认证中间件
type AuthMiddleware struct {
	Secret string
}

func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{Secret: secret}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 从Header获取token
		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			tokenStr = r.Header.Get("token")
		}
		if tokenStr == "" {
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "请先登录")
			return
		}

		// 去掉Bearer前缀
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		// 解析token
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return []byte(m.Secret), nil
		})
		if err != nil || !token.Valid {
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "登录已过期，请重新登录")
			return
		}

		// 将claims放入context
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.FailWithCode(w, r, errorx.CodeUnauthorized, "无效的token")
			return
		}

		// 将用户信息写入request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "userId", claims["userId"])
		ctx = context.WithValue(ctx, "userType", claims["type"])
		next(w, r.WithContext(ctx))
	}
}
