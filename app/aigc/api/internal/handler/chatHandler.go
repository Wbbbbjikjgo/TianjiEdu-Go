package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"tjxt/app/aigc/agent"
	"tjxt/app/aigc/api/internal/svc"
	"tjxt/app/aigc/model"
	"tjxt/common/core/response"

	"github.com/cloudwego/eino/schema"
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

// ChatStream AI对话（编排式架构：主 Agent 路由 → 显式工具调用 → LLM汇总回答）
func (h *ChatHandler) ChatStream(w http.ResponseWriter, r *http.Request) {
	var req ChatReq
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	conversationId := req.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	flush := func() {
		defer func() { _ = recover() }()
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}

	sendEvent := func(eventType string, data interface{}) {
		payload, _ := json.Marshal(map[string]interface{}{"type": eventType, "data": data})
		fmt.Fprintf(w, "data: %s\n\n", string(payload))
		flush()
	}

	sendEvent("session", map[string]string{"conversationId": conversationId})
	ctx := context.Background()

	// ===== 第1步：主Agent路由（意图识别） =====
	agentType := agent.QuickRoute(req.Question)
	logx.Infof("主Agent路由: %q -> %s", req.Question, agentType)

	sendEvent("thinking", map[string]string{"step": "route", "content": "主Agent: 正在分析意图..."})

	var routeLabel string
	switch agentType {
	case agent.AgentTypeCourse:
		routeLabel = "主Agent: 意图=课程相关 → 分配给 CourseAgent（课程服务模块）"
	case agent.AgentTypeTrade:
		routeLabel = "主Agent: 意图=交易相关 → 分配给 TradeAgent（交易服务模块）"
	case agent.AgentTypeUser:
		routeLabel = "主Agent: 意图=用户相关 → 分配给 UserAgent（用户服务模块）"
	default:
		routeLabel = "主Agent: 意图=通用对话 → 分配给 ChatAgent"
	}
	sendEvent("thinking", map[string]string{"step": "dispatch", "content": routeLabel})

	// ===== 第2步：子Agent执行工具调用（每个子Agent只调用自己模块的接口） =====
	var toolContext string

	switch agentType {
	case agent.AgentTypeCourse:
		// CourseAgent → 调用课程服务接口
		toolContext = h.execCourseQueryTool(ctx, req.Question, sendEvent)

	case agent.AgentTypeTrade:
		// TradeAgent → 调用交易服务接口（订单+课程价格）
		toolContext = h.execOrderQueryTool(ctx, sendEvent)
		toolContext += "\n" + h.execCourseQueryTool(ctx, req.Question, sendEvent)

	case agent.AgentTypeUser:
		// UserAgent → 调用用户服务接口
		toolContext = h.execUserInfoTool(ctx, sendEvent)

	default:
		// ChatAgent: 检测是否涉及课程关键词，是则调用课程接口
		if h.needsCourseTool(req.Question) {
			toolContext = h.execCourseQueryTool(ctx, req.Question, sendEvent)
		}
	}

	// ===== 第3步：LLM汇总生成回答（流式） =====
	sendEvent("thinking", map[string]string{"step": "generate", "content": "子Agent: 正在基于接口结果生成回答..."})

	// 构建 prompt：系统提示 + 工具结果 + 历史 + 用户问题
	systemPrompt := h.buildSystemPrompt(agentType, toolContext)
	streamCh, err := h.streamLLMResponse(ctx, conversationId, systemPrompt, req.Question)
	if err != nil {
		sendEvent("error", map[string]string{"message": err.Error()})
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
		return
	}

	var fullAnswer string
	for chunk := range streamCh {
		if r.Context().Err() != nil {
			break
		}
		fullAnswer += chunk
		sendEvent("content", chunk)
	}

	// ===== 第4步：持久化 =====
	if fullAnswer != "" {
		h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
		h.updateSession(ctx, conversationId, req.Question)
	}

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

// ChatHistory 获取会话聊天历史
func (h *ChatHandler) ChatHistory(w http.ResponseWriter, r *http.Request) {
	conversationId := pathvar.Vars(r)["id"]
	if conversationId == "" {
		response.Fail(w, r, "会话ID不能为空")
		return
	}

	ctx := context.Background()
	collection := h.svcCtx.MongoDB.Collection("chat_record")

	var record ChatRecord
	err := collection.FindOne(ctx, bson.M{"conversationId": conversationId}).Decode(&record)
	if err != nil {
		// 没有记录返回空列表
		response.OkWithData(w, r, []interface{}{})
		return
	}

	// 将messages数组转为前端需要的格式 [{role, content}]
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

// CreateOrder 创建订单（AI助手购买流程）
func (h *ChatHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CourseId int64 `json:"courseId"`
	}
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误")
		return
	}
	if req.CourseId == 0 {
		response.Fail(w, r, "课程ID不能为空")
		return
	}

	// 查询课程信息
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

	// 生成订单ID
	orderId := time.Now().UnixNano() / 1e6
	now := time.Now()

	// 写入订单表（tj_trade.order）
	orderSQL := "INSERT INTO tj_trade.`order` (id, user_id, status, total_amount, real_amount, create_time, update_time) VALUES (?, 1, 1, ?, ?, ?, ?)"
	h.svcCtx.DB.Exec(orderSQL, orderId, course.Price, course.Price, now, now)

	// 写入订单明细
	detailId := orderId + 1
	detailSQL := "INSERT INTO tj_trade.order_detail (id, order_id, user_id, course_id, price, name, cover_url, status, create_time, update_time) VALUES (?, ?, 1, ?, ?, ?, ?, 1, ?, ?)"
	h.svcCtx.DB.Exec(detailSQL, detailId, orderId, course.ID, course.Price, course.Name, course.CoverUrl, now, now)

	response.OkWithData(w, r, map[string]interface{}{
		"orderId":    orderId,
		"courseName": course.Name,
		"price":      course.Price,
		"status":     "待支付",
	})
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

// ===== 编排器工具方法（子Agent显式调用后端接口） =====

type sendEventFn func(eventType string, data interface{})

// execCourseQueryTool 执行课程查询工具（广播 tool_call/tool_result）
func (h *ChatHandler) execCourseQueryTool(ctx context.Context, question string, sendEvent sendEventFn) string {
	sendEvent("tool_call", map[string]interface{}{
		"tool":   "query_courses",
		"label":  "RecommendAgent: 调用课程查询接口",
		"api":    "GET /course/list",
		"params": map[string]string{"keyword": question, "status": "已上架"},
	})

	courses, err := h.queryRecommendCourses(ctx, question)
	if err != nil || len(courses) == 0 {
		sendEvent("tool_result", map[string]interface{}{
			"tool": "query_courses", "label": "课程查询完成",
			"render": "empty", "count": 0, "result": "未找到相关课程",
		})
		return "工具查询结果: 未找到相关课程"
	}

	sendEvent("tool_result", map[string]interface{}{
		"tool": "query_courses", "label": "课程查询完成",
		"render": "course_list", "count": len(courses), "result": courses,
	})

	// 构建工具结果文本（喜给LLM）
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("工具查询结果: 找到%d门课程\n", len(courses)))
	for i, c := range courses {
		price := "免费"
		if c.Free == 0 {
			price = fmt.Sprintf("¥%.0f", float64(c.Price)/100)
		}
		sb.WriteString(fmt.Sprintf("%d. %s | 价格:%s | 评分:%.1f | %d节\n", i+1, c.Name, price, float64(c.Score)/10, c.SectionNum))
	}
	return sb.String()
}

// execOrderQueryTool 执行订单查询工具（TradeAgent 负责）
func (h *ChatHandler) execOrderQueryTool(ctx context.Context, sendEvent sendEventFn) string {
	sendEvent("tool_call", map[string]interface{}{
		"tool":   "query_orders",
		"label":  "BuyAgent: 调用订单查询接口",
		"api":    "GET /trade/order/list",
		"params": map[string]string{"userId": "1"},
	})

	type OrderInfo struct {
		ID          int64  `gorm:"column:id"`
		TotalAmount int    `gorm:"column:total_amount"`
		Status      int    `gorm:"column:status"`
	}
	var orders []OrderInfo
	h.svcCtx.DB.Table("tj_trade.`order`").Where("user_id = 1 AND deleted = 0").Order("create_time DESC").Limit(3).Find(&orders)

	if len(orders) == 0 {
		sendEvent("tool_result", map[string]interface{}{
			"tool": "query_orders", "label": "订单查询完成",
			"render": "empty", "count": 0, "result": "暂无历史订单",
		})
		return "工具查询结果: 用户暂无历史订单"
	}

	statusMap := map[int]string{1: "待支付", 2: "已支付", 3: "已关闭", 4: "已完成", 5: "已报名"}
	type OrderDisplay struct {
		ID     int64  `json:"id"`
		Amount string `json:"amount"`
		Status string `json:"status"`
	}
	displays := make([]OrderDisplay, 0, len(orders))
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("工具查询结果: 找到%d个订单\n", len(orders)))
	for _, o := range orders {
		st := statusMap[o.Status]
		if st == "" {
			st = "未知"
		}
		displays = append(displays, OrderDisplay{ID: o.ID, Amount: fmt.Sprintf("¥%.0f", float64(o.TotalAmount)/100), Status: st})
		sb.WriteString(fmt.Sprintf("- 订单%d: 金额¥%.0f, 状态:%s\n", o.ID, float64(o.TotalAmount)/100, st))
	}

	sendEvent("tool_result", map[string]interface{}{
		"tool": "query_orders", "label": "订单查询完成",
		"render": "order_list", "count": len(orders), "result": displays,
	})
	return sb.String()
}

// execUserInfoTool 执行用户信息查询工具（UserAgent 负责）
func (h *ChatHandler) execUserInfoTool(ctx context.Context, sendEvent sendEventFn) string {
	sendEvent("tool_call", map[string]interface{}{
		"tool":   "query_user_info",
		"label":  "UserAgent: 调用用户信息接口",
		"api":    "GET /user/info",
		"params": map[string]string{"userId": "1"},
	})

	type UserInfo struct {
		ID       int64  `gorm:"column:id"`
		Username string `gorm:"column:username"`
		Phone    string `gorm:"column:cell_phone"`
		Status   int    `gorm:"column:status"`
	}
	var user UserInfo
	h.svcCtx.DB.Table("tj_user.user").Where("id = 1").First(&user)

	// 查询已购课程数
	type OrderCount struct {
		Count int `gorm:"column:cnt"`
	}
	var oc OrderCount
	h.svcCtx.DB.Table("tj_trade.`order`").Where("user_id = 1 AND status IN (2,4,5) AND deleted = 0").Select("COUNT(*) as cnt").Scan(&oc)

	if user.ID == 0 {
		sendEvent("tool_result", map[string]interface{}{
			"tool": "query_user_info", "label": "用户查询完成",
			"render": "empty", "count": 0, "result": "未找到用户信息",
		})
		return "工具查询结果: 未找到用户信息"
	}

	userDisplay := map[string]interface{}{
		"id":            user.ID,
		"username":      user.Username,
		"phone":         user.Phone,
		"purchasedCount": oc.Count,
	}

	sendEvent("tool_result", map[string]interface{}{
		"tool": "query_user_info", "label": "用户信息查询完成",
		"render": "user_info", "count": 1, "result": userDisplay,
	})

	return fmt.Sprintf("工具查询结果: 用户=%s, 手机=%s, 已购课程数=%d", user.Username, user.Phone, oc.Count)
}

// needsCourseTool 检测问题是否涉及课程相关关键词
func (h *ChatHandler) needsCourseTool(question string) bool {
	keywords := []string{"课程", "推荐", "有什么课", "学什么", "找课", "搜课", "Java", "Go", "Python", "Vue", "React", "MySQL", "Redis", "AI", "LLM"}
	q := strings.ToLower(question)
	for _, kw := range keywords {
		if strings.Contains(q, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

// buildSystemPrompt 构建系统提示（包含工具结果上下文）
func (h *ChatHandler) buildSystemPrompt(agentType agent.AgentType, toolContext string) string {
	var base string
	switch agentType {
	case agent.AgentTypeCourse:
		base = `你是天机学堂的CourseAgent（课程模块子Agent），负责调用课程服务接口。
根据工具查询到的真实课程数据，给用户推荐合适的课程。说明推荐理由，语气友好专业。不要编造数据。`
	case agent.AgentTypeTrade:
		base = `你是天机学堂的TradeAgent（交易模块子Agent），负责调用交易服务接口。
根据工具查询到的订单和课程数据，解答用户购买、支付、订单相关问题。耐心引导用户完成购买。`
	case agent.AgentTypeUser:
		base = `你是天机学堂的UserAgent（用户模块子Agent），负责调用用户服务接口。
根据工具查询到的用户数据，告知用户个人信息、学习进度、已购课程等。`
	default:
		base = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。
帮助学员解答课程、技术、学习相关问题。如果有工具查询结果，请基于真实数据回答。`
	}

	if toolContext != "" {
		return base + "\n\n以下是后端接口返回的真实数据：\n" + toolContext
	}
	return base
}

// streamLLMResponse 调用LLM流式生成回答（基于工具结果上下文）
func (h *ChatHandler) streamLLMResponse(ctx context.Context, conversationId, systemPrompt, question string) (<-chan string, error) {
	// 加载Redis历史
	history, _ := h.svcCtx.RedisMem.GetMessages(ctx, conversationId)

	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt))
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	// 直接调用ChatModel流式生成
	stream, err := h.svcCtx.ChatModel.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("LLM流式调用失败: %w", err)
	}

	ch := make(chan string, 32)
	go func() {
		defer close(ch)
		var fullAnswer string
		for {
			chunk, err := stream.Recv()
			if err != nil {
				break
			}
			if chunk.Content != "" {
				fullAnswer += chunk.Content
				ch <- chunk.Content
			}
		}
		// 保存记忆
		if fullAnswer != "" {
			h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(question))
			h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(fullAnswer, nil))
		}
	}()

	return ch, nil
}

// ===== 多智能体路由（非流式接口用） =====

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

// ===== 内部方法 =====

// CourseCard 课程卡片数据（前端展示用）
type CourseCard struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CoverUrl      string `json:"coverUrl"`
	Price         int    `json:"price"`
	Free          int    `json:"free"`
	Score         int    `json:"score"`
	SectionNum    int    `json:"sectionNum"`
	MediaDuration int    `json:"mediaDuration"`
}

// queryRecommendCourses 根据用户问题查询推荐课程
func (h *ChatHandler) queryRecommendCourses(ctx context.Context, question string) ([]CourseCard, error) {
	type Course struct {
		ID            int64  `gorm:"column:id"`
		Name          string `gorm:"column:name"`
		CoverUrl      string `gorm:"column:cover_url"`
		Price         int    `gorm:"column:price"`
		Free          int    `gorm:"column:free"`
		Score         int    `gorm:"column:score"`
		SectionNum    int    `gorm:"column:section_num"`
		MediaDuration int    `gorm:"column:media_duration"`
	}

	query := h.svcCtx.DB.Table("course").Where("deleted = 0 AND status = 2")

	// 提取关键词搜索
	keywords := []string{"Java", "Go", "Python", "Vue", "React", "TypeScript", "MySQL", "Redis", "AI", "LLM", "微服务", "前端", "后端", "数据库", "机器学习"}
	for _, kw := range keywords {
		if strings.Contains(strings.ToLower(question), strings.ToLower(kw)) {
			query = query.Where("name LIKE ?", "%"+kw+"%")
			break
		}
	}

	var courses []Course
	query.Order("score DESC").Limit(4).Find(&courses)

	result := make([]CourseCard, 0, len(courses))
	for _, c := range courses {
		result = append(result, CourseCard{
			ID:            c.ID,
			Name:          c.Name,
			CoverUrl:      c.CoverUrl,
			Price:         c.Price,
			Free:          c.Free,
			Score:         c.Score,
			SectionNum:    c.SectionNum,
			MediaDuration: c.MediaDuration,
		})
	}
	return result, nil
}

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

