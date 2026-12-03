package core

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

	lower := strings.ToLower(text)
	for _, kw := range techKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			slots["keyword"] = kw
			break
		}
	}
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
	if nums := allNums(text); len(nums) >= 2 && strings.Contains(text, "课程") {
		slots["courseIds"] = nums
	} else if v, ok := slots["courseId"]; ok {
		slots["courseIds"] = []int64{v.(int64)}
	}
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

// SlotField 前端「补槽弹窗」的字段描述（不是文字提示，而是结构化表单）。
type SlotField struct {
	Name     string   `json:"name"`              // 参数名
	Label    string   `json:"label"`             // 展示名
	Type     string   `json:"type"`              // string / integer / number / boolean / array
	Desc     string   `json:"desc,omitempty"`    // 说明
	Example  string   `json:"example,omitempty"` // 示例值
	Options  []string `json:"options,omitempty"` // 下拉选项（如有）
	Required bool     `json:"required"`
}

// SlotFill 补槽事件：前端据此弹出表单，用户填写后回传，再 interpret → resume。
type SlotFill struct {
	Tool    string      `json:"tool"`
	Module  string      `json:"module"`
	Summary string      `json:"summary,omitempty"`
	Fields  []SlotField `json:"fields"`
	Message string      `json:"message"`
	// 多意图时可能同时需要补多个工具的参数
	Fills []ToolSlotFill `json:"fills,omitempty"`
}

// ToolSlotFill 单个工具需要补充的字段。
type ToolSlotFill struct {
	Tool    string      `json:"tool"`
	Module  string      `json:"module"`
	Summary string      `json:"summary,omitempty"`
	Fields  []SlotField `json:"fields"`
}

// BuildSlotFields 把缺失参数名转成前端可渲染的表单字段。
func BuildSlotFields(missing []string) []SlotField {
	fields := make([]SlotField, 0, len(missing))
	for _, name := range missing {
		f := SlotField{Name: name, Label: SlotLabel(name), Type: slotType(name), Required: true}
		switch name {
		case "courseId":
			f.Example, f.Desc = "1", "要操作的课程ID"
		case "courseIds":
			f.Example, f.Desc = "1,2", "课程ID列表（多个用逗号分隔）"
		case "orderId":
			f.Example, f.Desc = "10001", "订单ID"
		case "couponId", "couponIds":
			f.Example, f.Desc = "1", "优惠券ID"
		case "roleId":
			f.Example, f.Desc = "1", "角色ID"
		case "userId":
			f.Example, f.Desc = "1", "用户ID"
		case "bizIds":
			f.Example, f.Desc = "1,2", "业务ID列表"
		case "questionIds":
			f.Example, f.Desc = "1,2", "题目ID列表"
		case "keyword":
			f.Example, f.Desc = "Go", "搜索关键词"
		case "phone":
			f.Example, f.Desc = "13800000000", "手机号"
		case "templateCode":
			f.Example, f.Desc = "SMS_001", "短信模板编码"
		case "status":
			f.Example, f.Desc = "2", "状态码"
			f.Options = []string{"1 待支付", "2 已支付", "3 已关闭", "4 已完成", "5 已报名", "6 已退款"}
		}
		fields = append(fields, f)
	}
	return fields
}

// SlotLabel 参数的中文名。
func SlotLabel(key string) string {
	switch key {
	case "courseId":
		return "课程ID"
	case "courseIds":
		return "课程ID列表"
	case "orderId":
		return "订单ID"
	case "couponId", "couponIds":
		return "优惠券ID"
	case "roleId":
		return "角色ID"
	case "userId":
		return "用户ID"
	case "bizIds":
		return "业务ID列表"
	case "questionIds":
		return "题目ID列表"
	case "studentIds":
		return "学生ID列表"
	case "keyword":
		return "关键词"
	case "phone":
		return "手机号"
	case "templateCode":
		return "短信模板编码"
	case "status":
		return "状态"
	case "id":
		return "ID"
	case "paymentType":
		return "支付方式"
	}
	return key
}

func slotType(name string) string {
	switch name {
	case "courseId", "orderId", "couponId", "roleId", "userId", "id", "status", "page", "pageNo", "pageSize":
		return "integer"
	case "free", "confirm", "approve":
		return "boolean"
	case "courseIds", "couponIds", "bizIds", "questionIds", "studentIds", "ids", "phones":
		return "array"
	}
	return "string"
}
