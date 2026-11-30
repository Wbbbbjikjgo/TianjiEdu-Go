package a2a

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/redis/go-redis/v9"

	"tjxt/app/aigc/rag"

	pbAuth "tjxt/rpc/auth"
	pbCourse "tjxt/rpc/course"
	pbExam "tjxt/rpc/exam"
	pbLearning "tjxt/rpc/learning"
	pbMessage "tjxt/rpc/message"
	pbPromotion "tjxt/rpc/promotion"
	pbRemark "tjxt/rpc/remark"
	pbSearch "tjxt/rpc/search"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"
)

// Clients 各模块 RPC 客户端集合
type Clients struct {
	Course    pbCourse.CourseServiceClient
	Trade     pbTrade.TradeServiceClient
	User      pbUser.UserServiceClient
	Learning  pbLearning.LearningServiceClient
	Exam      pbExam.ExamServiceClient
	Promotion pbPromotion.PromotionServiceClient
	Remark    pbRemark.RemarkServiceClient
	Search    pbSearch.SearchServiceClient
	Message   pbMessage.MessageServiceClient
	Auth      pbAuth.AuthServiceClient
	// Knowledge RAG 知识库（平台/售后/活动/规则等）
	Knowledge *rag.Pipeline
}

// Runtime aigc 多智能体运行时
type Runtime struct {
	Registry    *Registry
	Router      *Router
	Context     *ContextManager
	Intent      *IntentRecognizer
	Planner     *Planner
	Audit       *Audit
	Guard       *Guard
	Memory      *LongTermMemory
	Idempotency *IdempotencyStore
	Preferences *PreferenceMemory
	ChatModel   model.ToolCallingChatModel
	BaseURL     string
	// Persist 可选：将对话持久化（如写入 MongoDB）
	Persist func(convId, question, answer string)
}

// BuildRuntime 构建所有模块 Agent 与路由器
func BuildRuntime(c *Clients, chatModel model.ToolCallingChatModel, baseURL string, rdb *redis.Client) *Runtime {
	registry := NewRegistry()
	ctxmgr := NewRedisContextManager(rdb, 30*time.Minute)
	slots := NewSlotFiller()
	intent := NewIntentRecognizer(chatModel)
	audit := NewAudit(500)
	guard := NewGuard()
	memory := NewLongTermMemory(rdb)

	url := func(name string) string { return strings.TrimRight(baseURL, "/") + "/a2a/agents/" + name }

	buildCourseAgent(c, registry, url("course"))
	buildTradeAgent(c, registry, url("trade"))
	buildUserAgent(c, registry, url("user"))
	buildLearningAgent(c, registry, url("learning"))
	buildExamAgent(c, registry, url("exam"))
	buildPromotionAgent(c, registry, url("promotion"))
	buildRemarkAgent(c, registry, url("remark"))
	buildSearchAgent(c, registry, url("search"))
	buildMessageAgent(c, registry, url("message"))
	buildAuthAgent(c, registry, url("auth"))
	if c.Knowledge != nil {
		buildKnowledgeAgent(c, registry, url("knowledge"))
	}
	buildSkillAgent(registry, url("skill"))
	buildChartAgent(registry, url("chart"))

	return &Runtime{
		Registry:    registry,
		Router:      NewRouter(registry, intent, slots, ctxmgr, audit, guard),
		Context:     ctxmgr,
		Intent:      intent,
		Planner:     NewPlanner(chatModel, registry, audit),
		Audit:       audit,
		Guard:       guard,
		Memory:      memory,
		Idempotency: NewIdempotencyStore(10 * time.Minute),
		Preferences: NewPreferenceMemory(rdb),
		ChatModel:   chatModel,
		BaseURL:     baseURL,
	}
}

// ========== course agent ==========

func buildCourseAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("CourseAgent", "课程模块：课程查询、详情、分类", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "search_courses",
		Description: "按关键词搜索课程（会同时走搜索与课程服务）",
		Tags:        []string{"course", "search"},
		Required:    []string{"keyword"},
		Parameters: map[string]any{
			"keyword":  map[string]any{"type": "string", "description": "课程关键词，如 Go、Java"},
			"free":     map[string]any{"type": "boolean", "description": "只看免费课"},
			"pageSize": map[string]any{"type": "integer", "description": "返回数量"},
		},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		keyword := pStr(p, "keyword")
		if c.Search == nil || c.Course == nil {
			return nil, fmt.Errorf("course/search RPC 未配置")
		}
		idsResp, err := c.Search.QueryCoursesIdByName(ctx, &pbSearch.KeywordReq{Keyword: keyword})
		if err != nil {
			return nil, err
		}
		limit := pInt(p, "pageSize")
		if limit <= 0 {
			limit = 6
		}
		ids := idsResp.Ids
		if len(ids) > limit {
			ids = ids[:limit]
		}
		freeOnly := pBool(p, "free")
		courses := make([]map[string]any, 0, len(ids))
		for _, id := range ids {
			info, err := c.Course.GetSearchInfo(ctx, &pbCourse.CourseIdReq{Id: id})
			if err != nil {
				continue
			}
			if freeOnly && !info.Free {
				continue
			}
			courses = append(courses, map[string]any{
				"id": info.Id, "name": info.Name, "price": info.Price, "free": info.Free,
				"score": info.Score, "sections": info.Sections, "coverUrl": info.CoverUrl,
			})
		}
		return map[string]any{"keyword": keyword, "total": len(courses), "courses": courses}, nil
	})

	a.Register(&ToolSpec{
		Name:        "get_course_info",
		Description: "获取课程详情（含教师、目录、题目分）",
		Tags:        []string{"course", "detail"},
		Required:    []string{"courseId"},
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer", "description": "课程ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Course == nil {
			return nil, fmt.Errorf("course RPC 未配置")
		}
		resp, err := c.Course.GetCourseInfoById(ctx, &pbCourse.CourseFullReq{
			Id: pInt64(p, "courseId"), WithCatalogue: true, WithTeachers: true,
		})
		if err != nil {
			return nil, err
		}
		return resp, nil
	})

	a.Register(&ToolSpec{
		Name:        "list_categories",
		Description: "获取所有一级课程分类",
		Tags:        []string{"course", "category"},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Course == nil {
			return nil, fmt.Errorf("course RPC 未配置")
		}
		return c.Course.GetAllOfOneLevel(ctx, &pbCourse.Empty{})
	})

	reg.Register("course", a, url)
}

// ========== trade agent ==========

func buildTradeAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("TradeAgent", "交易模块：订单查询、购买信息、下单（敏感）", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "query_orders",
		Description: "查询用户订单列表",
		Tags:        []string{"trade", "order"},
		Parameters: map[string]any{
			"userId":   map[string]any{"type": "integer", "description": "用户ID"},
			"status":   map[string]any{"type": "integer", "description": "订单状态"},
			"page":     map[string]any{"type": "integer"},
			"pageSize": map[string]any{"type": "integer"},
		},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Trade == nil {
			return nil, fmt.Errorf("trade RPC 未配置")
		}
		page := pInt(p, "page")
		if page <= 0 {
			page = 1
		}
		size := pInt(p, "pageSize")
		if size <= 0 {
			size = 10
		}
		return c.Trade.QueryOrderList(ctx, &pbTrade.OrderPageReq{
			UserId: pInt64(p, "userId"), Status: pInt32(p, "status"), Page: int32(page), PageSize: int32(size),
		})
	})

	a.Register(&ToolSpec{
		Name:        "get_order_detail",
		Description: "查询订单详情",
		Tags:        []string{"trade", "order"},
		Required:    []string{"orderId"},
		Parameters:  map[string]any{"orderId": map[string]any{"type": "integer", "description": "订单ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Trade == nil {
			return nil, fmt.Errorf("trade RPC 未配置")
		}
		return c.Trade.GetOrderDetail(ctx, &pbTrade.OrderIdReq{Id: pInt64(p, "orderId")})
	})

	a.Register(&ToolSpec{
		Name:        "get_purchase_info",
		Description: "查询课程购买信息",
		Tags:        []string{"trade", "course"},
		Required:    []string{"courseId"},
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer", "description": "课程ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Trade == nil {
			return nil, fmt.Errorf("trade RPC 未配置")
		}
		return c.Trade.GetPurchaseInfoOfCourse(ctx, &pbTrade.CourseIdReq{Id: pInt64(p, "courseId")})
	})

	a.Register(&ToolSpec{
		Name:        "place_order",
		Description: "为当前用户购买课程并创建订单",
		Tags:        []string{"trade", "order", "pay"},
		Required:    []string{"courseId"},
		Sensitive:   true,
		Risk:        "danger",
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer", "description": "课程ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Trade == nil {
			return nil, fmt.Errorf("trade RPC 未配置")
		}
		return c.Trade.PlaceOrder(ctx, &pbTrade.PlaceOrderReq{
			UserId: pInt64(p, "userId"), CourseId: pInt64(p, "courseId"),
		})
	})

	reg.Register("trade", a, url)
}

// ========== user agent ==========

func buildUserAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("UserAgent", "用户模块：用户信息与类型查询", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "get_user",
		Description: "查询用户信息",
		Tags:        []string{"user"},
		Parameters:  map[string]any{"userId": map[string]any{"type": "integer", "description": "用户ID"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.User == nil {
			return nil, fmt.Errorf("user RPC 未配置")
		}
		return c.User.QueryUserById(ctx, &pbUser.UserIdReq{Id: pInt64(p, "userId")})
	})

	a.Register(&ToolSpec{
		Name:        "get_user_type",
		Description: "查询用户类型",
		Tags:        []string{"user"},
		Required:    []string{"userId"},
		Parameters:  map[string]any{"userId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.User == nil {
			return nil, fmt.Errorf("user RPC 未配置")
		}
		return c.User.QueryUserType(ctx, &pbUser.UserIdReq{Id: pInt64(p, "userId")})
	})

	reg.Register("user", a, url)
}

// ========== learning agent ==========

func buildLearningAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("LearningAgent", "学习模块：学习进度、课时有效性、学习人数", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "get_learning_record",
		Description: "查询某课程的学习进度",
		Tags:        []string{"learning"},
		Required:    []string{"courseId"},
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Learning == nil {
			return nil, fmt.Errorf("learning RPC 未配置")
		}
		return c.Learning.QueryLearningRecordByCourse(ctx, &pbLearning.CourseIdReq{CourseId: pInt64(p, "courseId")})
	})

	a.Register(&ToolSpec{
		Name:        "is_lesson_valid",
		Description: "校验课时是否有效（是否已购买）",
		Tags:        []string{"learning"},
		Required:    []string{"courseId"},
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Learning == nil {
			return nil, fmt.Errorf("learning RPC 未配置")
		}
		return c.Learning.IsLessonValid(ctx, &pbLearning.CourseIdReq{CourseId: pInt64(p, "courseId")})
	})

	a.Register(&ToolSpec{
		Name:        "count_learning",
		Description: "统计课程学习人数",
		Tags:        []string{"learning"},
		Required:    []string{"courseId"},
		Parameters:  map[string]any{"courseId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Learning == nil {
			return nil, fmt.Errorf("learning RPC 未配置")
		}
		return c.Learning.CountLearningLessonByCourse(ctx, &pbLearning.CourseIdReq{CourseId: pInt64(p, "courseId")})
	})

	reg.Register("learning", a, url)
}

// ========== exam agent ==========

func buildExamAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("ExamAgent", "考试模块：题目与分数查询", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "query_questions",
		Description: "根据题目ID查询题目",
		Tags:        []string{"exam", "question"},
		Required:    []string{"questionIds"},
		Parameters:  map[string]any{"questionIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Exam == nil {
			return nil, fmt.Errorf("exam RPC 未配置")
		}
		return c.Exam.QueryQuestionByIds(ctx, &pbExam.QuestionIdsReq{Ids: pInt64List(p, "questionIds")})
	})

	a.Register(&ToolSpec{
		Name:        "question_scores",
		Description: "查询题目分数",
		Tags:        []string{"exam", "question"},
		Required:    []string{"questionIds"},
		Parameters:  map[string]any{"questionIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Exam == nil {
			return nil, fmt.Errorf("exam RPC 未配置")
		}
		return c.Exam.QueryQuestionScores(ctx, &pbExam.QuestionIdsReq{Ids: pInt64List(p, "questionIds")})
	})

	reg.Register("exam", a, url)
}

// ========== promotion agent ==========

func buildPromotionAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("PromotionAgent", "营销模块：优惠方案与规则", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "find_discount",
		Description: "根据课程计算可用优惠",
		Tags:        []string{"promotion", "coupon"},
		Required:    []string{"courseIds"},
		Parameters:  map[string]any{"courseIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Promotion == nil {
			return nil, fmt.Errorf("promotion RPC 未配置")
		}
		ids := pInt64List(p, "courseIds")
		priceMap := make(map[int64]int32)
		if c.Course != nil && len(ids) > 0 {
			if resp, err := c.Course.GetSimpleInfoList(ctx, &pbCourse.CourseIdsReq{Ids: ids}); err == nil {
				for _, item := range resp.Items {
					priceMap[item.Id] = item.Price
				}
			}
		}
		items := make([]*pbPromotion.OrderCourseItem, 0, len(ids))
		for _, id := range ids {
			items = append(items, &pbPromotion.OrderCourseItem{CourseId: id, Price: priceMap[id]})
		}
		return c.Promotion.FindDiscountSolution(ctx, &pbPromotion.OrderCoursesReq{Courses: items})
	})

	a.Register(&ToolSpec{
		Name:        "query_rules",
		Description: "查询优惠券规则",
		Tags:        []string{"promotion", "coupon"},
		Required:    []string{"couponIds"},
		Parameters:  map[string]any{"couponIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Promotion == nil {
			return nil, fmt.Errorf("promotion RPC 未配置")
		}
		return c.Promotion.QueryDiscountRules(ctx, &pbPromotion.CouponIdsReq{CouponIds: pInt64List(p, "couponIds")})
	})

	reg.Register("promotion", a, url)
}

// ========== remark / search / message / auth agents ==========

func buildRemarkAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("RemarkAgent", "评论模块：点赞查询", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "is_biz_liked",
		Description: "查询用户是否点赞过某些业务",
		Tags:        []string{"remark", "like"},
		Required:    []string{"bizIds"},
		Parameters: map[string]any{
			"bizIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
			"userId": map[string]any{"type": "integer"},
		},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Remark == nil {
			return nil, fmt.Errorf("remark RPC 未配置")
		}
		return c.Remark.IsBizLiked(ctx, &pbRemark.BizIdsReq{
			BizIds: pInt64List(p, "bizIds"), UserId: pInt64(p, "userId"),
		})
	})
	reg.Register("remark", a, url)
}

func buildSearchAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("SearchAgent", "搜索模块：按名称搜索课程ID", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "search_course_ids",
		Description: "根据课程名称搜索课程ID",
		Tags:        []string{"search", "course"},
		Required:    []string{"keyword"},
		Parameters:  map[string]any{"keyword": map[string]any{"type": "string"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Search == nil {
			return nil, fmt.Errorf("search RPC 未配置")
		}
		return c.Search.QueryCoursesIdByName(ctx, &pbSearch.KeywordReq{Keyword: pStr(p, "keyword")})
	})
	reg.Register("search", a, url)
}

func buildMessageAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("MessageAgent", "消息模块：短信发送（敏感）", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "send_sms",
		Description: "发送短信通知",
		Tags:        []string{"message", "sms"},
		Required:    []string{"phone", "templateCode"},
		Sensitive:   true,
		Risk:        "write",
		Parameters: map[string]any{
			"phone":         map[string]any{"type": "string", "description": "手机号"},
			"templateCode":  map[string]any{"type": "string", "description": "短信模板编码"},
			"templateParam": map[string]any{"type": "string", "description": "模板参数JSON"},
		},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Message == nil {
			return nil, fmt.Errorf("message RPC 未配置")
		}
		return c.Message.SendSms(ctx, &pbMessage.SmsReq{
			Phone: pStr(p, "phone"), TemplateCode: pStr(p, "templateCode"), TemplateParam: pStr(p, "templateParam"),
		})
	})
	reg.Register("message", a, url)
}

func buildKnowledgeAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("KnowledgeAgent", "知识库模块：平台介绍、售后、活动、规则等（RAG 检索增强）", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "search_knowledge",
		Description: "检索天机学堂知识库（平台介绍、售后、活动、规则、社区等）",
		Tags:        []string{"rag", "knowledge"},
		Required:    []string{"question"},
		Parameters:  map[string]any{"question": map[string]any{"type": "string", "description": "用户问题"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Knowledge == nil {
			return nil, fmt.Errorf("知识库未启用")
		}
		res, err := c.Knowledge.Query(ctx, pStr(p, "question"))
		if err != nil {
			return nil, err
		}
		docs := make([]map[string]any, 0, len(res.Documents))
		for _, d := range res.Documents {
			docs = append(docs, map[string]any{
				"source": d.Source, "question": d.Question, "section": d.Section,
				"content": d.Content, "score": d.Score,
			})
		}
		return map[string]any{"fromCache": res.FromCache, "total": len(docs), "documents": docs}, nil
	})
	reg.Register("knowledge", a, url)
}

func buildAuthAgent(c *Clients, reg *Registry, url string) {
	a := NewAgent("AuthAgent", "权限模块：角色与权限查询", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "get_role",
		Description: "根据ID查询角色",
		Tags:        []string{"auth", "role"},
		Required:    []string{"roleId"},
		Parameters:  map[string]any{"roleId": map[string]any{"type": "integer"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Auth == nil {
			return nil, fmt.Errorf("auth RPC 未配置")
		}
		return c.Auth.QueryRoleById(ctx, &pbAuth.RoleIdReq{Id: pInt64(p, "roleId")})
	})
	a.Register(&ToolSpec{
		Name:        "list_roles",
		Description: "查询所有角色",
		Tags:        []string{"auth", "role"},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		if c.Auth == nil {
			return nil, fmt.Errorf("auth RPC 未配置")
		}
		return c.Auth.ListAllRoles(ctx, &pbAuth.Empty{})
	})
	reg.Register("auth", a, url)
}

// ========== param helpers ==========

func pStr(p map[string]any, key string) string {
	if v, ok := p[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func pInt(p map[string]any, key string) int {
	switch v := p[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	}
	return 0
}

func pInt64(p map[string]any, key string) int64 {
	switch v := p[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case int32:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}

func pInt32(p map[string]any, key string) int32 {
	return int32(pInt64(p, key))
}

func pBool(p map[string]any, key string) bool {
	switch v := p[key].(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true") || v == "1"
	}
	return false
}

func pInt64List(p map[string]any, key string) []int64 {
	switch v := p[key].(type) {
	case []int64:
		return v
	case []any:
		out := make([]int64, 0, len(v))
		for _, item := range v {
			switch n := item.(type) {
			case int64:
				out = append(out, n)
			case float64:
				out = append(out, int64(n))
			case int:
				out = append(out, int64(n))
			case string:
				if x, err := strconv.ParseInt(n, 10, 64); err == nil {
					out = append(out, x)
				}
			}
		}
		return out
	case int64:
		return []int64{v}
	case float64:
		return []int64{int64(v)}
	case string:
		return allNums(v)
	}
	return nil
}
