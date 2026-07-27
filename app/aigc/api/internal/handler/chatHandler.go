package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"tjxt/app/aigc/agent"
	"tjxt/app/aigc/api/internal/svc"
	"tjxt/app/aigc/model"
	"tjxt/common/core/response"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatReq struct {
	Question       string `json:"question"`
	ConversationId string `json:"conversationId,optional"`
}

type ChatHandler struct {
	svcCtx *svc.ServiceContext
}

func NewChatHandler(svcCtx *svc.ServiceContext) *ChatHandler {
	return &ChatHandler{svcCtx: svcCtx}
}

// Chat AI对话（非流式）
func (h *ChatHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var req ChatReq
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	if req.Question == "" {
		response.Fail(w, r, "问题不能为空")
		return
	}

	conversationId := req.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	ctx := context.Background()

	// 多智能体路由：根据意图分发到对应子智能体（子智能体内部自动管理Redis记忆）
	answer, err := h.dispatchToAgent(ctx, conversationId, req.Question)
	if err != nil {
		response.Fail(w, r, "AI对话失败: "+err.Error())
		return
	}

	// 持久化到MongoDB + 更新会话
	h.saveChatRecord(ctx, conversationId, req.Question, answer)
	h.updateSession(ctx, conversationId, req.Question)

	result := map[string]interface{}{
		"answer":         answer,
		"conversationId": conversationId,
	}
	response.OkWithData(w, r, result)
}

// ChatStream AI对话（流式SSE）
func (h *ChatHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	var req ChatReq
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	// 设置SSE头（CORS 由网关统一处理，这里不再重复设置 Access-Control-Allow-Origin，避免重复头导致浏览器 CORS 拒绝）
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	conversationId := req.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	// 发送conversationId
	idData, _ := json.Marshal(map[string]string{"conversationId": conversationId})
	fmt.Fprintf(w, "data: %s\n\n", string(idData))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	ctx := context.Background()

	// 多智能体流式路由：分发到对应子智能体（子智能体内部自动管理Redis记忆）
	streamCh, err := h.dispatchToAgentStream(ctx, conversationId, req.Question)
	if err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		fmt.Fprintf(w, "data: %s\n\n", string(errData))
		return
	}

	var fullAnswer string
	flush := func() {
		// 客户端断开时 Flush 可能 panic（底层连接已回收），用 recover 保护
		defer func() { _ = recover() }()
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}

	for chunk := range streamCh {
		// 客户端已断开则停止输出
		if r.Context().Err() != nil {
			break
		}
		fullAnswer += chunk
		data, _ := json.Marshal(map[string]string{"content": chunk})
		fmt.Fprintf(w, "data: %s\n\n", string(data))
		flush()
	}

	// 持久化到MongoDB + 更新会话（子智能体已保存Redis记忆）
	if fullAnswer != "" {
		h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
		h.updateSession(ctx, conversationId, req.Question)
	}

	flush()
	fmt.Fprintf(w, "data: [DONE]\n\n")
	flush()
}

// SessionList 获取会话列表
func (h *ChatHandler) SessionList(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("sessions")

	// 查询所有会话（按更新时间倒序）
	opts := options.Find().SetSort(bson.M{"updateTime": -1}).SetLimit(50)
	cursor, err := collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		response.OkWithData(w, r, []interface{}{})
		return
	}
	defer cursor.Close(ctx)

	var sessions []model.Session
	if err := cursor.All(ctx, &sessions); err != nil {
		response.OkWithData(w, r, []interface{}{})
		return
	}

	if sessions == nil {
		sessions = []model.Session{}
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdateTime > sessions[j].UpdateTime
	})

	response.OkWithData(w, r, sessions)
}

// DeleteSession 删除会话
func (h *ChatHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := pathvar.Vars(r)["id"]
	if id == "" {
		response.Fail(w, r, "会话ID不能为空")
		return
	}

	ctx := context.Background()

	// 删除MongoDB会话记录
	collection := h.svcCtx.MongoDB.Collection("sessions")
	collection.DeleteOne(ctx, bson.M{"conversationId": id})

	// 删除聊天记录
	chatCollection := h.svcCtx.MongoDB.Collection("chat_record")
	chatCollection.DeleteOne(ctx, bson.M{"conversationId": id})

	// 删除Redis记忆
	h.svcCtx.RedisMem.ClearMemory(ctx, id)

	response.Ok(w, r)
}

// ===== 多智能体路由 =====

// dispatchToAgent 路由到对应子智能体（非流式）
func (h *ChatHandler) dispatchToAgent(ctx context.Context, conversationId, question string) (string, error) {
	agentType := agent.QuickRoute(question)
	logx.Infof("多智能体路由: %q -> %s", question, agentType)
	switch agentType {
	case agent.AgentTypeRecommend:
		return h.svcCtx.RecommendAgent.Recommend(ctx, conversationId, question)
	case agent.AgentTypeBuy:
		return h.svcCtx.BuyAgent.BuyChat(ctx, conversationId, question)
	default:
		return h.svcCtx.ChatAgent.Chat(ctx, conversationId, question)
	}
}

// dispatchToAgentStream 路由到对应子智能体（流式）
func (h *ChatHandler) dispatchToAgentStream(ctx context.Context, conversationId, question string) (<-chan string, error) {
	agentType := agent.QuickRoute(question)
	logx.Infof("多智能体流式路由: %q -> %s", question, agentType)
	switch agentType {
	case agent.AgentTypeRecommend:
		return h.svcCtx.RecommendAgent.RecommendStream(ctx, conversationId, question)
	case agent.AgentTypeBuy:
		return h.svcCtx.BuyAgent.BuyChatStream(ctx, conversationId, question)
	default:
		return h.svcCtx.ChatAgent.ChatStream(ctx, conversationId, question)
	}
}

// ===== 内部方法 =====

// ChatRecord MongoDB文档结构
type ChatRecord struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	ConversationId string             `bson:"conversationId"`
	Messages       []string           `bson:"messages"`
}

func (h *ChatHandler) saveChatRecord(ctx context.Context, conversationId, question, answer string) {
	collection := h.svcCtx.MongoDB.Collection("chat_record")

	filter := bson.M{"conversationId": conversationId}
	update := bson.M{
		"$push": bson.M{
			"messages": bson.M{
				"$each": []string{question, answer},
			},
		},
	}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 {
		record := ChatRecord{
			ID:             primitive.NewObjectID(),
			ConversationId: conversationId,
			Messages:       []string{question, answer},
		}
		collection.InsertOne(ctx, record)
	}
}

func (h *ChatHandler) updateSession(ctx context.Context, conversationId, question string) {
	collection := h.svcCtx.MongoDB.Collection("sessions")
	now := time.Now().UnixMilli()

	// 截取标题（取前20个字符）
	title := question
	if len([]rune(title)) > 20 {
		title = string([]rune(title)[:20]) + "..."
	}

	filter := bson.M{"conversationId": conversationId}
	update := bson.M{
		"$set": bson.M{
			"updateTime": now,
		},
		"$setOnInsert": bson.M{
			"conversationId": conversationId,
			"title":          title,
			"createTime":     now,
		},
	}

	// upsert 已在新会话时自动创建文档（$setOnInsert），无需再手动 InsertOne，否则会产生重复会话
	opts := options.Update().SetUpsert(true)
	_, _ = collection.UpdateOne(ctx, filter, update, opts)
}

