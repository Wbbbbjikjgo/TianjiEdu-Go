package core

import (
	"context"
	"testing"
)

func TestSlotFiller(t *testing.T) {
	slots := NewSlotFiller().Fill("帮我买课程123，再查订单456，要有免费的")
	if v, _ := slots["courseId"].(int64); v != 123 {
		t.Fatalf("courseId = %v, want 123", slots["courseId"])
	}
	if v, _ := slots["orderId"].(int64); v != 456 {
		t.Fatalf("orderId = %v, want 456", slots["orderId"])
	}
	if free, _ := slots["free"].(bool); !free {
		t.Fatalf("free = %v, want true", slots["free"])
	}
}

func TestIntentEval(t *testing.T) {
	cases := map[string]string{
		"推荐Go课程":   "course_query",
		"查课程详情":    "course_detail",
		"我的订单":     "order_query",
		"我要买课程123": "order_create",
		"学习进度":     "learning_progress",
		"查题目":      "exam_query",
		"有没有优惠券":   "coupon_query",
		"发送短信":     "message_send",
		"查角色":      "role_query",
		"我的信息":     "user_info",
		"搜索Go课程":   "search_course",
		"你好":       "general_qa",
	}
	for q, want := range cases {
		if got := ruleRecognize(q).Intent; got != want {
			t.Errorf("%q => %s, want %s", q, got, want)
		}
	}
}

func TestKnowledgeIntent(t *testing.T) {
	r := NewIntentRecognizer(nil)
	for _, q := range []string{"怎么退款", "平台介绍靠谱吗", "客服联系方式"} {
		if got := r.Recognize(context.Background(), q).Intent; got != "knowledge_query" {
			t.Errorf("%q => %s, want knowledge_query", q, got)
		}
	}
	if got := r.Recognize(context.Background(), "我要买课程123").Intent; got == "knowledge_query" {
		t.Errorf("order_create should not be overridden to knowledge_query")
	}
}
