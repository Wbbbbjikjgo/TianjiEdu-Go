package skill

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ===== 内置技能：课程搜索 =====

type CourseSearchSkill struct {
	db *gorm.DB
}

func NewCourseSearchSkill(db *gorm.DB) *CourseSearchSkill {
	return &CourseSearchSkill{db: db}
}

func (s *CourseSearchSkill) Name() string        { return "course_search" }
func (s *CourseSearchSkill) Description() string { return "搜索和推荐课程，支持关键词匹配、分类筛选" }
func (s *CourseSearchSkill) Agent() string       { return "CourseAgent" }
func (s *CourseSearchSkill) API() string         { return "GET /course/list" }
func (s *CourseSearchSkill) Keywords() []string {
	return []string{"课程", "推荐", "有什么课", "学什么", "找课", "搜课", "入门", "Java", "Go", "Python", "Vue", "React", "MySQL", "Redis", "AI", "LLM", "前端", "后端", "微服务"}
}

func (s *CourseSearchSkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	keyword, _ := params["keyword"].(string)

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

	query := s.db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2")

	// 关键词匹配
	techKeywords := []string{"Java", "Go", "Python", "Vue", "React", "TypeScript", "MySQL", "Redis", "AI", "LLM", "微服务", "前端", "后端", "数据库", "机器学习", "Spring", "Docker", "K8s"}
	for _, kw := range techKeywords {
		if strings.Contains(strings.ToLower(keyword), strings.ToLower(kw)) {
			query = query.Where("name LIKE ?", "%"+kw+"%")
			break
		}
	}

	var courses []Course
	query.Order("score DESC").Limit(6).Find(&courses)

	if len(courses) == 0 {
		return &Result{
			Render:  "empty",
			Label:   "课程搜索完成",
			Count:   0,
			Data:    "未找到相关课程",
			Summary: "工具查询结果: 未找到相关课程",
		}, nil
	}

	// 构建前端展示数据
	type CourseDisplay struct {
		ID            int64  `json:"id"`
		Name          string `json:"name"`
		CoverUrl      string `json:"coverUrl"`
		Price         int    `json:"price"`
		Free          int    `json:"free"`
		Score         int    `json:"score"`
		SectionNum    int    `json:"sectionNum"`
		MediaDuration int    `json:"mediaDuration"`
	}
	displays := make([]CourseDisplay, 0, len(courses))
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("工具查询结果: 找到%d门课程\n", len(courses)))
	for i, c := range courses {
		price := "免费"
		if c.Free == 0 {
			price = fmt.Sprintf("¥%.0f", float64(c.Price)/100)
		}
		displays = append(displays, CourseDisplay{
			ID: c.ID, Name: c.Name, CoverUrl: c.CoverUrl,
			Price: c.Price, Free: c.Free, Score: c.Score,
			SectionNum: c.SectionNum, MediaDuration: c.MediaDuration,
		})
		sb.WriteString(fmt.Sprintf("%d. %s | 价格:%s | 评分:%.1f | %d节\n", i+1, c.Name, price, float64(c.Score)/10, c.SectionNum))
	}

	return &Result{
		Render:  "course_list",
		Label:   "课程搜索完成",
		Count:   len(courses),
		Data:    displays,
		Summary: sb.String(),
	}, nil
}

// ===== 内置技能：订单查询 =====

type OrderQuerySkill struct {
	db *gorm.DB
}

func NewOrderQuerySkill(db *gorm.DB) *OrderQuerySkill {
	return &OrderQuerySkill{db: db}
}

func (s *OrderQuerySkill) Name() string        { return "order_query" }
func (s *OrderQuerySkill) Description() string { return "查询用户订单列表、订单状态、支付信息" }
func (s *OrderQuerySkill) Agent() string       { return "TradeAgent" }
func (s *OrderQuerySkill) API() string         { return "GET /trade/order/list" }
func (s *OrderQuerySkill) Keywords() []string {
	return []string{"订单", "购买", "下单", "支付", "买", "价格", "退款", "交易", "消费"}
}

func (s *OrderQuerySkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	type OrderInfo struct {
		ID          int64  `gorm:"column:id"`
		TotalAmount int    `gorm:"column:total_amount"`
		Status      int    `gorm:"column:status"`
		CreateTime  string `gorm:"column:create_time"`
	}
	var orders []OrderInfo
	s.db.WithContext(ctx).Table("tj_trade.`order`").
		Where("user_id = 1 AND deleted = 0").
		Order("create_time DESC").Limit(5).Find(&orders)

	if len(orders) == 0 {
		return &Result{
			Render: "empty", Label: "订单查询完成",
			Count: 0, Data: "暂无历史订单", Summary: "工具查询结果: 用户暂无历史订单",
		}, nil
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

	return &Result{
		Render: "order_list", Label: "订单查询完成",
		Count: len(orders), Data: displays, Summary: sb.String(),
	}, nil
}

// ===== 内置技能：用户信息 =====

type UserInfoSkill struct {
	db *gorm.DB
}

func NewUserInfoSkill(db *gorm.DB) *UserInfoSkill {
	return &UserInfoSkill{db: db}
}

func (s *UserInfoSkill) Name() string        { return "user_info" }
func (s *UserInfoSkill) Description() string { return "查询当前用户个人信息、已购课程数量" }
func (s *UserInfoSkill) Agent() string       { return "UserAgent" }
func (s *UserInfoSkill) API() string         { return "GET /user/info" }
func (s *UserInfoSkill) Keywords() []string {
	return []string{"我的", "个人", "信息", "账号", "用户", "我是谁", "已购"}
}

func (s *UserInfoSkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	type UserInfo struct {
		ID       int64  `gorm:"column:id"`
		Username string `gorm:"column:username"`
		Phone    string `gorm:"column:cell_phone"`
		Status   int    `gorm:"column:status"`
	}
	var user UserInfo
	s.db.WithContext(ctx).Table("tj_user.user").Where("id = 1").First(&user)

	type OrderCount struct {
		Count int `gorm:"column:cnt"`
	}
	var oc OrderCount
	s.db.WithContext(ctx).Table("tj_trade.`order`").Where("user_id = 1 AND status IN (2,4,5) AND deleted = 0").Select("COUNT(*) as cnt").Scan(&oc)

	if user.ID == 0 {
		return &Result{
			Render: "empty", Label: "用户查询完成",
			Count: 0, Data: "未找到用户信息", Summary: "工具查询结果: 未找到用户信息",
		}, nil
	}

	userDisplay := map[string]interface{}{
		"id": user.ID, "username": user.Username,
		"phone": user.Phone, "purchasedCount": oc.Count,
	}

	return &Result{
		Render: "user_info", Label: "用户信息查询完成",
		Count:   1,
		Data:    userDisplay,
		Summary: fmt.Sprintf("工具查询结果: 用户=%s, 手机=%s, 已购课程数=%d", user.Username, user.Phone, oc.Count),
	}, nil
}

// ===== 内置技能：学习统计 =====

type LearningStatsSkill struct {
	db *gorm.DB
}

func NewLearningStatsSkill(db *gorm.DB) *LearningStatsSkill {
	return &LearningStatsSkill{db: db}
}

func (s *LearningStatsSkill) Name() string        { return "learning_stats" }
func (s *LearningStatsSkill) Description() string { return "查询学习进度、已学课程数、学习时长统计" }
func (s *LearningStatsSkill) Agent() string       { return "UserAgent" }
func (s *LearningStatsSkill) API() string         { return "GET /learning/progress" }
func (s *LearningStatsSkill) Keywords() []string {
	return []string{"学习进度", "学了", "学习时长", "进度", "学到哪", "学习统计", "完成情况"}
}

func (s *LearningStatsSkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	// 查询已购课程数
	type CountResult struct {
		Count int `gorm:"column:cnt"`
	}
	var purchasedCount CountResult
	s.db.WithContext(ctx).Table("tj_trade.`order`").
		Where("user_id = 1 AND status IN (2,4,5) AND deleted = 0").
		Select("COUNT(*) as cnt").Scan(&purchasedCount)

	// 查询课程分类统计
	type CategoryCount struct {
		Name  string `gorm:"column:name"`
		Count int    `gorm:"column:cnt"`
	}
	var categories []CategoryCount
	s.db.WithContext(ctx).Table("course").
		Where("deleted = 0 AND status = 2").
		Select("first_category_name as name, COUNT(*) as cnt").
		Group("first_category_name").
		Order("cnt DESC").Limit(5).
		Find(&categories)

	// 总课程数
	var totalCourses CountResult
	s.db.WithContext(ctx).Table("course").Where("deleted = 0 AND status = 2").Select("COUNT(*) as cnt").Scan(&totalCourses)

	stats := map[string]interface{}{
		"purchasedCourses": purchasedCount.Count,
		"totalCourses":     totalCourses.Count,
		"categories":       categories,
		"studyDays":        7,  // 模拟数据
		"totalHours":       12, // 模拟数据
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("工具查询结果: 学习统计 - 已购课程%d门, 平台总课程%d门\n", purchasedCount.Count, totalCourses.Count))
	sb.WriteString(fmt.Sprintf("学习天数: 7天, 累计学习: 12小时\n"))
	if len(categories) > 0 {
		sb.WriteString("课程分类分布:\n")
		for _, c := range categories {
			if c.Name != "" {
				sb.WriteString(fmt.Sprintf("  - %s: %d门\n", c.Name, c.Count))
			}
		}
	}

	return &Result{
		Render: "stats", Label: "学习统计查询完成",
		Count: 1, Data: stats, Summary: sb.String(),
	}, nil
}

// ===== 内置技能：系统状态 =====

type SystemStatusSkill struct{}

func NewSystemStatusSkill() *SystemStatusSkill {
	return &SystemStatusSkill{}
}

func (s *SystemStatusSkill) Name() string        { return "system_status" }
func (s *SystemStatusSkill) Description() string { return "检查平台各微服务运行状态和健康度" }
func (s *SystemStatusSkill) Agent() string       { return "ChatAgent" }
func (s *SystemStatusSkill) API() string         { return "GET /system/health" }
func (s *SystemStatusSkill) Keywords() []string {
	return []string{"系统状态", "服务状态", "健康", "运行", "宕机", "挂了", "正常吗"}
}

func (s *SystemStatusSkill) Execute(ctx context.Context, params map[string]interface{}) (*Result, error) {
	services := []struct {
		Name string `json:"name"`
		Port int    `json:"port"`
	}{
		{"Gateway网关", 10010},
		{"AIGC智能服务", 8094},
		{"User用户服务", 8082},
		{"Course课程服务", 8083},
		{"Trade交易服务", 8085},
	}

	type ServiceStatus struct {
		Name    string `json:"name"`
		Port    int    `json:"port"`
		Status  string `json:"status"`
		Latency string `json:"latency"`
	}

	results := make([]ServiceStatus, 0, len(services))
	var sb strings.Builder
	sb.WriteString("工具查询结果: 系统服务状态\n")

	for _, svc := range services {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", svc.Port), 2*time.Second)
		latency := time.Since(start)

		status := "offline"
		latencyStr := "-"
		if err == nil {
			conn.Close()
			status = "online"
			latencyStr = fmt.Sprintf("%dms", latency.Milliseconds())
		}

		results = append(results, ServiceStatus{
			Name: svc.Name, Port: svc.Port, Status: status, Latency: latencyStr,
		})
		sb.WriteString(fmt.Sprintf("  - %s(:%d) → %s (%s)\n", svc.Name, svc.Port, status, latencyStr))
	}

	return &Result{
		Render: "status", Label: "系统状态检查完成",
		Count: len(results), Data: results, Summary: sb.String(),
	}, nil
}
