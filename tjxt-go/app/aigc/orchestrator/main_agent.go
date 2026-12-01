package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"tjxt/app/aigc/core"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// 意图 → 逻辑 Agent key（对齐 SmartVoyage router 的 intent_to_agent）
var intentAgent = map[string]string{
	"course_query":      "course",
	"course_detail":     "course",
	"course_category":   "course",
	"order_query":       "trade",
	"order_create":      "trade",
	"learning_progress": "learning",
	"exam_query":        "exam",
	"coupon_query":      "promotion",
	"remark_liked":      "remark",
	"search_course":     "search",
	"user_info":         "user",
	"role_query":        "auth",
	"message_send":      "message",
	"knowledge_query":   "knowledge",
}

// Result 主 Agent 结果
type Result struct {
	Answer  string `json:"answer"`
	Agent   string `json:"agent"`
	Intent  string `json:"intent"`
	Found   bool   `json:"found"`
	Summary string `json:"summary,omitempty"`
}

// MainAgent 主 Agent：意图识别 → 发现远程 Agent → A2A 调用（对齐完整 A2A 编排）
type MainAgent struct {
	chatModel model.ToolCallingChatModel
	intent    *core.IntentRecognizer
	slots     *core.SlotFiller
	ctxmgr    *core.ContextManager
	dir       *Directory
	// Persist 可选：将对话持久化（如写入 MongoDB）
	Persist func(convId, question, answer string)
}

// Reset 清空会话上下文
func (m *MainAgent) Reset(convId string) { m.ctxmgr.Reset(convId) }

func NewMainAgent(chatModel model.ToolCallingChatModel, dir *Directory) *MainAgent {
	return &MainAgent{
		chatModel: chatModel,
		intent:    core.NewIntentRecognizer(chatModel),
		slots:     core.NewSlotFiller(),
		ctxmgr:    core.NewContextManager(),
		dir:       dir,
	}
}

// Handle 处理一次对话
func (m *MainAgent) Handle(ctx context.Context, convId string, userID int64, question string) Result {
	m.ctxmgr.AddMessage(convId, "user", question)
	ir := m.intent.Recognize(ctx, question)

	key := intentAgent[ir.Intent]
	var answer, agent = "", "general"

	if key != "" {
		if url, ok := m.dir.Resolve(ctx, key); ok {
			if text, err := Call(ctx, url, question); err == nil && strings.TrimSpace(text) != "" {
				answer, agent = text, key
			}
		}
	}
	if answer == "" {
		answer = m.general(ctx, convId)
		agent = "general"
	}

	m.ctxmgr.AddMessage(convId, "assistant", answer)
	if m.Persist != nil && answer != "" {
		m.Persist(convId, question, answer)
	}
	return Result{Answer: answer, Agent: agent, Intent: ir.Intent, Found: key != ""}
}

// general 通用对话（无对应 Agent 时由主 Agent 的大模型直接回答）
func (m *MainAgent) general(ctx context.Context, convId string) string {
	if m.chatModel == nil {
		return "我是天机学堂智能助手，可以帮你查课程、订单、学习进度、优惠券等。"
	}
	msgs := []*schema.Message{schema.SystemMessage(
		"你是天机学堂的AI助手“小天”，友好专业。可帮用户查询课程、订单、学习进度、考试题目、优惠券等；涉及下单/支付/短信等敏感操作需先确认。简洁中文回答。",
	)}
	for _, mm := range m.ctxmgr.Messages(convId, 8) {
		role, _ := mm["role"].(string)
		content, _ := mm["content"].(string)
		if content == "" {
			continue
		}
		if role == "assistant" {
			msgs = append(msgs, schema.AssistantMessage(content, nil))
		} else {
			msgs = append(msgs, schema.UserMessage(content))
		}
	}
	resp, err := m.chatModel.Generate(ctx, msgs)
	if err != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
		return fmt.Sprintf("暂时无法回答：%v", err)
	}
	return resp.Content
}
