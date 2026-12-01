package mcp_servers

import "context"

type userIDKey struct{}

// WithUserID 把当前登录用户注入调用上下文，供 MCP 工具自动补全 userId 参数
func WithUserID(ctx context.Context, userID int64) context.Context {
	if userID <= 0 {
		return ctx
	}
	return context.WithValue(ctx, userIDKey{}, userID)
}

// UserIDFrom 读取上下文中的登录用户ID
func UserIDFrom(ctx context.Context) int64 {
	if v, ok := ctx.Value(userIDKey{}).(int64); ok {
		return v
	}
	return 0
}
