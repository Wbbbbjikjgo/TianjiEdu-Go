package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"tjxt/app/aigc/api/internal/svc"
	"tjxt/common/core/response"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatReq struct {
	Question       string `json:"question"`
	ConversationId string `json:"conversationId,omitempty"`
}

type ChatHandler struct {
	svcCtx *svc.ServiceContext
}

func NewChatHandler(svcCtx *svc.ServiceContext) *ChatHandler {
	return &ChatHandler{svcCtx: svcCtx}
}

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

	// 生成或使用已有会话ID
	conversationId := req.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	// 从MongoDB加载历史对话
	ctx := context.Background()
	history := h.loadHistory(ctx, conversationId)

	// 构建消息列表
	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, &schema.Message{
		Role:    schema.User,
		Content: req.Question,
	})

	// 调用 Eino ChatModel（DashScope）
	resp, err := h.svcCtx.ChatModel.Generate(ctx, messages)
	if err != nil {
		response.Fail(w, r, "AI对话失败: "+err.Error())
		return
	}

	// 保存对话记录到MongoDB
	h.saveChatRecord(ctx, conversationId, req.Question, resp.Content)

	// 返回结果
	result := map[string]interface{}{
		"answer":         resp.Content,
		"conversationId": conversationId,
	}
	response.OkWithData(w, r, result)
}

func (h *ChatHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	var req ChatReq
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	// 设置SSE头
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	conversationId := req.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	ctx := context.Background()
	history := h.loadHistory(ctx, conversationId)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, &schema.Message{
		Role:    schema.User,
		Content: req.Question,
	})

	// 流式调用
	stream, err := h.svcCtx.ChatModel.Stream(ctx, messages)
	if err != nil {
		fmt.Fprintf(w, "data: {\"error\":\"%s\"}\n\n", err.Error())
		return
	}
	defer stream.Close()

	var fullAnswer string
	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		fullAnswer += chunk.Content
		data, _ := json.Marshal(map[string]string{"content": chunk.Content})
		fmt.Fprintf(w, "data: %s\n\n", string(data))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}

	// 保存完整对话记录
	h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
	fmt.Fprintf(w, "data: [DONE]\n\n")
}

// ChatRecord MongoDB文档结构
type ChatRecord struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	ConversationId string             `bson:"conversationId"`
	Messages       []string           `bson:"messages"`
}

func (h *ChatHandler) loadHistory(ctx context.Context, conversationId string) []*schema.Message {
	collection := h.svcCtx.MongoDB.Collection("chat_record")
	var record ChatRecord
	err := collection.FindOne(ctx, bson.M{"conversationId": conversationId}).Decode(&record)
	if err != nil {
		return nil
	}

	messages := make([]*schema.Message, 0, len(record.Messages))
	for i, msg := range record.Messages {
		role := schema.User
		if i%2 == 1 {
			role = schema.Assistant
		}
		messages = append(messages, &schema.Message{
			Role:    role,
			Content: msg,
		})
	}
	return messages
}

func (h *ChatHandler) saveChatRecord(ctx context.Context, conversationId, question, answer string) {
	collection := h.svcCtx.MongoDB.Collection("chat_record")

	// 尝试更新已有记录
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
		// 创建新记录
		record := ChatRecord{
			ID:             primitive.NewObjectID(),
			ConversationId: conversationId,
			Messages:       []string{question, answer},
		}
		collection.InsertOne(ctx, record)
	}
}

// 确保model包被使用（避免import unused错误）
var _ model.ChatModel
