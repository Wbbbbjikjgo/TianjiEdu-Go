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
	ctxmgr    *core.ContextManager
	dir       *Directory
	// Persist 可选：将对话持久化（如写入 MongoDB）
	Persist func(convId, question, answer string)
}

// Reset 清空会话上下文
func (m *MainAgent) Reset(convId string) { m.ctxmgr.Reset(convId) }

func NewMainAgent(chatModel model.ToolCallingChatModel, dir *Directory, ctxmgr *core.ContextManager) *MainAgent {
	if ctxmgr == nil {
		ctxmgr = core.NewContextManager()
	}
	return &MainAgent{
		chatModel: chatModel,
		intent:    core.NewIntentRecognizer(chatModel),
		ctxmgr:    ctxmgr,
		dir:       dir,
	}
}

// Handle 处理一次对话
func (m *MainAgent) Handle(ctx context.Context, convId string, userID int64, question string) Result {
	m.ctxmgr.AddMessage(convId, "user", question)
	sess := m.ctxmgr.GetOrCreate(convId)
	wasPending := sess.Pending

	ir := m.intent.Recognize(ctx, question)
	// 上一轮在等待补充/确认时，把追问路由回同一个 Agent（无状态远程 Agent 需要带上历史）
	key, resume := routeAgent(intentAgent[ir.Intent], sess, question, wasPending)

	var answer, agent = "", "general"
	if key != "" {
		agentText := question
		if resume {
			agentText = m.historyText(convId)
			// 显式确认标记：远程 Agent 据此对敏感工具放行 confirm
			if core.IsConfirm(question) {
				agentText += "\n[用户已确认该操作，可以执行]"
			}
		}
		if url, ok := m.dir.Resolve(ctx, key); ok {
			if text, err := Call(ctx, url, agentText, userID); err == nil && strings.TrimSpace(text) != "" {
				answer, agent = text, key
			}
		}
	}
	if answer == "" {
		answer = m.general(ctx, convId)
		agent = "general"
	}

	m.ctxmgr.AddMessage(convId, "assistant", answer)

	sess = m.ctxmgr.GetOrCreate(convId)
	sess.Intent = ir.Intent
	sess.Agent = agent
	sess.Pending = agent != "general" && looksLikeInterrupt(answer)
	m.ctxmgr.Save(sess)

	if m.Persist != nil && answer != "" {
		m.Persist(convId, question, answer)
	}
	return Result{Answer: answer, Agent: agent, Intent: ir.Intent, Found: key != ""}
}

// routeAgent 计算目标 Agent；上一轮 pending 时把补充/确认续接到同一 Agent
func routeAgent(intentKey string, sess *core.Session, question string, wasPending bool) (key string, resume bool) {
	key = intentKey
	resume = wasPending && sess != nil && sess.Agent != "" && (key == "" || core.IsConfirm(question))
	if resume {
		key = sess.Agent
	}
	return key, resume
}

// historyText 把最近对话拼成一段文本，供无状态远程 Agent 续接追问
func (m *MainAgent) historyText(convId string) string {
	var sb strings.Builder
	for _, mm := range m.ctxmgr.Messages(convId, 8) {
		role, _ := mm["role"].(string)
		content, _ := mm["content"].(string)
		if strings.TrimSpace(content) == "" {
			continue
		}
		if role == "assistant" {
			sb.WriteString("助手: " + content + "\n")
		} else {
			sb.WriteString("用户: " + content + "\n")
		}
	}
	return sb.String()
}

// looksLikeInterrupt 判断 Agent 回复是否是追问/待确认，需要下一轮续接到同一 Agent
func looksLikeInterrupt(text string) bool {
	for _, kw := range []string{"请确认", "回复“确认”", "还需要", "请补充", "缺少"} {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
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
