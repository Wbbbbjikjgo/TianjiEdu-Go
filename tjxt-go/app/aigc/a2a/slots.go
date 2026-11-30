package a2a

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	reCourseId = regexp.MustCompile(`课程\s*(?:id|ID|编号)?\s*[:：]?\s*(\d+)`)
	reOrderId  = regexp.MustCompile(`订单\s*(?:id|ID|编号)?\s*[:：]?\s*(\d+)`)
	reCouponId = regexp.MustCompile(`(?:优惠券|券)\s*(?:id|ID|编号)?\s*[:：]?\s*(\d+)`)
	reRoleId   = regexp.MustCompile(`角色\s*(?:id|ID)?\s*[:：]?\s*(\d+)`)
	reUserId   = regexp.MustCompile(`用户\s*(?:id|ID)?\s*[:：]?\s*(\d+)`)
	rePhone    = regexp.MustCompile(`1[3-9]\d{9}`)
	reAllNums  = regexp.MustCompile(`\d+`)
	reKeyword  = regexp.MustCompile(`(?:搜索|查找|查询|推荐|找|学|关于)\s*([\p{Han}A-Za-z0-9+#\.]{2,20})`)
)

var techKeywords = []string{
	"Java", "Go", "Python", "Vue", "React", "TypeScript", "Node", "MySQL",
	"Redis", "Spring", "Docker", "Kubernetes", "AI", "LLM", "RAG", "前端", "后端",
	"微服务", "算法", "数据结构", "机器学习", "大数据",
}

var statusWords = map[string]int{
	"待支付": 1, "已支付": 2, "已关闭": 3, "已完成": 4, "已报名": 5, "已退款": 6,
}

// SlotFiller 教育业务槽位提取
type SlotFiller struct{}

func NewSlotFiller() *SlotFiller { return &SlotFiller{} }

func (f *SlotFiller) Fill(text string) map[string]any {
	slots := make(map[string]any)

	if m := reCourseId.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			slots["courseId"] = v
		}
	}
	if m := reOrderId.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			slots["orderId"] = v
		}
	}
	if m := reCouponId.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			slots["couponId"] = v
			slots["couponIds"] = []int64{v}
		}
	}
	if m := reRoleId.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			slots["roleId"] = v
		}
	}
	if m := reUserId.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			slots["userId"] = v
		}
	}
	if p := rePhone.FindString(text); p != "" {
		slots["phone"] = p
	}
	if strings.Contains(text, "免费") {
		slots["free"] = true
	}
	for word, code := range statusWords {
		if strings.Contains(text, word) {
			slots["status"] = int32(code)
			break
		}
	}

	// 技术关键词
	lower := strings.ToLower(text)
	for _, kw := range techKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			slots["keyword"] = kw
			break
		}
	}
	// 结构化关键词（搜索/推荐 XXX）
	if _, ok := slots["keyword"]; !ok {
		if m := reKeyword.FindStringSubmatch(text); len(m) == 2 {
			kw := strings.TrimSpace(m[1])
			kw = strings.TrimSuffix(kw, "的课程")
			kw = strings.TrimSuffix(kw, "课程")
			if kw != "" {
				slots["keyword"] = kw
			}
		}
	}
	// 多个课程ID
	if nums := allNums(text); len(nums) >= 2 && strings.Contains(text, "课程") {
		slots["courseIds"] = nums
	} else if _, ok := slots["courseId"]; ok {
		slots["courseIds"] = []int64{slots["courseId"].(int64)}
	}
	// 题目标题/ID
	if strings.Contains(text, "题目") || strings.Contains(text, "试题") {
		slots["questionIds"] = allNums(text)
	}
	if strings.Contains(text, "学生") {
		slots["studentIds"] = allNums(text)
	}
	if strings.Contains(text, "点赞") {
		slots["bizIds"] = allNums(text)
	}
	return slots
}

func allNums(text string) []int64 {
	raw := reAllNums.FindAllString(text, -1)
	out := make([]int64, 0, len(raw))
	for _, s := range raw {
		if v, err := strconv.ParseInt(s, 10, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}
