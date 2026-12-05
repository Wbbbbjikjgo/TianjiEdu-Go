package core

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ===== 槽位识别 =====
//
// 设计目标：覆盖 apitools.Catalog() 中全部 API 的参数（不仅仅是几个业务 ID）。
// 采取「双重保险」：
//   1) 正则：针对中文/英文语义（“课程1”“订单号 10001”“courseId=3”）做定向抽取；
//   2) 规则兜底：对形如 `param=value` / `param: value` 的键值对、裸数字与常见枚举词做兜底。
// 抽取到的值统一放到 map[string]any，键名与后端 API 参数名对齐（courseId/couponIds/...）。

// idSpec 描述一个「实体 ID」参数及其中文/英文别名。
type idSpec struct {
	name    string   // 主参数名
	array   string   // 复数参数名（可为空）
	aliases []string // 别名，长词放前面
}

var idSpecs = []idSpec{
	{name: "orderDetailId", aliases: []string{"订单明细", "明细", "orderDetail", "order_detail"}},
	{name: "refundOrderId", aliases: []string{"退款单", "退款订单", "refundOrder", "refund_order"}},
	{name: "payOrderNo", aliases: []string{"支付单", "支付订单", "payOrder", "pay_order"}},
	{name: "bizRefundOrderNo", aliases: []string{"业务退款单", "bizRefundOrder"}},
	{name: "bizOrderNo", aliases: []string{"业务订单", "bizOrder"}},
	{name: "catalogueId", aliases: []string{"目录", "catalogue", "catalog"}},
	{name: "chapterId", aliases: []string{"章", "章节", "chapter"}, array: "chapterIds"},
	{name: "sectionId", aliases: []string{"小节", "课时", "section"}, array: "sectionIds"},
	{name: "questionId", aliases: []string{"题目", "试题", "question"}, array: "questionIds"},
	{name: "templateId", aliases: []string{"通知模板", "模板", "template"}},
	{name: "privilegeId", aliases: []string{"权限", "privilege"}, array: "privilegeIds"},
	{name: "menuId", aliases: []string{"菜单", "menu"}, array: "menuIds"},
	{name: "teacherId", aliases: []string{"教师", "老师", "teacher"}, array: "teacherIds"},
	{name: "studentId", aliases: []string{"学生", "student"}, array: "studentIds"},
	{name: "courseId", aliases: []string{"课程", "course"}, array: "courseIds"},
	{name: "orderId", aliases: []string{"订单", "order"}},
	{name: "couponId", aliases: []string{"优惠券", "券", "coupon"}, array: "couponIds"},
	{name: "roleId", aliases: []string{"角色", "role"}},
	{name: "userId", aliases: []string{"用户", "user"}},
	{name: "bizId", aliases: []string{"业务", "biz"}, array: "bizIds"},
	{name: "mediaId", aliases: []string{"媒资", "media"}, array: "mediaIds"},
	{name: "parentId", aliases: []string{"父级", "父分类", "父菜单", "parent"}},
	{name: "firstCateId", aliases: []string{"一级分类", "firstCate"}},
	{name: "secondCateId", aliases: []string{"二级分类", "secondCate"}},
	{name: "thirdCateId", aliases: []string{"三级分类", "thirdCate"}},
	{name: "cateId1", aliases: []string{"题目一级分类", "cateId1"}},
	{name: "cateId2", aliases: []string{"题目二级分类", "cateId2"}},
	{name: "cateId3", aliases: []string{"题目三级分类", "cateId3"}},
	{name: "id", aliases: []string{"编号", "主键"}},
}

// idRegexps 预编译：别名 + 可选 id/编号 + 可选连接词 + 数字（支持逗号分隔的一串数字）。
var idRegexps = func() []struct {
	spec idSpec
	re   *regexp.Regexp
} {
	connector := `(?:\s*(?:id|ID|Id|编号|号))?\s*(?:是|为|设为|设置为|等于|取|改成|修改为|=|:|：)?\s*`
	out := make([]struct {
		spec idSpec
		re   *regexp.Regexp
	}, 0, len(idSpecs))
	for _, spec := range idSpecs {
		alts := make([]string, 0, len(spec.aliases))
		for _, a := range spec.aliases {
			alts = append(alts, regexp.QuoteMeta(a))
		}
		pat := `(?i)(?:` + strings.Join(alts, "|") + `)` + connector + `(\d+(?:\s*[,，、]\s*\d+)*)`
		out = append(out, struct {
			spec idSpec
			re   *regexp.Regexp
		}{spec: spec, re: regexp.MustCompile(pat)})
	}
	return out
}()

var (
	rePhone     = regexp.MustCompile(`1[3-9]\d{9}`)
	reAllNums   = regexp.MustCompile(`\d+`)
	reKeyword   = regexp.MustCompile(`(?:搜索|查找|查询|推荐|找|学|关于|想看|想学)\s*[「“"]?([\p{Han}A-Za-z0-9+#\.]{2,24})`)
	rePage      = regexp.MustCompile(`第\s*(\d+)\s*页`)
	rePageSize  = regexp.MustCompile(`每页\s*(\d+)\s*(?:条|个|项)`)
	reKV        = regexp.MustCompile(`(?i)([a-zA-Z][a-zA-Z0-9_]*)\s*[:：=]\s*("([^"]*)"|[^\s,，;；]+)`)
	reTitle     = regexp.MustCompile(`(?:标题|题目名|名称)\s*(?:是|为|叫|:)?\s*[「“"]?([^，。,\n」”"]{1,40})`)
	reContent   = regexp.MustCompile(`(?:内容|正文|笔记)\s*(?:是|为|:)?\s*[「“"]?([^。\n」”"]{1,200})`)
	reReason    = regexp.MustCompile(`(?:退款原因|原因)\s*(?:是|为|:)?\s*[「“"]?([^，。,\n」”"]{1,60})`)
	reUsername  = regexp.MustCompile(`用户名\s*(?:是|为|叫|:)?\s*([\p{Han}A-Za-z0-9_@.]{2,30})`)
	reCourseName = regexp.MustCompile(`(?:课程名|课程名称|课程)\s*(?:是|为|叫|:)?\s*[「“"]?([\p{Han}A-Za-z0-9+#\.]{2,30})`)
	reTplCode   = regexp.MustCompile(`(?:模板编码|templateCode)\s*(?:是|为|:)?\s*([A-Za-z0-9_\-]+)`)
	reURL       = regexp.MustCompile(`https?://[^\s，。"']+`)
)

var techKeywords = []string{
	"Java", "Go", "Golang", "Python", "Vue", "React", "TypeScript", "Node", "MySQL",
	"Redis", "Spring", "Docker", "Kubernetes", "AI", "LLM", "RAG", "前端", "后端",
	"微服务", "算法", "数据结构", "机器学习", "大数据",
}

// statusWords 业务状态词 -> 数值（订单状态为主，兼容常见管理状态）。
var statusWords = map[string]int{
	"待支付": 1, "已支付": 2, "已关闭": 3, "已完成": 4, "已报名": 5, "已退款": 6,
	"已取消": 3, "已发货": 4,
}

// boolWords 词 -> 参数名/值（布尔或 0/1）。
type boolWord struct {
	param string
	val   any
}

var boolWords = []struct {
	words []string
	bw    boolWord
}{
	{[]string{"免费", "免费的"}, boolWord{"free", true}},
	{[]string{"私密", "仅自己可见"}, boolWord{"isPrivate", int32(1)}},
	{[]string{"匿名"}, boolWord{"anonymity", int32(1)}},
	{[]string{"隐藏"}, boolWord{"hidden", int32(1)}},
	{[]string{"学完", "已完成学习", "看完了"}, boolWord{"finished", true}},
	{[]string{"同意", "通过审批", "同意退款"}, boolWord{"agree", true}},
	{[]string{"确认", "确定"}, boolWord{"confirm", true}},
}

// SlotFiller 教育业务槽位提取
type SlotFiller struct{}

func NewSlotFiller() *SlotFiller { return &SlotFiller{} }

// Fill 从自然语言中抽取尽可能全的 API 参数。
func (f *SlotFiller) Fill(text string) map[string]any {
	slots := make(map[string]any)
	if strings.TrimSpace(text) == "" {
		return slots
	}

	// 1) 实体 ID：正则 + 复数数组
	for _, item := range idRegexps {
		ms := item.re.FindAllStringSubmatch(text, -1)
		if len(ms) == 0 {
			continue
		}
		var nums []int64
		for _, m := range ms {
			if len(m) < 2 {
				continue
			}
			for _, n := range reAllNums.FindAllString(m[1], -1) {
				if v, err := strconv.ParseInt(n, 10, 64); err == nil {
					nums = append(nums, v)
				}
			}
		}
		nums = dedupInt64(nums)
		if len(nums) == 0 {
			continue
		}
		setIfAbsent(slots, item.spec.name, nums[0])
		if item.spec.array != "" && len(nums) > 1 {
			slots[item.spec.array] = nums
		}
	}

	// 2) 手机号
	if p := rePhone.FindString(text); p != "" {
		setIfAbsent(slots, "phone", p)
		setIfAbsent(slots, "cellPhone", p)
	}

	// 3) 分页
	if m := rePage.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.Atoi(m[1]); err == nil {
			slots["pageNo"] = v
		}
	}
	if m := rePageSize.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.Atoi(m[1]); err == nil {
			slots["pageSize"] = v
		}
	}

	// 4) 布尔/枚举词
	for _, bw := range boolWords {
		for _, w := range bw.words {
			if strings.Contains(text, w) {
				setIfAbsent(slots, bw.bw.param, bw.bw.val)
				break
			}
		}
	}
	for word, code := range statusWords {
		if strings.Contains(text, word) {
			setIfAbsent(slots, "status", int32(code))
			break
		}
	}

	// 5) 关键词 / 课程名
	lower := strings.ToLower(text)
	for _, kw := range techKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			setIfAbsent(slots, "keyword", kw)
			break
		}
	}
	if _, ok := slots["keyword"]; !ok {
		if m := reKeyword.FindStringSubmatch(text); len(m) == 2 {
			kw := trimCourseSuffix(strings.TrimSpace(m[1]))
			if kw != "" {
				slots["keyword"] = kw
			}
		}
	}
	if m := reCourseName.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "name", strings.TrimSpace(m[1]))
	}

	// 6) 文本类字段
	if m := reTitle.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "title", strings.TrimSpace(m[1]))
	}
	if m := reContent.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "content", strings.TrimSpace(m[1]))
	}
	if m := reReason.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "refundReason", strings.TrimSpace(m[1]))
	}
	if m := reUsername.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "username", strings.TrimSpace(m[1]))
	}
	if m := reTplCode.FindStringSubmatch(text); len(m) == 2 {
		setIfAbsent(slots, "templateCode", strings.TrimSpace(m[1]))
	}
	if u := reURL.FindString(text); u != "" {
		setIfAbsent(slots, "coverUrl", u)
		setIfAbsent(slots, "url", u)
	}

	// 7) 规则兜底：显式键值对 param=value / param: value
	for _, m := range reKV.FindAllStringSubmatch(text, -1) {
		if len(m) < 3 {
			continue
		}
		key := m[1]
		val := strings.Trim(m[3], `"'`)
		if val == "" {
			val = strings.Trim(m[2], `"'`)
		}
		if !isKnownParam(key) {
			continue
		}
		if _, exists := slots[key]; exists {
			continue
		}
		slots[key] = coerceParam(key, val)
	}

	// 8) 兜底：出现“课程”+多个数字时给出 courseIds；出现“题目/学生/点赞”时给出复数
	if nums := allNums(text); len(nums) >= 2 {
		if strings.Contains(text, "课程") {
			setIfAbsent(slots, "courseIds", nums)
		}
		if strings.Contains(text, "题目") || strings.Contains(text, "试题") {
			setIfAbsent(slots, "questionIds", nums)
		}
		if strings.Contains(text, "学生") {
			setIfAbsent(slots, "studentIds", nums)
		}
		if strings.Contains(text, "优惠券") || strings.Contains(text, "券") {
			setIfAbsent(slots, "couponIds", nums)
		}
	}
	if strings.Contains(text, "点赞") {
		if nums := allNums(text); len(nums) > 0 {
			setIfAbsent(slots, "bizIds", nums)
		}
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

func dedupInt64(in []int64) []int64 {
	seen := make(map[int64]struct{}, len(in))
	out := make([]int64, 0, len(in))
	for _, v := range in {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

func setIfAbsent(m map[string]any, k string, v any) {
	if _, ok := m[k]; !ok {
		m[k] = v
	}
}

func trimCourseSuffix(s string) string {
	for _, suffix := range []string{"的课程", "课程", "的课", "课"} {
		s = strings.TrimSuffix(s, suffix)
	}
	return strings.TrimSpace(s)
}

// ===== 参数元数据（补槽弹窗 / 类型判断） =====

// paramMeta 描述一个后端 API 参数，供补槽表单直接渲染。
type paramMeta struct {
	Label   string
	Type    string
	Desc    string
	Example string
	Options []string
}

// slotMeta 覆盖 apitools.Catalog() 中出现的全部参数名。
var slotMeta = map[string]paramMeta{
	// 通用分页
	"pageNo":   {"页码", "integer", "第几页，从 1 开始", "1", nil},
	"page":     {"页码", "integer", "第几页（兼容参数）", "1", nil},
	"pageSize": {"每页数量", "integer", "每页返回多少条", "10", nil},
	"keyword":  {"关键词", "string", "搜索/过滤关键词", "Go", nil},
	"name":     {"名称", "string", "名称或关键词", "Go 微服务实战", nil},
	"title":    {"标题", "string", "标题", "", nil},
	"content":  {"内容", "string", "正文内容", "", nil},
	"description": {"描述", "string", "描述内容", "", nil},
	"status":   {"状态", "integer", "业务状态码", "2", []string{"0 禁用", "1 待支付/启用", "2 已支付/上架", "3 已关闭/下架", "4 已完成", "5 已报名", "6 已退款"}},
	"type":     {"类型", "integer", "业务类型", "", nil},
	"free":     {"是否免费", "boolean", "是否只看/标记免费", "true", nil},
	"id":       {"ID", "integer", "记录主键ID", "1", nil},
	"ids":      {"ID列表", "array", "多个ID，逗号分隔", "1,2,3", nil},
	"sortBy":   {"排序方式", "string", "new=最新 hot=最热 缺省按评分", "hot", []string{"new", "hot", "score"}},
	"category": {"分类ID", "integer", "课程分类ID", "", nil},

	// 认证
	"cellPhone":    {"手机号", "string", "登录手机号", "13800000001", nil},
	"password":     {"密码", "string", "登录密码", "123456", nil},
	"oldPassword":  {"旧密码", "string", "原密码", "", nil},
	"newPassword":  {"新密码", "string", "新密码", "", nil},
	"username":     {"用户名", "string", "登录用户名/昵称", "", nil},
	"code":         {"编码", "string", "角色/模板/兑换码等编码", "", nil},
	"parentId":     {"父级ID", "integer", "父分类/父菜单ID，0 表示顶层", "0", nil},
	"hasChildren":  {"是否有子级", "integer", "是否有子菜单 0/1", "", nil},
	"label":        {"菜单名称", "string", "菜单展示名称", "", nil},
	"path":         {"路由", "string", "前端路由路径", "", nil},
	"icon":         {"图标", "string", "图标地址/名称", "", nil},
	"priority":     {"优先级", "integer", "排序优先级，数字越小越靠前", "", nil},
	"menuId":       {"菜单ID", "integer", "菜单ID", "1", nil},
	"menuIds":      {"菜单ID列表", "array", "菜单ID列表，逗号分隔", "1,2", nil},
	"roleId":       {"角色ID", "integer", "角色ID", "1", nil},
	"privilegeId":  {"权限ID", "integer", "权限点ID", "1", nil},
	"privilegeIds": {"权限ID列表", "array", "权限点ID列表", "1,2", nil},
	"intro":        {"权限说明", "string", "权限点说明", "", nil},
	"method":       {"HTTP方法", "string", "权限对应的请求方法", "GET", nil},
	"uri":          {"接口地址", "string", "权限对应的接口路径", "/course/courses", nil},
	"internal":     {"内部权限", "integer", "是否内部权限 0/1", "", nil},

	// 用户
	"userId":    {"用户ID", "integer", "用户ID", "1", nil},
	"userIds":   {"用户ID列表", "array", "用户ID列表", "1,2", nil},
	"phone":     {"手机号", "string", "手机号", "13800000000", nil},
	"cellphone": {"手机号", "string", "待校验的手机号", "13800000000", nil},
	"job":       {"职位", "string", "职位/岗位", "", nil},
	"studentId":  {"学生ID", "integer", "学生用户ID", "1", nil},
	"studentIds": {"学生ID列表", "array", "学生ID列表，逗号分隔", "1,2", nil},
	"teacherIds": {"教师ID列表", "array", "教师ID列表，逗号分隔", "1,2", nil},

	// 课程
	"courseId":    {"课程ID", "integer", "要操作的课程ID", "1", nil},
	"courseIds":   {"课程ID列表", "array", "课程ID列表，逗号分隔", "1,2", nil},
	"courseIdList": {"课程ID列表", "array", "课程ID列表，逗号分隔", "1,2", nil},
	"courseType":  {"课程类型", "integer", "课程类型", "", nil},
	"coverUrl":    {"封面地址", "string", "课程封面图片地址", "", nil},
	"firstCateId": {"一级分类ID", "integer", "一级分类ID", "", nil},
	"secondCateId": {"二级分类ID", "integer", "二级分类ID", "", nil},
	"thirdCateId": {"三级分类ID", "integer", "三级分类ID", "", nil},
	"price":       {"价格", "integer", "价格，单位分", "19900", nil},
	"level":       {"层级", "integer", "分类层级 1/2/3", "", nil},
	"chapters":    {"章节树", "array", "章节数组，元素含 id/type/name/index/sections", "", nil},
	"subjectIds":  {"题目ID列表", "array", "题目ID列表，逗号分隔", "1,2", nil},
	"catalogueId": {"小节ID", "integer", "课程小节(目录)ID", "", nil},
	"videoName":   {"视频名称", "string", "视频显示名称", "", nil},

	// 搜索
	"interests": {"兴趣标签", "array", "兴趣标签列表", "Go,Java", nil},

	// 交易
	"orderId":       {"订单ID", "integer", "订单ID", "10001", nil},
	"orderDetailId": {"订单明细ID", "integer", "订单明细ID", "1", nil},
	"agree":         {"是否同意", "boolean", "审批是否同意", "true", nil},
	"refundReason":  {"退款原因", "string", "退款原因说明", "", nil},
	"payType":       {"支付类型", "integer", "支付类型", "", nil},
	"payChannel":    {"支付渠道", "string", "支付渠道编码，如 alipay/wechat", "alipay", nil},

	// 营销
	"couponId":          {"优惠券ID", "integer", "优惠券ID", "1", nil},
	"couponIds":         {"优惠券ID列表", "array", "用户优惠券ID列表，逗号分隔", "1,2", nil},
	"discountType":      {"优惠类型", "integer", "1满减 2满折 3折扣 4无门槛", "", nil},
	"specific":          {"限定范围", "integer", "是否限定使用范围 0/1", "", nil},
	"discountValue":     {"优惠值", "integer", "优惠值(满减为分/折扣为百分比)", "", nil},
	"thresholdAmount":   {"门槛金额", "integer", "使用门槛，单位分", "", nil},
	"maxDiscountAmount": {"最高优惠", "integer", "最高优惠金额，单位分", "", nil},
	"obtainWay":         {"领取方式", "integer", "优惠券领取方式", "", nil},
	"totalNum":          {"发放总量", "integer", "优惠券发放总量", "", nil},
	"issueNum":          {"已发放数量", "integer", "已发放数量", "", nil},
	"usedNum":           {"已使用数量", "integer", "已使用数量", "", nil},
	"userLimit":         {"每人限领", "integer", "每个用户限领数量", "", nil},
	"totalAmount":       {"总金额", "integer", "订单总金额，单位分", "19900", nil},

	// 学习
	"weekFreq":   {"每周频次", "integer", "每周计划学习次数", "", nil},
	"moment":     {"观看秒数", "integer", "已观看时长(秒)", "", nil},
	"finished":   {"是否完成", "boolean", "是否已完成", "true", nil},
	"chapterId":  {"章节ID", "integer", "章节ID", "", nil},
	"chapterIds": {"章节ID列表", "array", "章节ID列表", "1,2", nil},
	"sectionId":  {"小节ID", "integer", "小节(课时)ID", "", nil},
	"sectionIds": {"小节ID列表", "array", "小节ID列表", "1,2", nil},
	"noteMoment": {"笔记时间点", "integer", "笔记对应视频秒数", "", nil},
	"isPrivate":  {"是否私密", "integer", "是否私密 0/1", "0", nil},
	"hidden":     {"隐藏状态", "integer", "是否隐藏 0/1", "0", nil},
	"mine":       {"只看我的", "boolean", "是否只查询当前用户", "false", nil},
	"courseName": {"课程名", "string", "课程名关键词", "", nil},
	"anonymity":  {"是否匿名", "integer", "是否匿名 0/1", "0", nil},
	"questionId": {"问题ID", "integer", "互动问答ID", "1", nil},
	"answerId":   {"回答ID", "integer", "回复的目标回答ID", "", nil},

	// 考试
	"difficulty": {"难度", "integer", "题目难度", "", nil},
	"cateId1":    {"题目一级分类ID", "integer", "题目一级分类ID", "", nil},
	"cateId2":    {"题目二级分类ID", "integer", "题目二级分类ID", "", nil},
	"cateId3":    {"题目三级分类ID", "integer", "题目三级分类ID", "", nil},
	"score":      {"分值", "integer", "题目分值", "5", nil},
	"options":    {"选项", "string", "题目选项(JSON/文本)", "", nil},
	"answer":     {"答案", "string", "标准答案", "", nil},
	"analysis":   {"解析", "string", "答案解析", "", nil},
	"bizId":      {"业务ID", "integer", "业务对象ID", "1", nil},
	"bizIds":     {"业务ID列表", "array", "业务ID列表，逗号分隔", "1,2", nil},
	"items":      {"条目列表", "array", "批量操作条目数组", "", nil},

	// 消息
	"bizType":           {"业务类型", "string", "业务类型标识", "", nil},
	"templateCode":      {"短信模板编码", "string", "短信模板编码", "SMS_001", nil},
	"templateParam":     {"模板参数", "string", "短信模板参数 JSON", "", nil},
	"platformCode":      {"短信平台编码", "string", "短信平台编码", "", nil},
	"signName":          {"短信签名", "string", "短信签名", "", nil},
	"thirdTemplateCode": {"第三方模板编码", "string", "第三方平台模板编码", "", nil},
	"isSmsTemplate":     {"是否同时发短信", "integer", "是否同时发送短信 0/1", "", nil},
	"templateId":        {"通知模板ID", "integer", "通知模板ID", "", nil},
	"partial":           {"是否分批", "integer", "是否分批发送 0/1", "", nil},
	"maxTimes":          {"最大重试次数", "integer", "最大重试次数", "", nil},
	"interval":          {"间隔秒数", "integer", "发送间隔(秒)", "", nil},

	// 支付
	"channelCode":     {"渠道编码", "string", "支付渠道编码", "alipay", nil},
	"channelPriority": {"渠道优先级", "integer", "支付渠道优先级", "", nil},
	"channelIcon":     {"渠道图标", "string", "支付渠道图标", "", nil},
	"bizOrderNo":      {"业务订单号", "integer", "业务系统订单号", "", nil},
	"bizUserId":       {"业务用户ID", "integer", "业务系统用户ID", "", nil},
	"payChannelCode":  {"支付渠道编码", "string", "支付渠道编码", "alipay", nil},
	"amount":          {"金额", "integer", "金额，单位分", "19900", nil},
	"notifyUrl":       {"回调地址", "string", "支付结果回调地址", "", nil},
	"bizRefundOrderNo": {"业务退款单号", "integer", "业务系统退款单号", "", nil},
	"payOrderNo":       {"支付订单号", "integer", "支付系统订单号", "", nil},
	"refundAmount":     {"退款金额", "integer", "退款金额，单位分", "", nil},
	"refundOrderId":    {"退款单ID", "integer", "退款单ID", "", nil},

	// 媒体
	"filename":  {"文件名", "string", "文件名称", "video.mp4", nil},
	"platform":  {"存储平台", "integer", "存储平台标识", "", nil},
	"fileId":    {"文件ID", "string", "文件ID", "", nil},
	"mediaUrl":  {"媒资地址", "string", "媒资播放地址", "", nil},
	"duration":  {"时长", "number", "媒体时长(秒)", "", nil},
	"requestId": {"请求ID", "string", "上传请求ID", "", nil},
	"size":      {"大小", "integer", "文件大小(字节)", "", nil},
	"mediaId":   {"媒资ID", "integer", "媒资ID", "", nil},
	"mediaIds":  {"媒资ID列表", "array", "媒资ID列表", "1,2", nil},
}

// isKnownParam 判断键是否属于后端 API 参数（用于 KV 兜底）。
func isKnownParam(name string) bool {
	if _, ok := slotMeta[name]; ok {
		return true
	}
	// 常见别名
	switch name {
	case "course_id", "course_ids", "order_id", "coupon_id", "coupon_ids":
		return true
	}
	return false
}

// coerceParam 把字符串值按参数类型转换。
func coerceParam(name, val string) any {
	val = strings.TrimSpace(val)
	switch slotType(name) {
	case "integer":
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			return v
		}
	case "number":
		if v, err := strconv.ParseFloat(val, 64); err == nil {
			return v
		}
	case "boolean":
		switch strings.ToLower(val) {
		case "true", "1", "yes", "y", "是":
			return true
		case "false", "0", "no", "n", "否":
			return false
		}
	case "array":
		var out []int64
		for _, n := range reAllNums.FindAllString(val, -1) {
			if v, err := strconv.ParseInt(n, 10, 64); err == nil {
				out = append(out, v)
			}
		}
		if len(out) > 0 {
			return out
		}
		return splitWords(val)
	}
	return val
}

func splitWords(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == ' ' || r == ';'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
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

// BuildSlotFields 把缺失参数名转成前端可渲染的表单字段（覆盖全部 API 参数）。
func BuildSlotFields(missing []string) []SlotField {
	fields := make([]SlotField, 0, len(missing))
	for _, name := range missing {
		meta, ok := slotMeta[name]
		if !ok {
			meta = paramMeta{
				Label: humanizeParam(name),
				Type:  slotType(name),
				Desc:  "参数 " + name,
			}
		}
		f := SlotField{
			Name:     name,
			Label:    meta.Label,
			Type:     meta.Type,
			Desc:     meta.Desc,
			Example:  meta.Example,
			Options:  meta.Options,
			Required: true,
		}
		if f.Label == "" {
			f.Label = SlotLabel(name)
		}
		if f.Type == "" {
			f.Type = slotType(name)
		}
		fields = append(fields, f)
	}
	return fields
}

// SlotLabel 参数的中文名。
func SlotLabel(key string) string {
	if meta, ok := slotMeta[key]; ok && meta.Label != "" {
		return meta.Label
	}
	return humanizeParam(key)
}

// SlotType 返回参数的补槽类型（供编排层复用，避免重复判断）。
func SlotType(name string) string { return slotType(name) }

func slotType(name string) string {
	if meta, ok := slotMeta[name]; ok && meta.Type != "" {
		return meta.Type
	}
	switch {
	case strings.HasSuffix(name, "Ids") || name == "ids" || name == "items" || name == "chapters" ||
		name == "interests" || name == "teacherIds" || name == "subjectIds":
		return "array"
	case strings.HasSuffix(name, "Id") || strings.HasSuffix(name, "No") || name == "id":
		return "integer"
	case strings.HasPrefix(name, "is") || strings.HasPrefix(name, "has") || name == "free" || name == "agree" ||
		name == "finished" || name == "mine" || name == "confirm":
		return "boolean"
	case name == "duration" || name == "price" || name == "amount" || strings.HasSuffix(name, "Amount"):
		return "number"
	}
	return "string"
}

// humanizeParam 把 courseId 这类参数名转成可读中文/英文（兜底用）。
func humanizeParam(name string) string {
	if name == "" {
		return ""
	}
	var sb strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteRune(r)
			continue
		}
		sb.WriteRune(r)
	}
	out := strings.TrimSpace(sb.String())
	if out == "" {
		return name
	}
	return strings.ToUpper(out[:1]) + out[1:]
}
