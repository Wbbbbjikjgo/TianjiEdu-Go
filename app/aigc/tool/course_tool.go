package tool

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// CourseTool 课程查询工具 - 供AI Agent调用查询课程信息
type CourseTool struct {
	queryCourseFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)
}

// CourseQueryParams 课程查询参数
type CourseQueryParams struct {
	Keyword  string `json:"keyword,omitempty" jsonschema:"description=搜索关键词,课程名称关键字"`
	Category string `json:"category,omitempty" jsonschema:"description=课程分类名称"`
	Free     *bool  `json:"free,omitempty" jsonschema:"description=是否免费课程"`
	PageSize int    `json:"page_size,omitempty" jsonschema:"description=返回数量,默认5"`
}

// CourseQueryResult 课程查询结果
type CourseQueryResult struct {
	Courses []CourseInfo `json:"courses"`
	Total   int          `json:"total"`
}

// CourseInfo 课程简要信息
type CourseInfo struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CoverUrl      string `json:"coverUrl"`
	Price         int    `json:"price"`
	Free          int    `json:"free"`
	Score         int    `json:"score"`
	SectionNum    int    `json:"sectionNum"`
	MediaDuration int    `json:"mediaDuration"`
}

// NewCourseTool 创建课程查询工具
func NewCourseTool(queryFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)) tool.InvokableTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "query_courses",
			Desc: "查询课程信息，支持按关键词搜索、按分类筛选、按是否免费筛选。当用户询问课程推荐、课程搜索、有什么课程等问题时调用此工具。",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"keyword": {
					Type: schema.String,
					Desc: "搜索关键词，课程名称关键字",
				},
				"category": {
					Type: schema.String,
					Desc: "课程分类名称",
				},
				"free": {
					Type: schema.Boolean,
					Desc: "是否只看免费课程",
				},
				"page_size": {
					Type: schema.Integer,
					Desc: "返回数量，默认5",
				},
			}),
		},
		func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error) {
			if params.PageSize <= 0 {
				params.PageSize = 5
			}
			return queryFn(ctx, params)
		},
	)
}

// QueryCoursesFromDB 默认的课程查询实现（由service层注入实际DB查询）
func QueryCoursesFromDB(queryFn func(ctx context.Context, params *CourseQueryParams) (*CourseQueryResult, error)) tool.InvokableTool {
	return NewCourseTool(queryFn)
}

