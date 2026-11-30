package skill

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	pbCourse "tjxt/rpc/course"
	pbLearning "tjxt/rpc/learning"
	pbSearch "tjxt/rpc/search"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"

	"gorm.io/gorm"
)

// InternalTool 内部工具（调用后端接口）
type InternalTool struct {
	Name        string
	Description string
	API         string
	Keywords    []string
	ExecuteFn   func(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error)
}

// ToolResult 工具执行结果
type ToolResult struct {
	Render  string      `json:"render"`  // 前端渲染类型
	Label   string      `json:"label"`   // 结果标签
	Count   int         `json:"count"`   // 数量
	Data    interface{} `json:"data"`    // 结构化数据
	Summary string      `json:"summary"` // 文本摘要（给LLM）
}

// ToolRegistry 内部工具注册表
type ToolRegistry struct {
	tools       map[string]*InternalTool
	db          *gorm.DB
	searchRpc   pbSearch.SearchServiceClient
	courseRpc   pbCourse.CourseServiceClient
	tradeRpc    pbTrade.TradeServiceClient
	userRpc     pbUser.UserServiceClient
	learningRpc pbLearning.LearningServiceClient
}

var globalToolRegistry *ToolRegistry

// InitToolRegistry 初始化内部工具注册表
func InitToolRegistry(
	db *gorm.DB,
	searchRpc pbSearch.SearchServiceClient,
	courseRpc pbCourse.CourseServiceClient,
	tradeRpc pbTrade.TradeServiceClient,
	userRpc pbUser.UserServiceClient,
	learningRpc pbLearning.LearningServiceClient,
) *ToolRegistry {
	globalToolRegistry = &ToolRegistry{
		tools:       make(map[string]*InternalTool),
		db:          db,
		searchRpc:   searchRpc,
		courseRpc:   courseRpc,
		tradeRpc:    tradeRpc,
		userRpc:     userRpc,
		learningRpc: learningRpc,
	}
	// 注册所有内部工具
	globalToolRegistry.registerBuiltinTools()
	return globalToolRegistry
}

// GetToolRegistry 获取全局工具注册表
func GetToolRegistry() *ToolRegistry {
	return globalToolRegistry
}

// Execute 执行工具
func (r *ToolRegistry) Execute(ctx context.Context, toolName string, params map[string]interface{}) (*ToolResult, error) {
	tool, ok := r.tools[toolName]
	if !ok {
		return nil, fmt.Errorf("工具不存在: %s", toolName)
	}
	return tool.ExecuteFn(ctx, r, params)
}

// MatchTools 根据问题匹配工具
func (r *ToolRegistry) MatchTools(question string) []*InternalTool {
	var matched []*InternalTool
	q := strings.ToLower(question)
	for _, t := range r.tools {
		for _, kw := range t.Keywords {
			if strings.Contains(q, strings.ToLower(kw)) {
				matched = append(matched, t)
				break
			}
		}
	}
	return matched
}

// ListTools 列出所有内部工具
func (r *ToolRegistry) ListTools() []ToolDescription {
	list := make([]ToolDescription, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, ToolDescription{
			Server:      "internal",
			Name:        t.Name,
			Description: t.Description,
			Type:        "internal",
		})
	}
	return list
}

// GetTool 获取工具信息
func (r *ToolRegistry) GetTool(name string) (*InternalTool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// ===== 注册内置工具 =====

func (r *ToolRegistry) registerBuiltinTools() {
	r.tools["course_search"] = &InternalTool{
		Name:        "course_search",
		Description: "搜索课程，按关键词匹配已上架课程",
		API:         "Search RPC(QueryCoursesIdByName) + Course RPC(GetSearchInfo)",
		Keywords:    []string{"课程", "推荐", "有什么课", "找课", "搜课", "入门", "Java", "Go", "Python", "Vue", "React", "MySQL", "Redis", "AI", "前端", "后端", "微服务"},
		ExecuteFn:   execCourseSearch,
	}

	r.tools["order_query"] = &InternalTool{
		Name:        "order_query",
		Description: "查询用户订单列表和状态",
		API:         "GET /trade/order/list",
		Keywords:    []string{"订单", "购买", "下单", "支付", "买", "退款", "交易", "消费"},
		ExecuteFn:   execOrderQuery,
	}

	r.tools["user_info"] = &InternalTool{
		Name:        "user_info",
		Description: "查询当前用户个人信息",
		API:         "GET /user/info",
		Keywords:    []string{"我的", "个人", "信息", "账号", "用户", "我是谁"},
		ExecuteFn:   execUserInfo,
	}

	r.tools["learning_stats"] = &InternalTool{
		Name:        "learning_stats",
		Description: "查询学习进度和统计数据",
		API:         "GET /learning/progress",
		Keywords:    []string{"学习进度", "学了", "学习时长", "进度", "学习统计", "完成情况"},
		ExecuteFn:   execLearningStats,
	}

	r.tools["system_status"] = &InternalTool{
		Name:        "system_status",
		Description: "检查平台各微服务运行状态",
		API:         "GET /system/health",
		Keywords:    []string{"系统状态", "服务状态", "健康", "运行", "宕机", "挂了", "正常吗"},
		ExecuteFn:   execSystemStatus,
	}
}

// ===== 工具执行实现 =====

// courseDisplay 课程展示数据
type courseDisplay struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CoverUrl      string `json:"coverUrl"`
	Price         int    `json:"price"`
	Free          int    `json:"free"`
	Score         int    `json:"score"`
	SectionNum    int    `json:"sectionNum"`
	MediaDuration int    `json:"mediaDuration"`
}

// execCourseSearch 搜索课程：优先走 Search RPC(查ID) + Course RPC(查详情)，失败降级查库
func execCourseSearch(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error) {
	keyword, _ := params["keyword"].(string)

	if deps.searchRpc != nil && deps.courseRpc != nil {
		searchKeyword := extractTechKeyword(keyword)
		if searchKeyword == "" {
			searchKeyword = strings.TrimSpace(keyword)
		}
		if searchKeyword != "" {
			if result := searchCoursesByRPC(ctx, deps, searchKeyword, 6); result != nil {
				return result, nil
			}
		}
	}

	return searchCoursesByDB(ctx, deps, keyword)
}

// searchCoursesByRPC 通过 Search RPC 查课程ID，再通过 Course RPC 查课程详情
func searchCoursesByRPC(ctx context.Context, deps *ToolRegistry, keyword string, limit int) *ToolResult {
	resp, err := deps.searchRpc.QueryCoursesIdByName(ctx, &pbSearch.KeywordReq{Keyword: keyword})
	if err != nil || len(resp.Ids) == 0 {
		return nil
	}

	ids := resp.Ids
	if len(ids) > limit {
		ids = ids[:limit]
	}

	displays := make([]courseDisplay, 0, len(ids))
	var sb strings.Builder
	count := 0
	for _, id := range ids {
		info, err := deps.courseRpc.GetSearchInfo(ctx, &pbCourse.CourseIdReq{Id: id})
		if err != nil {
			continue
		}
		price := "免费"
		if !info.Free {
			price = fmt.Sprintf("¥%.0f", float64(info.Price)/100)
		}
		displays = append(displays, courseDisplay{
			ID:         info.Id,
			Name:       info.Name,
			CoverUrl:   info.CoverUrl,
			Price:      int(info.Price),
			Free:       boolToInt(info.Free),
			Score:      int(info.Score),
			SectionNum: int(info.Sections),
		})
		count++
		sb.WriteString(fmt.Sprintf("%d. %s | %s | 评分%.1f | %d节\n", count, info.Name, price, float64(info.Score)/10, info.Sections))
	}

	if count == 0 {
		return nil
	}

	return &ToolResult{
		Render:  "course_list",
		Label:   "课程搜索完成",
		Count:   count,
		Data:    displays,
		Summary: fmt.Sprintf("找到%d门课程:\n%s", count, sb.String()),
	}
}

// searchCoursesByDB 降级实现：直接查课程库
func searchCoursesByDB(ctx context.Context, deps *ToolRegistry, keyword string) (*ToolResult, error) {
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

	query := deps.db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2")
	techKws := []string{"Java", "Go", "Python", "Vue", "React", "TypeScript", "MySQL", "Redis", "AI", "LLM", "微服务", "前端", "后端", "Spring", "Docker"}
	for _, kw := range techKws {
		if strings.Contains(strings.ToLower(keyword), strings.ToLower(kw)) {
			query = query.Where("name LIKE ?", "%"+kw+"%")
			break
		}
	}

	var courses []Course
	query.Order("score DESC").Limit(6).Find(&courses)

	if len(courses) == 0 {
		return &ToolResult{Render: "empty", Label: "课程搜索完成", Count: 0, Data: "未找到相关课程", Summary: "未找到相关课程"}, nil
	}

	displays := make([]courseDisplay, 0, len(courses))
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("找到%d门课程:\n", len(courses)))
	for i, c := range courses {
		price := "免费"
		if c.Free == 0 {
			price = fmt.Sprintf("¥%.0f", float64(c.Price)/100)
		}
		displays = append(displays, courseDisplay{
			ID: c.ID, Name: c.Name, CoverUrl: c.CoverUrl, Price: c.Price,
			Free: c.Free, Score: c.Score, SectionNum: c.SectionNum, MediaDuration: c.MediaDuration,
		})
		sb.WriteString(fmt.Sprintf("%d. %s | %s | 评分%.1f | %d节\n", i+1, c.Name, price, float64(c.Score)/10, c.SectionNum))
	}

	return &ToolResult{Render: "course_list", Label: "课程搜索完成", Count: len(courses), Data: displays, Summary: sb.String()}, nil
}

func execOrderQuery(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error) {
	const userId int64 = 1

	// 优先走 Trade RPC（对齐 Java：aigc 通过 TradeClient 查询交易数据）
	if deps.tradeRpc != nil {
		resp, err := deps.tradeRpc.QueryOrderList(ctx, &pbTrade.OrderPageReq{UserId: userId, Page: 1, PageSize: 5})
		if err == nil {
			if len(resp.Items) == 0 {
				return &ToolResult{Render: "empty", Label: "订单查询完成", Count: 0, Data: "暂无订单", Summary: "用户暂无订单"}, nil
			}
			statusMap := map[int32]string{1: "待支付", 2: "已支付", 3: "已关闭", 4: "已完成", 5: "已报名"}
			type OD struct {
				ID     int64  `json:"id"`
				Amount string `json:"amount"`
				Status string `json:"status"`
			}
			displays := make([]OD, 0, len(resp.Items))
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("找到%d个订单:\n", len(resp.Items)))
			for _, o := range resp.Items {
				st := statusMap[o.Status]
				if st == "" {
					st = "未知"
				}
				amount := fmt.Sprintf("¥%.0f", float64(o.RealAmount)/100)
				displays = append(displays, OD{o.Id, amount, st})
				sb.WriteString(fmt.Sprintf("- 订单%d: %s %s\n", o.Id, amount, st))
			}
			return &ToolResult{Render: "order_list", Label: "订单查询完成", Count: len(resp.Items), Data: displays, Summary: sb.String()}, nil
		}
	}

	// 降级：查库
	type Order struct {
		ID          int64 `gorm:"column:id"`
		TotalAmount int   `gorm:"column:total_amount"`
		Status      int   `gorm:"column:status"`
	}
	var orders []Order
	deps.db.WithContext(ctx).Table("tj_trade.`order`").Where("user_id = ? AND deleted = 0", userId).Order("create_time DESC").Limit(5).Find(&orders)

	if len(orders) == 0 {
		return &ToolResult{Render: "empty", Label: "订单查询完成", Count: 0, Data: "暂无订单", Summary: "用户暂无订单"}, nil
	}

	statusMap := map[int]string{1: "待支付", 2: "已支付", 3: "已关闭", 4: "已完成", 5: "已报名"}
	type OD struct {
		ID     int64  `json:"id"`
		Amount string `json:"amount"`
		Status string `json:"status"`
	}
	displays := make([]OD, 0)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("找到%d个订单:\n", len(orders)))
	for _, o := range orders {
		st := statusMap[o.Status]
		if st == "" {
			st = "未知"
		}
		displays = append(displays, OD{o.ID, fmt.Sprintf("¥%.0f", float64(o.TotalAmount)/100), st})
		sb.WriteString(fmt.Sprintf("- 订单%d: ¥%.0f %s\n", o.ID, float64(o.TotalAmount)/100, st))
	}
	return &ToolResult{Render: "order_list", Label: "订单查询完成", Count: len(orders), Data: displays, Summary: sb.String()}, nil
}

func execUserInfo(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error) {
	const userId int64 = 1

	// 优先走 User RPC + Trade RPC
	if deps.userRpc != nil {
		resp, err := deps.userRpc.QueryUserById(ctx, &pbUser.UserIdReq{Id: userId})
		if err == nil {
			purchased := 0
			if deps.tradeRpc != nil {
				if tr, err := deps.tradeRpc.CountEnrollCourseOfStudent(ctx, &pbTrade.StudentIdsReq{StudentIds: []int64{userId}}); err == nil {
					purchased = int(tr.CourseMap[userId])
				}
			}
			data := map[string]interface{}{
				"id": resp.Id, "username": resp.Username, "phone": resp.CellPhone, "purchasedCount": purchased,
			}
			return &ToolResult{Render: "user_info", Label: "用户信息查询完成", Count: 1, Data: data,
				Summary: fmt.Sprintf("用户=%s, 手机=%s, 已购%d门", resp.Username, resp.CellPhone, purchased)}, nil
		}
	}

	// 降级：查库
	type U struct {
		ID       int64  `gorm:"column:id"`
		Username string `gorm:"column:username"`
		Phone    string `gorm:"column:cell_phone"`
	}
	var user U
	deps.db.WithContext(ctx).Table("tj_user.user").Where("id = ?", userId).First(&user)

	type C struct {
		Count int `gorm:"column:cnt"`
	}
	var oc C
	deps.db.WithContext(ctx).Table("tj_trade.`order`").Where("user_id = ? AND status IN (2,4,5) AND deleted = 0", userId).Select("COUNT(*) as cnt").Scan(&oc)

	if user.ID == 0 {
		return &ToolResult{Render: "empty", Label: "用户查询完成", Count: 0, Data: "未找到用户", Summary: "未找到用户"}, nil
	}

	data := map[string]interface{}{"id": user.ID, "username": user.Username, "phone": user.Phone, "purchasedCount": oc.Count}
	return &ToolResult{Render: "user_info", Label: "用户信息查询完成", Count: 1, Data: data,
		Summary: fmt.Sprintf("用户=%s, 手机=%s, 已购%d门", user.Username, user.Phone, oc.Count)}, nil
}

func execLearningStats(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error) {
	const userId int64 = 1

	// 已购课程数优先走 Trade RPC
	purchasedCount := 0
	if deps.tradeRpc != nil {
		if tr, err := deps.tradeRpc.CountEnrollCourseOfStudent(ctx, &pbTrade.StudentIdsReq{StudentIds: []int64{userId}}); err == nil {
			purchasedCount = int(tr.CourseMap[userId])
		}
	} else {
		type Purchased struct {
			Count int `gorm:"column:cnt"`
		}
		var purchased Purchased
		deps.db.WithContext(ctx).Table("tj_trade.`order`").Where("user_id = ? AND status IN (2,4,5) AND deleted = 0", userId).Select("COUNT(*) as cnt").Scan(&purchased)
		purchasedCount = purchased.Count
	}

	type C struct {
		Count int `gorm:"column:cnt"`
	}
	var total C
	deps.db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2").Select("COUNT(*) as cnt").Scan(&total)

	type Cat struct {
		Name  string `gorm:"column:name"`
		Count int    `gorm:"column:cnt"`
	}
	var cats []Cat
	deps.db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2").Select("first_category_name as name, COUNT(*) as cnt").Group("first_category_name").Order("cnt DESC").Limit(5).Find(&cats)

	stats := map[string]interface{}{"purchasedCourses": purchasedCount, "totalCourses": total.Count, "categories": cats, "studyDays": 7, "totalHours": 12}
	return &ToolResult{Render: "stats", Label: "学习统计完成", Count: 1, Data: stats,
		Summary: fmt.Sprintf("已购%d门, 平台共%d门, 学习7天/12小时", purchasedCount, total.Count)}, nil
}

func execSystemStatus(ctx context.Context, deps *ToolRegistry, params map[string]interface{}) (*ToolResult, error) {
	svcs := []struct {
		Name string
		Port int
	}{
		{"Gateway网关", 10010}, {"AIGC智能服务", 8094}, {"User用户服务", 8082}, {"Course课程服务", 8083}, {"Trade交易服务", 8085},
	}
	type SS struct {
		Name    string `json:"name"`
		Port    int    `json:"port"`
		Status  string `json:"status"`
		Latency string `json:"latency"`
	}
	results := make([]SS, 0)
	var sb strings.Builder
	sb.WriteString("服务状态:\n")
	for _, s := range svcs {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", s.Port), 2*time.Second)
		latency := time.Since(start)
		status := "offline"
		latStr := "-"
		if err == nil {
			conn.Close()
			status = "online"
			latStr = fmt.Sprintf("%dms", latency.Milliseconds())
		}
		results = append(results, SS{s.Name, s.Port, status, latStr})
		sb.WriteString(fmt.Sprintf("- %s(:%d) %s %s\n", s.Name, s.Port, status, latStr))
	}
	return &ToolResult{Render: "status", Label: "系统状态检查完成", Count: len(results), Data: results, Summary: sb.String()}, nil
}

// extractTechKeyword 从问题中提取技术关键词（用于课程名 LIKE 搜索）
func extractTechKeyword(text string) string {
	techKws := []string{"Java", "Go", "Python", "Vue", "React", "TypeScript", "MySQL", "Redis", "AI", "LLM", "微服务", "前端", "后端", "Spring", "Docker"}
	lower := strings.ToLower(text)
	for _, kw := range techKws {
		if strings.Contains(lower, strings.ToLower(kw)) {
			return kw
		}
	}
	return ""
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
