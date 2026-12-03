package core

import (
	"context"
	"strings"
	"testing"

	"tjxt/app/aigc/apitools"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// fixedModel 返回固定文本，用于测试 LLM 分支。
type fixedModel struct {
	text  string
	tools []*schema.ToolInfo
}

func (f *fixedModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage(f.text, nil), nil
}
func (f *fixedModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return schema.StreamReaderFromArray([]*schema.Message{schema.AssistantMessage(f.text, nil)}), nil
}
func (f *fixedModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	cp := *f
	cp.tools = tools
	return &cp, nil
}

func TestRecognizeToolsRuleMissing(t *testing.T) {
	r := NewIntentRecognizer(nil)
	r.SetTools(apitools.Catalog())

	// 学习进度需要 courseId，应检测出缺失
	res := r.RecognizeTools(context.Background(), "查一下我的学习进度", nil)
	if len(res.Tools) != 1 {
		t.Fatalf("expected 1 tool, got %+v", res.Tools)
	}
	if res.Tools[0].Tool != "learning_GET_learning_records_course_courseId" {
		t.Fatalf("unexpected tool: %s", res.Tools[0].Tool)
	}
	if len(res.Tools[0].Missing) != 1 || res.Tools[0].Missing[0] != "courseId" {
		t.Fatalf("expected missing courseId, got %v", res.Tools[0].Missing)
	}

	// 补上 courseId 后不再缺失
	res2 := r.RecognizeTools(context.Background(), "查一下我的学习进度", map[string]any{"courseId": int64(1)})
	if len(res2.Tools[0].Missing) != 0 {
		t.Fatalf("expected no missing after fill, got %v", res2.Tools[0].Missing)
	}
}

func TestRecognizeToolsMultiIntent(t *testing.T) {
	llm := &fixedModel{text: `{"tools":[
		{"module":"trade","tool":"trade_GET_orders_page","params":{},"reason":"查订单"},
		{"module":"promotion","tool":"promotion_GET_coupons_list","params":{},"reason":"看优惠券"},
		{"module":"learning","tool":"learning_GET_lessons_page","params":{},"reason":"我的课程"}
	]}`}
	r := NewIntentRecognizer(llm)
	r.SetTools(apitools.Catalog())

	res := r.RecognizeTools(context.Background(), "我买了哪些课，顺便看下我的订单和优惠券", nil)
	if len(res.Tools) != 3 {
		t.Fatalf("expected 3 tools (multi-intent), got %+v", res.Tools)
	}
	if res.Tools[0].Module != "trade" || res.Tools[1].Module != "promotion" || res.Tools[2].Module != "learning" {
		t.Fatalf("unexpected modules: %+v", res.Tools)
	}
}

func TestBuildSlotFields(t *testing.T) {
	fields := BuildSlotFields([]string{"courseId", "status"})
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}
	if fields[0].Label != "课程ID" || fields[0].Example == "" || fields[0].Type != "integer" {
		t.Fatalf("bad field: %+v", fields[0])
	}
	if len(fields[1].Options) == 0 {
		t.Fatalf("status should have options: %+v", fields[1])
	}
	if !strings.Contains(fields[0].Desc, "课程") && !strings.Contains(fields[0].Label, "课程") {
		t.Fatalf("field should describe course: %+v", fields[0])
	}
}
