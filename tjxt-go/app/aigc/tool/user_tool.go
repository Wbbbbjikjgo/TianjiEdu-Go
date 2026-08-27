package tool

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// UserToolParams 用户查询参数
type UserToolParams struct {
	UserID   int64  `json:"user_id,omitempty" jsonschema:"description=用户ID"`
	Username string `json:"username,omitempty" jsonschema:"description=用户名称"`
}

// UserToolResult 用户查询结果
type UserToolResult struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Type     int    `json:"type"`     // 1-学生 2-老师 3-管理员
	Status   int    `json:"status"`   // 1-正常 0-禁用
}

// NewUserTool 创建用户信息查询工具
func NewUserTool(queryFn func(ctx context.Context, params *UserToolParams) (*UserToolResult, error)) tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "query_user",
			Desc: "查询用户信息，包括用户名、用户类型(学生/教师/管理员)等。当需要查看某个用户的详细信息时调用此工具。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"user_id": {
					Type: schema.Integer,
					Desc: "用户ID",
				},
				"username": {
					Type: schema.String,
					Desc: "用户名称",
				},
			}),
		},
		func(ctx context.Context, params *UserToolParams) (*UserToolResult, error) {
			return queryFn(ctx, params)
		},
	)
}
