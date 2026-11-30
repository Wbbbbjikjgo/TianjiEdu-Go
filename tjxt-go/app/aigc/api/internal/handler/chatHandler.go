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
	"tjxt/app/aigc/skill"
	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"
	pbTrade "tjxt/rpc/trade"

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

	// ===== 第1.5步：检测是否是管理命令（安装skill/连接MCP） =====
	if cmdResult := h.handleCommand(ctx, req.Question, sendEvent); cmdResult != "" {
		// 命令处理完毕，直接生成回答
		sendEvent("thinking", map[string]string{"step": "generate", "content": "子Agent: 正在生成回答..."})
		systemPrompt := h.buildSystemPrompt(agentType, cmdResult)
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
		if fullAnswer != "" {
			h.saveChatRecord(ctx, conversationId, req.Question, fullAnswer)
			h.updateSession(ctx, conversationId, req.Question)
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
		return
	}

	// ===== 第2步：RAG知识库检索（如果意图匹配知识库问题） =====
	var ragContext string
	if h.svcCtx.RAGPipeline != nil && agent.IsRAGQuery(req.Question) {
		sendEvent("thinking", map[string]string{"step": "rag", "content": "ChatAgent: 检测到知识库问题，正在检索RAG知识库..."})
		logx.Infof("[RAG] 触发知识库检索: %q", req.Question)

		ragResult, err := h.svcCtx.RAGPipeline.Query(ctx, req.Question)
		if err != nil {
			logx.Errorf("[RAG] 检索失败: %v", err)
			sendEvent("thinking", map[string]string{"step": "rag_error", "content": fmt.Sprintf("RAG检索失败: %v，回退到普通对话", err)})
		} else if ragResult != nil && len(ragResult.Documents) > 0 {
			cacheHint := ""
			if ragResult.FromCache {
				cacheHint = "（缓存命中）"
			}
			sendEvent("thinking", map[string]string{
				"step":    "rag_result",
				"content": fmt.Sprintf("ChatAgent: 从知识库检索到 %d 个相关知识块%s，正在进行重排序...", len(ragResult.Documents), cacheHint),
			})

			// 构建RAG上下文
			for i, doc := range ragResult.Documents {
				ragContext += fmt.Sprintf("\n【参考知识%d】来源: %s\n", i+1, doc.Source)
				if doc.Question != "" {
					ragContext += fmt.Sprintf("问题: %s\n", doc.Question)
				}
				ragContext += fmt.Sprintf("内容: %s\n", doc.Content)
			}

			sendEvent("tool_result", map[string]interface{}{
				"tool":   "rag_search",
				"label":  "RAG知识库检索",
				"render": "json",
				"count":  len(ragResult.Documents),
				"result": ragResult.Documents,
			})
		}
	}

	// ===== 第3步：子Agent ReAct循环（LLM自主决策→按需加载→生成计划→逐步执行） =====
	var toolContext string

	// ReAct执行器: 子Agent自己决定加载什么skill、调用什么tool
	executor := skill.NewReActExecutor(h.svcCtx.ChatModel)
	reactResult := executor.Execute(ctx, req.Question, sendEvent)

	if ragContext != "" {
		toolContext += "\n\n【RAG知识库检索结果】\n以下是从知识库中检索到的相关内容，请优先基于这些内容回答用户问题。\n回答规则：\n1. 优先使用知识库中的准确信息回答\n2. 如果知识库内容不足以完整回答，可以补充你的知识，但要明确区分\n3. 引用知识库内容时保持准确，不要篡改原始信息\n" + ragContext
	}

	if reactResult.Context != "" {
		toolContext += reactResult.Context
	}

	// ===== 第4步：LLM汇总生成回答（流式） =====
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

	// ===== 第5步：持久化 =====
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

	// 优先通过 Trade RPC 下单（对齐 Java：aigc 通过 TradeClient 创建订单）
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
			"orderId":    resp.OrderId,
			"courseName": resp.CourseName,
			"price":      resp.Price,
			"status":     "待支付",
		})
		return
	}

	// 降级：直接查库 + 写订单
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

// SkillList 获取小天所有可用能力（Skill文件 + 内部Tool + MCP服务器）
func (h *ChatHandler) SkillList(w http.ResponseWriter, r *http.Request) {
	result := map[string]interface{}{
		"skills":     skill.GetManager().List(),
		"tools":      skill.GetToolRegistry().ListTools(),
		"mcpServers": skill.GetMCPRegistry().ListServers(),
	}
	response.OkWithData(w, r, result)
}

// InstallSkill 从URL安装Skill
func (h *ChatHandler) InstallSkill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := httpx.Parse(r, &req); err != nil || req.URL == "" {
		response.Fail(w, r, "请提供skill的URL地址")
		return
	}
	ctx := context.Background()
	s, err := skill.GetManager().InstallFromURL(ctx, req.URL)
	if err != nil {
		response.Fail(w, r, "安装失败: "+err.Error())
		return
	}
	response.OkWithData(w, r, s)
}

// AddMCP 添加MCP服务器（支持标准配置格式）
func (h *ChatHandler) AddMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string            `json:"name"`
		Command string            `json:"command"`       // npx / docker / node
		Args    []string          `json:"args"`          // 命令参数
		Env     map[string]string `json:"env,omitempty"` // 环境变量
	}
	if err := httpx.Parse(r, &req); err != nil || req.Name == "" || req.Command == "" {
		response.Fail(w, r, "请提供name和command (如: {\"name\":\"hotnews\",\"command\":\"npx\",\"args\":[\"-y\",\"@wopal/mcp-server-hotnews\"]})")
		return
	}
	ctx := context.Background()
	config := skill.MCPServerConfig{
		Command: req.Command,
		Args:    req.Args,
		Env:     req.Env,
	}
	server, err := skill.GetMCPRegistry().AddServer(ctx, req.Name, config)
	if err != nil {
		response.OkWithData(w, r, map[string]interface{}{"server": server, "warning": err.Error()})
		return
	}
	response.OkWithData(w, r, server)
}

// ===== 工具方法已迁移到 skill 包（app/aigc/skill/） =====
// 内部工具: skill/tools.go (course_search, order_query, user_info, learning_stats, system_status)
// MCP外部: skill/mcp_registry.go (动态连接外部工具服务器)
// Skill文件: skill/skill.go (.md指令文件管理)

type sendEventFn func(eventType string, data interface{})

// handleCommand 检测并处理管理命令（安装skill/连接MCP/查看列表）
// 返回 "" 表示不是命令，返回非空表示命令结果（给LLM生成回答）
func (h *ChatHandler) handleCommand(ctx context.Context, question string, sendEvent sendEventFn) string {
	q := strings.ToLower(question)

	// ===== 查看Skill列表 =====
	if (strings.Contains(q, "查看") || strings.Contains(q, "列出") || strings.Contains(q, "显示") || strings.Contains(q, "list") || strings.Contains(q, "多少") || strings.Contains(q, "有哪些") || strings.Contains(q, "有那些") || strings.Contains(q, "有什么") || strings.Contains(q, "哪些")) &&
		(strings.Contains(q, "skill") || strings.Contains(q, "技能")) {
		skills := skill.GetManager().List()
		sendEvent("thinking", map[string]string{"step": "command", "content": "子Agent: 查询已安装的Skill列表..."})

		items := make([]map[string]interface{}, 0)
		for _, s := range skills {
			items = append(items, map[string]interface{}{
				"name": s.Name, "description": s.Description, "source": s.Source,
			})
		}
		sendEvent("tool_result", map[string]interface{}{
			"tool": "list_skills", "label": "Skill列表",
			"render": "json", "count": len(skills), "result": items,
		})

		if len(skills) == 0 {
			return "当前没有安装任何Skill。可以通过发送\"安装 <url>\"来安装.md技能文件。"
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("当前已安装 %d 个Skill:\n", len(skills)))
		for i, s := range skills {
			sb.WriteString(fmt.Sprintf("%d. %s - %s (来源: %s)\n", i+1, s.Name, s.Description, s.Source))
		}
		return sb.String()
	}

	// ===== 查看工具/MCP列表 =====
	if (strings.Contains(q, "查看") || strings.Contains(q, "列出") || strings.Contains(q, "显示") || strings.Contains(q, "list") || strings.Contains(q, "什么") || strings.Contains(q, "哪些") || strings.Contains(q, "那些")) &&
		(strings.Contains(q, "工具") || strings.Contains(q, "tool") || strings.Contains(q, "mcp")) {
		sendEvent("thinking", map[string]string{"step": "command", "content": "子Agent: 查询可用工具和MCP列表..."})

		tools := skill.GetToolRegistry().ListTools()
		mcpServers := skill.GetMCPRegistry().ListServers()
		mcpTools := skill.GetMCPRegistry().GetAllTools()

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("内部工具(%d个):\n", len(tools)))
		for _, t := range tools {
			sb.WriteString(fmt.Sprintf("- %s: %s\n", t.Name, t.Description))
		}
		sb.WriteString(fmt.Sprintf("\nMCP服务器(%d个):\n", len(mcpServers)))
		if len(mcpServers) == 0 {
			sb.WriteString("- 无（可通过\"添加 mcp <url>\"连接外部工具服务器）\n")
		}
		for _, s := range mcpServers {
			sb.WriteString(fmt.Sprintf("- %s [%s] (%d个工具)\n", s.Name, s.Status, len(s.Tools)))
		}
		if len(mcpTools) > 0 {
			sb.WriteString("\nMCP工具:\n")
			for _, t := range mcpTools {
				sb.WriteString(fmt.Sprintf("- %s:%s: %s\n", t.Server, t.Name, t.Description))
			}
		}

		sendEvent("tool_result", map[string]interface{}{
			"tool": "list_tools", "label": "工具列表",
			"render": "json", "count": len(tools) + len(mcpTools),
			"result": map[string]interface{}{"tools": len(tools), "mcpServers": len(mcpServers), "mcpTools": len(mcpTools)},
		})
		return sb.String()
	}

	// ===== 安装Skill命令：URL + (安装/install/skill/加载) =====
	if (strings.Contains(q, "安装") || strings.Contains(q, "install") || strings.Contains(q, "加载")) && strings.Contains(q, "http") {
		url := extractURL(question)
		if url != "" {
			sendEvent("thinking", map[string]string{"step": "command", "content": "子Agent: 检测到Skill安装命令，正在下载..."})
			sendEvent("tool_call", map[string]interface{}{
				"tool": "install_skill", "label": "安装Skill文件",
				"api": "GET " + url, "params": map[string]string{"url": url},
			})

			s, err := skill.GetManager().InstallFromURL(ctx, url)
			if err != nil {
				sendEvent("tool_result", map[string]interface{}{
					"tool": "install_skill", "label": "安装失败",
					"render": "empty", "count": 0, "result": err.Error(),
				})
				return fmt.Sprintf("Skill安装失败: %v", err)
			}

			sendEvent("tool_result", map[string]interface{}{
				"tool": "install_skill", "label": "Skill安装成功",
				"render": "json", "count": 1,
				"result": map[string]interface{}{"name": s.Name, "description": s.Description, "source": s.Source},
			})
			return fmt.Sprintf("Skill安装成功！名称: %s, 描述: %s, 来源: %s。现在可以在相关任务中使用这个技能指导了。", s.Name, s.Description, s.Source)
		}
	}

	// ===== 添加MCP命令：支持标准JSON配置或命令行格式 =====
	if strings.Contains(q, "mcp") && (strings.Contains(q, "添加") || strings.Contains(q, "add") || strings.Contains(q, "连接") || strings.Contains(q, "install")) {
		// 尝试解析标准MCP配置JSON: {"mcpServers":{"name":{"command":"npx","args":[...]}}}
		if config, name, ok := parseMCPConfig(question); ok {
			sendEvent("thinking", map[string]string{"step": "command", "content": fmt.Sprintf("子Agent: 检测到MCP添加命令，正在启动 %s...", name)})
			sendEvent("tool_call", map[string]interface{}{
				"tool": "add_mcp", "label": "启动MCP服务器",
				"api":    fmt.Sprintf("%s %s", config.Command, strings.Join(config.Args, " ")),
				"params": map[string]string{"name": name, "command": config.Command},
			})

			server, err := skill.GetMCPRegistry().AddServer(ctx, name, config)
			if err != nil {
				sendEvent("tool_result", map[string]interface{}{
					"tool": "add_mcp", "label": "MCP启动失败",
					"render": "empty", "count": 0, "result": err.Error(),
				})
				return fmt.Sprintf("MCP服务器启动失败: %v", err)
			}

			toolNames := make([]string, 0)
			for _, t := range server.Tools {
				toolNames = append(toolNames, t.Name)
			}
			sendEvent("tool_result", map[string]interface{}{
				"tool": "add_mcp", "label": "MCP启动成功",
				"render": "json", "count": len(server.Tools),
				"result": map[string]interface{}{"name": server.Name, "tools": toolNames, "status": server.Status},
			})
			return fmt.Sprintf("MCP服务器启动成功！名称: %s, 发现%d个工具: %s。现在可以在对话中调用这些工具了。",
				server.Name, len(server.Tools), strings.Join(toolNames, ", "))
		}

		// 命令行格式: "添加 mcp npx -y @pkg/name"
		if name, config, ok := parseMCPCommandLine(question); ok {
			sendEvent("thinking", map[string]string{"step": "command", "content": fmt.Sprintf("子Agent: 检测到MCP添加命令，正在启动 %s...", name)})
			sendEvent("tool_call", map[string]interface{}{
				"tool": "add_mcp", "label": "启动MCP服务器",
				"api":    fmt.Sprintf("%s %s", config.Command, strings.Join(config.Args, " ")),
				"params": map[string]string{"name": name, "command": config.Command},
			})

			server, err := skill.GetMCPRegistry().AddServer(ctx, name, config)
			if err != nil {
				sendEvent("tool_result", map[string]interface{}{
					"tool": "add_mcp", "label": "MCP启动失败",
					"render": "empty", "count": 0, "result": err.Error(),
				})
				return fmt.Sprintf("MCP服务器启动失败: %v", err)
			}

			toolNames := make([]string, 0)
			for _, t := range server.Tools {
				toolNames = append(toolNames, t.Name)
			}
			sendEvent("tool_result", map[string]interface{}{
				"tool": "add_mcp", "label": "MCP启动成功",
				"render": "json", "count": len(server.Tools),
				"result": map[string]interface{}{"name": server.Name, "tools": toolNames, "status": server.Status},
			})
			return fmt.Sprintf("MCP服务器启动成功！名称: %s, 发现%d个工具: %s。现在可以在对话中调用这些工具了。",
				server.Name, len(server.Tools), strings.Join(toolNames, ", "))
		}
	}

	return ""
}

// extractURL 从文本中提取URL
func extractURL(text string) string {
	// 简单提取 http:// 或 https:// 开头的URL
	for _, prefix := range []string{"https://", "http://"} {
		idx := strings.Index(text, prefix)
		if idx >= 0 {
			url := text[idx:]
			// 截断空格和中文
			for i, ch := range url {
				if ch == ' ' || ch == '\n' || ch > 127 {
					url = url[:i]
					break
				}
			}
			return strings.TrimRight(url, "。，,.、")
		}
	}
	return ""
}

// extractMCPName 从用户输入或URL中提取MCP服务器名称
func extractMCPName(question, url string) string {
	parts := strings.Fields(question)
	for i, p := range parts {
		if strings.ToLower(p) == "mcp" && i > 0 {
			return parts[i-1]
		}
	}
	parts = strings.Split(url, "/")
	if len(parts) >= 3 {
		return parts[2]
	}
	return "mcp_server"
}

// parseMCPConfig 从用户消息中解析标准MCP配置JSON
// 支持格式: {"mcpServers":{"name":{"command":"npx","args":["-y","@pkg/name"]}}}
func parseMCPConfig(text string) (skill.MCPServerConfig, string, bool) {
	// 提取JSON部分
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end < 0 || end <= start {
		return skill.MCPServerConfig{}, "", false
	}
	jsonStr := text[start : end+1]

	// 尝试解析标准格式: {"mcpServers":{...}}
	var standard struct {
		MCPServers map[string]skill.MCPServerConfig `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &standard); err == nil && len(standard.MCPServers) > 0 {
		for name, config := range standard.MCPServers {
			if config.Command != "" {
				return config, name, true
			}
		}
	}

	// 尝试解析单个配置: {"command":"npx","args":[...]}
	var single skill.MCPServerConfig
	if err := json.Unmarshal([]byte(jsonStr), &single); err == nil && single.Command != "" {
		name := "mcp_server"
		// 从args提取包名作为名称
		for _, arg := range single.Args {
			if strings.HasPrefix(arg, "@") || strings.Contains(arg, "mcp") {
				parts := strings.Split(arg, "/")
				name = parts[len(parts)-1]
				break
			}
		}
		return single, name, true
	}

	return skill.MCPServerConfig{}, "", false
}

// parseMCPCommandLine 解析命令行格式的MCP添加
// 格式: "添加 mcp npx -y @wopal/mcp-server-hotnews"
func parseMCPCommandLine(text string) (string, skill.MCPServerConfig, bool) {
	// 找到"mcp"关键词后的命令部分
	lower := strings.ToLower(text)
	mcpIdx := strings.Index(lower, "mcp")
	if mcpIdx < 0 {
		return "", skill.MCPServerConfig{}, false
	}

	// 取mcp后面的内容
	after := strings.TrimSpace(text[mcpIdx+3:])
	if after == "" {
		return "", skill.MCPServerConfig{}, false
	}

	// 分割命令
	fields := strings.Fields(after)
	if len(fields) == 0 {
		return "", skill.MCPServerConfig{}, false
	}

	// 第一个字段必须是已知命令
	command := fields[0]
	knownCommands := map[string]bool{"npx": true, "docker": true, "node": true, "python": true, "uvx": true}
	if !knownCommands[strings.ToLower(command)] {
		return "", skill.MCPServerConfig{}, false
	}

	args := fields[1:]

	// 从args提取名称
	name := "mcp_server"
	for _, arg := range args {
		if strings.HasPrefix(arg, "@") || strings.Contains(arg, "mcp-server") {
			parts := strings.Split(arg, "/")
			name = parts[len(parts)-1]
			break
		}
	}

	config := skill.MCPServerConfig{
		Command: command,
		Args:    args,
	}
	return name, config, true
}

// buildSystemPrompt 构建系统提示（包含Skill指导 + 工具结果上下文）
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

	// 加入本系统的Skill/Tool/MCP概念说明（让LLM知道这些是什么）
	base += `

【本系统能力架构】
你拥有三层能力：
1. Skill（技能）: .md指令文件，教你如何处理特定任务的步骤文档。用户可通过"安装 <url>"安装新Skill。
2. Tool（内部工具）: 调用天机学堂后端接口查询数据（课程搜索、订单查询、用户信息等）。
3. MCP（外部工具服务器）: 连接外部服务（天气、PDF读取等），用户可通过"添加 mcp <url>"连接。

当用户问"你有什么skill/工具/mcp"时，请基于下方实际列表回答，不要编造。
`

	// 添加当前实际能力列表
	base += "\n当前已安装Skill: " + h.getSkillListDesc()
	base += "\n当前可用Tool: " + h.getAvailableToolsDesc()
	base += "\n当前MCP服务器: " + h.getMCPListDesc()

	if toolContext != "" {
		return base + "\n\n以下是工具执行结果和技能指导：\n" + toolContext
	}
	return base
}

// getSkillListDesc 获取Skill列表描述
func (h *ChatHandler) getSkillListDesc() string {
	skills := skill.GetManager().List()
	if len(skills) == 0 {
		return "无"
	}
	var parts []string
	for _, s := range skills {
		parts = append(parts, fmt.Sprintf("[%s]%s", s.Name, s.Description))
	}
	return strings.Join(parts, "; ")
}

// getMCPListDesc 获取MCP列表描述
func (h *ChatHandler) getMCPListDesc() string {
	servers := skill.GetMCPRegistry().ListServers()
	if len(servers) == 0 {
		return "无（未连接任何外部MCP服务器）"
	}
	var parts []string
	for _, s := range servers {
		parts = append(parts, fmt.Sprintf("[%s]%s(%d个工具)", s.Name, s.Status, len(s.Tools)))
	}
	return strings.Join(parts, "; ")
}

// getAvailableToolsDesc 获取可用工具描述（给LLM看）
func (h *ChatHandler) getAvailableToolsDesc() string {
	var parts []string
	for _, t := range skill.GetToolRegistry().ListTools() {
		parts = append(parts, fmt.Sprintf("[%s]%s", t.Name, t.Description))
	}
	for _, t := range skill.GetMCPRegistry().GetAllTools() {
		parts = append(parts, fmt.Sprintf("[MCP:%s]%s", t.Name, t.Description))
	}
	if len(parts) == 0 {
		return "无"
	}
	return strings.Join(parts, "; ")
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

	// 如果是RAG知识库问题，优先使用RAG检索增强回答
	if h.svcCtx.RAGPipeline != nil && agent.IsRAGQuery(question) {
		logx.Infof("[RAG] 非流式接口触发知识库检索: %q", question)
		ragResult, err := h.svcCtx.RAGPipeline.Query(ctx, question)
		if err == nil && ragResult != nil && len(ragResult.Documents) > 0 {
			// 获取历史对话
			history, _ := h.svcCtx.RedisMem.GetMessages(ctx, conversationId)
			// 使用RAG上下文生成回答
			answer, err := h.svcCtx.RAGPipeline.GenerateWithContext(ctx, h.svcCtx.ChatModel, ragResult.Documents, question, history)
			if err == nil && answer != "" {
				// 保存记忆
				h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(question))
				h.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(answer, nil))
				return answer, nil
			}
			logx.Errorf("[RAG] 生成回答失败: %v", err)
		}
		logx.Infof("[RAG] 检索无结果，回退到普通对话")
	}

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
