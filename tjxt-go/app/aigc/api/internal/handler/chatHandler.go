package handler

import (
	"context"
	"net/http"
	"sort"
	"time"

	"tjxt/app/aigc/api/internal/svc"
	"tjxt/app/aigc/model"
	"tjxt/app/aigc/orchestrator"
	"tjxt/app/aigc/skill"
	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"
	pbTrade "tjxt/rpc/trade"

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

// Chat 非流式对话：主 Agent 编排（发现并调用远程 A2A Agent）
func (h *ChatHandler) Chat(w http.ResponseWriter, r *http.Request) {
	orchestrator.Chat(h.svcCtx.Orchestrator)(w, r)
}

// ChatStream 流式对话：主 Agent 编排（远程 A2A Agent）
func (h *ChatHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	orchestrator.Stream(h.svcCtx.Orchestrator)(w, r)
}

// SessionList 会话列表
func (h *ChatHandler) SessionList(w http.ResponseWriter, r *http.Request) {
	if h.svcCtx.MongoDB == nil {
		response.OkWithData(w, r, []interface{}{})
		return
	}
	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("sessions")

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

// ChatHistory 会话历史
func (h *ChatHandler) ChatHistory(w http.ResponseWriter, r *http.Request) {
	conversationId := pathvar.Vars(r)["id"]
	if conversationId == "" {
		response.Fail(w, r, "会话ID不能为空")
		return
	}
	if h.svcCtx.MongoDB == nil {
		response.OkWithData(w, r, []interface{}{})
		return
	}
	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("chat_record")

	var record ChatRecord
	if err := collection.FindOne(ctx, bson.M{"conversationId": conversationId}).Decode(&record); err != nil {
		response.OkWithData(w, r, []interface{}{})
		return
	}

	type MsgItem struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	var result []MsgItem
	for i, msg := range record.Messages {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		result = append(result, MsgItem{Role: role, Content: msg})
	}
	if result == nil {
		result = []MsgItem{}
	}
	response.OkWithData(w, r, result)
}

// DeleteSession 删除会话
func (h *ChatHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := pathvar.Vars(r)["id"]
	if id == "" {
		response.Fail(w, r, "会话ID不能为空")
		return
	}
	ctx := context.Background()
	if h.svcCtx.MongoDB != nil {
		h.svcCtx.MongoDB.Collection("sessions").DeleteOne(ctx, bson.M{"conversationId": id})
		h.svcCtx.MongoDB.Collection("chat_record").DeleteOne(ctx, bson.M{"conversationId": id})
	}
	if h.svcCtx.RedisMem != nil {
		h.svcCtx.RedisMem.ClearMemory(ctx, id)
	}
	if h.svcCtx.Orchestrator != nil {
		h.svcCtx.Orchestrator.Reset(id)
	}
	response.Ok(w, r)
}

// CreateOrder 创建订单（AI助手购买，走 Trade RPC）
func (h *ChatHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CourseId int64 `json:"courseId"`
	}
	if err := httpx.Parse(r, &req); err != nil || req.CourseId == 0 {
		response.Fail(w, r, "课程ID不能为空")
		return
	}

	if h.svcCtx.TradeRpc != nil {
		resp, err := h.svcCtx.TradeRpc.PlaceOrder(r.Context(), &pbTrade.PlaceOrderReq{
			UserId:   ctxdata.GetUserId(r.Context()),
			CourseId: req.CourseId,
		})
		if err != nil {
			response.Fail(w, r, "创建订单失败: "+err.Error())
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"orderId": resp.OrderId, "courseName": resp.CourseName, "price": resp.Price, "status": "待支付",
		})
		return
	}

	if h.svcCtx.DB == nil {
		response.Fail(w, r, "数据库未连接，无法创建订单")
		return
	}
	type Course struct {
		ID       int64  `gorm:"column:id"`
		Name     string `gorm:"column:name"`
		CoverUrl string `gorm:"column:cover_url"`
		Price    int    `gorm:"column:price"`
		Free     int    `gorm:"column:free"`
	}
	var course Course
	if err := h.svcCtx.DB.Table("course").Where("id = ? AND deleted = 0", req.CourseId).First(&course).Error; err != nil {
		response.Fail(w, r, "课程不存在")
		return
	}
	orderId := time.Now().UnixNano() / 1e6
	now := time.Now()
	h.svcCtx.DB.Exec("INSERT INTO tj_trade.`order` (id, user_id, status, total_amount, real_amount, create_time, update_time) VALUES (?, 1, 1, ?, ?, ?, ?)",
		orderId, course.Price, course.Price, now, now)
	h.svcCtx.DB.Exec("INSERT INTO tj_trade.order_detail (id, order_id, user_id, course_id, price, name, cover_url, status, create_time, update_time) VALUES (?, ?, 1, ?, ?, ?, ?, 1, ?, ?)",
		orderId+1, orderId, course.ID, course.Price, course.Name, course.CoverUrl, now, now)
	response.OkWithData(w, r, map[string]interface{}{
		"orderId": orderId, "courseName": course.Name, "price": course.Price, "status": "待支付",
	})
}

// SkillList 能力列表（Skill + 各模块 API 工具 + 外部 MCP + 模块 Agent）
func (h *ChatHandler) SkillList(w http.ResponseWriter, r *http.Request) {
	result := map[string]interface{}{
		"skills":     skill.GetManager().List(),
		"mcpServers": skill.GetMCPRegistry().ListServers(),
	}
	if h.svcCtx.APITools != nil {
		result["tools"] = h.svcCtx.APITools.Descriptors()
		// 按模块聚合，前端可展示「每个模块 = 一个 Agent，工具=该模块所有接口」
		result["modules"] = h.svcCtx.APITools.ModulesWithDesc()
	}
	if h.svcCtx.A2A != nil {
		result["agents"] = h.svcCtx.A2A.Registry.List()
	}
	if h.svcCtx.Orchestrator != nil {
		// 每个后端模块 = 一个 Agent（含名字/提示词/工具）
		result["moduleAgents"] = h.svcCtx.Orchestrator.ModuleAgents()
		result["specialAgents"] = h.svcCtx.Orchestrator.SpecialAgents()
	}
	response.OkWithData(w, r, result)
}

// InstallSkill 从 URL 安装 Skill
func (h *ChatHandler) InstallSkill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := httpx.Parse(r, &req); err != nil || req.URL == "" {
		response.Fail(w, r, "请提供skill的URL地址")
		return
	}
	s, err := skill.GetManager().InstallFromURL(context.Background(), req.URL)
	if err != nil {
		response.Fail(w, r, "安装失败: "+err.Error())
		return
	}
	response.OkWithData(w, r, s)
}

// AddMCP 添加 MCP 服务器
func (h *ChatHandler) AddMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string            `json:"name"`
		Command string            `json:"command"`
		Args    []string          `json:"args"`
		Env     map[string]string `json:"env,omitempty"`
	}
	if err := httpx.Parse(r, &req); err != nil || req.Name == "" || req.Command == "" {
		response.Fail(w, r, "请提供name和command")
		return
	}
	server, err := skill.GetMCPRegistry().AddServer(context.Background(), req.Name, skill.MCPServerConfig{
		Command: req.Command, Args: req.Args, Env: req.Env,
	})
	if err != nil {
		response.OkWithData(w, r, map[string]interface{}{"server": server, "warning": err.Error()})
		return
	}
	response.OkWithData(w, r, server)
}

// ChatRecord MongoDB 文档结构
type ChatRecord struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	ConversationId string             `bson:"conversationId"`
	Messages       []string           `bson:"messages"`
}

func (h *ChatHandler) saveChatRecord(ctx context.Context, conversationId, question, answer string) {
	collection := h.svcCtx.MongoDB.Collection("chat_record")
	filter := bson.M{"conversationId": conversationId}
	update := bson.M{"$push": bson.M{"messages": bson.M{"$each": []string{question, answer}}}}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 {
		collection.InsertOne(ctx, ChatRecord{
			ID: primitive.NewObjectID(), ConversationId: conversationId, Messages: []string{question, answer},
		})
	}
}

func (h *ChatHandler) updateSession(ctx context.Context, conversationId, question string) {
	collection := h.svcCtx.MongoDB.Collection("sessions")
	now := time.Now().UnixMilli()
	title := question
	if len([]rune(title)) > 20 {
		title = string([]rune(title)[:20]) + "..."
	}
	filter := bson.M{"conversationId": conversationId}
	update := bson.M{
		"$set":         bson.M{"updateTime": now},
		"$setOnInsert": bson.M{"conversationId": conversationId, "title": title, "createTime": now},
	}
	opts := options.Update().SetUpsert(true)
	_, _ = collection.UpdateOne(ctx, filter, update, opts)
}
