package ctxdata

import "context"

// GetUserId 从context中获取用户ID
func GetUserId(ctx context.Context) int64 {
	val := ctx.Value("userId")
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	case int:
		return int64(v)
	default:
		return 0
	}
}

// GetUserType 从context中获取用户类型
func GetUserType(ctx context.Context) int {
	val := ctx.Value("userType")
	if val == nil {
		return 0
	}
	switch v := val.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case int64:
		return int(v)
	default:
		return 0
	}
}
