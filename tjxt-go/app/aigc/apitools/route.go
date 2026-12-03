package apitools

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// Param 是工具参数描述（非路径参数）。路径参数由 Path 中的 :xxx 自动推导。
type Param struct {
	Name     string `json:"name"`
	In       string `json:"in"` // query | body
	Type     string `json:"type"`
	Desc     string `json:"desc"`
	Required bool   `json:"required"`
	Example  string `json:"example,omitempty"`
}

// Route 是一个后端 HTTP API 路由，最终会被封装成一个 eino tool。
type Route struct {
	Module   string  `json:"module"`
	Method   string  `json:"method"`
	Path     string  `json:"path"`
	Summary  string  `json:"summary"`
	Risk     string  `json:"risk"` // read | write | danger
	Params   []Param `json:"params"`
	ToolName string  `json:"toolName"`
}

// ModulePrefix 各后端模块在网关上的路由前缀（对齐 gateway.yaml 的 Services 映射）。
var ModulePrefix = map[string]string{
	"auth":      "/auth",
	"user":      "/user",
	"course":    "/course",
	"search":    "/search",
	"message":   "/message",
	"trade":     "/trade",
	"learning":  "/learning",
	"remark":    "/remark",
	"media":     "/media",
	"exam":      "/exam",
	"pay":       "/pay",
	"promotion": "/promotion",
	"data":      "/data",
}

// ModuleDesc 每个模块的职责说明（用于主 Agent 选择子 Agent）。
var ModuleDesc = map[string]string{
	"auth":      "认证与权限：登录、角色、菜单、权限点",
	"user":      "用户：用户信息、学生/教师/员工、状态与密码",
	"course":    "课程：课程、分类、目录、教师、媒资、上下架",
	"search":    "搜索与推荐：按名搜索课程、兴趣、最佳/最新/免费推荐",
	"message":   "消息：短信、短信/通知模板、通知任务、收件箱",
	"trade":     "交易：购物车、订单、订单明细、退款、支付下单",
	"learning":  "学习：我的课程、学习记录、笔记、积分、榜单、签到、问答",
	"remark":    "互动：点赞/取消点赞/点赞查询",
	"media":     "媒资：文件上传、媒资、上传/播放/预览签名",
	"exam":      "考试：题目、题目业务关联、分数",
	"pay":       "支付：支付渠道、支付订单、退款订单",
	"promotion": "营销：优惠券、用户优惠券、兑换码",
	"data":      "数据看板：看板、今日数据、TOP10",
}

// ===== 参数构造辅助 =====

func q(name, typ, desc string, required bool, example string) Param {
	return Param{Name: name, In: "query", Type: typ, Desc: desc, Required: required, Example: example}
}

func b(name, typ, desc string, required bool, example string) Param {
	return Param{Name: name, In: "body", Type: typ, Desc: desc, Required: required, Example: example}
}

var nonAlnum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// newRoute 构造路由并自动推导工具名与路径参数。
func newRoute(module, method, path, summary, risk string, params ...Param) Route {
	// 自动加入路径参数
	seen := map[string]bool{}
	all := make([]Param, 0, len(params)+2)
	for _, p := range params {
		if !seen[p.Name] {
			seen[p.Name] = true
			all = append(all, p)
		}
	}
	for _, seg := range strings.Split(path, "/") {
		if strings.HasPrefix(seg, ":") {
			name := strings.TrimPrefix(seg, ":")
			if !seen[name] {
				seen[name] = true
				all = append(all, Param{
					Name: name, In: "path", Type: "string",
					Desc: "路径参数 " + name, Required: true,
				})
			}
		}
	}
	raw := module + "_" + method + "_" + path
	raw = strings.ReplaceAll(raw, ":", "")
	raw = nonAlnum.ReplaceAllString(raw, "_")
	raw = strings.Trim(raw, "_")
	return Route{
		Module: module, Method: method, Path: path, Summary: summary,
		Risk: risk, Params: all, ToolName: raw,
	}
}

// ===== 全量路由目录 =====

// Catalog 返回所有后端模块的 API 路由。
func Catalog() []Route {
	var routes []Route
	add := func(r ...Route) { routes = append(routes, r...) }

	// ---------- auth ----------
	add(
		newRoute("auth", http.MethodPost, "/login", "账号密码登录，返回 token", "write",
			b("username", "string", "用户名", true, "student"), b("password", "string", "密码", true, "123456")),
		newRoute("auth", http.MethodPost, "/accounts/login", "账号登录（同 /login）", "write",
			b("username", "string", "用户名", true, ""), b("password", "string", "密码", true, "")),
		newRoute("auth", http.MethodPost, "/accounts/logout", "退出登录", "write"),
		newRoute("auth", http.MethodGet, "/accounts/refresh", "刷新 token", "read"),
		newRoute("auth", http.MethodGet, "/jwks", "获取 JWT 公钥集", "read"),
		newRoute("auth", http.MethodGet, "/roles/list", "查询所有角色", "read"),
		newRoute("auth", http.MethodGet, "/roles", "查询所有角色", "read"),
		newRoute("auth", http.MethodPost, "/roles", "新增/保存角色", "write", b("name", "string", "角色名", true, ""), b("code", "string", "角色编码", false, "")),
		newRoute("auth", http.MethodGet, "/roles/:id", "根据ID查询角色", "read"),
		newRoute("auth", http.MethodPut, "/roles/:id", "更新角色", "write"),
		newRoute("auth", http.MethodDelete, "/roles/:id", "删除角色", "danger"),
		newRoute("auth", http.MethodGet, "/menus", "查询菜单列表", "read"),
		newRoute("auth", http.MethodGet, "/menus/me", "查询当前用户菜单", "read"),
		newRoute("auth", http.MethodGet, "/menus/parent/:pid", "按父ID查询菜单", "read"),
		newRoute("auth", http.MethodPost, "/menus", "新增/保存菜单", "write"),
		newRoute("auth", http.MethodPost, "/menus/role/:roleId", "给角色分配菜单", "write"),
		newRoute("auth", http.MethodDelete, "/menus/role/:roleId", "移除角色菜单", "danger"),
		newRoute("auth", http.MethodGet, "/menus/:id", "菜单详情", "read"),
		newRoute("auth", http.MethodPut, "/menus/:id", "更新菜单", "write"),
		newRoute("auth", http.MethodDelete, "/menus/:id", "删除菜单", "danger"),
		newRoute("auth", http.MethodGet, "/privileges", "查询权限点列表", "read"),
		newRoute("auth", http.MethodGet, "/privileges/options/:menuId", "查询菜单下的权限选项", "read"),
		newRoute("auth", http.MethodGet, "/privileges/roles/:roleId/:menuId", "查询角色在某菜单的权限", "read"),
		newRoute("auth", http.MethodPost, "/privileges", "新增/保存权限点", "write"),
		newRoute("auth", http.MethodPost, "/privileges/role/:roleId", "给角色分配权限", "write"),
		newRoute("auth", http.MethodDelete, "/privileges/role/:roleId", "移除角色权限", "danger"),
		newRoute("auth", http.MethodPut, "/privileges/:id", "更新权限点", "write"),
		newRoute("auth", http.MethodDelete, "/privileges/:id", "删除权限点", "danger"),
	)

	// ---------- user ----------
	add(
		newRoute("user", http.MethodPost, "/users/login", "用户登录", "write",
			b("username", "string", "用户名", true, ""), b("password", "string", "密码", true, "")),
		newRoute("user", http.MethodGet, "/users/me", "查询当前登录用户信息", "read"),
		newRoute("user", http.MethodGet, "/users/list", "按ID列表批量查询用户", "read",
			q("ids", "array", "用户ID列表，逗号分隔", true, "1,2,3")),
		newRoute("user", http.MethodGet, "/users/ids", "手机号换取用户ID", "read",
			q("phones", "array", "手机号列表，逗号分隔", true, "13800000000")),
		newRoute("user", http.MethodGet, "/users/checkCellphone", "校验手机号是否已注册", "read",
			q("cellphone", "string", "手机号", true, "13800000000")),
		newRoute("user", http.MethodGet, "/users/:id/type", "查询用户类型", "read"),
		newRoute("user", http.MethodGet, "/users/:id", "查询用户详情", "read"),
		newRoute("user", http.MethodPost, "/users", "创建用户", "write",
			b("username", "string", "用户名", true, ""), b("cellPhone", "string", "手机号", true, ""),
			b("password", "string", "密码", false, ""), b("type", "integer", "用户类型", false, "2")),
		newRoute("user", http.MethodPut, "/users/:id/password/default", "重置为默认密码", "danger"),
		newRoute("user", http.MethodPut, "/users/:id/status/:status", "修改用户状态", "write"),
		newRoute("user", http.MethodPut, "/users/:id", "更新用户信息", "write"),
		newRoute("user", http.MethodPost, "/students/register", "学生注册", "write",
			b("username", "string", "用户名", true, ""), b("cellPhone", "string", "手机号", true, ""),
			b("password", "string", "密码", true, "")),
		newRoute("user", http.MethodPut, "/students/password", "修改学生密码", "write",
			b("oldPassword", "string", "旧密码", true, ""), b("newPassword", "string", "新密码", true, "")),
		newRoute("user", http.MethodGet, "/students/page", "分页查询学生", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10"), q("name", "string", "姓名/用户名", false, "")),
		newRoute("user", http.MethodGet, "/teachers/page", "分页查询教师", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("user", http.MethodGet, "/staffs/page", "分页查询员工", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
	)

	// ---------- course ----------
	add(
		newRoute("course", http.MethodGet, "/courses/baseInfo/:id", "查询课程基本信息", "read"),
		newRoute("course", http.MethodPost, "/courses/baseInfo/save", "保存课程基本信息", "write"),
		newRoute("course", http.MethodPost, "/courses/upShelf", "课程上架", "write", b("id", "integer", "课程ID", true, "")),
		newRoute("course", http.MethodPost, "/courses/downShelf", "课程下架", "write", b("id", "integer", "课程ID", true, "")),
		newRoute("course", http.MethodDelete, "/courses/delete/:id", "删除课程", "danger"),
		newRoute("course", http.MethodGet, "/courses/page", "分页查询课程", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10"),
			q("name", "string", "课程名称关键词", false, ""), q("categoryId", "integer", "分类ID", false, ""),
			q("status", "integer", "状态 1草稿 2上架 3下架", false, "")),
		newRoute("course", http.MethodGet, "/courses/checkName", "校验课程名是否重复", "read",
			q("name", "string", "课程名", true, "")),
		newRoute("course", http.MethodGet, "/courses/catas/:id", "查询课程目录", "read"),
		newRoute("course", http.MethodPost, "/courses/catas/save/:id/:step", "保存课程目录", "write"),
		newRoute("course", http.MethodGet, "/courses/teachers/:id", "查询课程教师", "read"),
		newRoute("course", http.MethodPost, "/courses/teachers/save", "保存课程教师", "write"),
		newRoute("course", http.MethodPost, "/courses/subjects/save/:id", "保存课程题目", "write"),
		newRoute("course", http.MethodGet, "/courses/subjects/get/:id", "查询课程题目", "read"),
		newRoute("course", http.MethodGet, "/courses/simpleInfo/list", "批量查询课程简介", "read",
			q("ids", "array", "课程ID列表，逗号分隔", true, "1,2,3")),
		newRoute("course", http.MethodGet, "/courses/catas/index/list/:id", "查询目录下的小节索引", "read"),
		newRoute("course", http.MethodGet, "/courses/checkBeforeUpShelf/:id", "上架前校验", "read"),
		newRoute("course", http.MethodPost, "/courses/media/save/:id", "保存课程媒资", "write"),
		newRoute("course", http.MethodGet, "/categorys/list", "查询分类列表", "read"),
		newRoute("course", http.MethodPost, "/categorys/add", "新增分类", "write",
			b("name", "string", "分类名", true, ""), b("parentId", "integer", "父分类ID", false, "0")),
		newRoute("course", http.MethodDelete, "/categorys/:id", "删除分类", "danger"),
		newRoute("course", http.MethodPut, "/categorys/update", "更新分类", "write"),
		newRoute("course", http.MethodGet, "/categorys/all", "查询全部分类（树）", "read"),
		newRoute("course", http.MethodGet, "/categorys/getAllOfOneLevel", "查询所有一级分类", "read"),
		newRoute("course", http.MethodGet, "/catalogues/batchQuery", "批量查询目录", "read",
			q("ids", "array", "目录ID列表，逗号分隔", true, "")),
	)

	// ---------- search ----------
	add(
		newRoute("search", http.MethodGet, "/courses/portal", "课程门户首页数据", "read"),
		newRoute("search", http.MethodGet, "/courses/name", "按名称搜索课程", "read",
			q("keyword", "string", "课程关键词，如 Go、Java", true, "Go"),
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("search", http.MethodPost, "/courses/up", "课程上架索引更新（内部）", "write"),
		newRoute("search", http.MethodPost, "/courses/down", "课程下架索引更新（内部）", "write"),
		newRoute("search", http.MethodPost, "/interests", "保存用户兴趣", "write",
			b("interestIds", "array", "兴趣分类ID列表", true, "")),
		newRoute("search", http.MethodGet, "/interests", "查询用户兴趣", "read"),
		newRoute("search", http.MethodGet, "/interests/:id/courses", "按兴趣推荐课程", "read"),
		newRoute("search", http.MethodGet, "/recommend/best", "推荐热门/最佳课程", "read",
			q("size", "integer", "数量", false, "6")),
		newRoute("search", http.MethodGet, "/recommend/new", "推荐最新课程", "read",
			q("size", "integer", "数量", false, "6")),
		newRoute("search", http.MethodGet, "/recommend/free", "推荐免费课程", "read",
			q("size", "integer", "数量", false, "6")),
	)

	// ---------- trade ----------
	add(
		newRoute("trade", http.MethodPost, "/carts", "加入购物车", "write",
			b("courseId", "integer", "课程ID", true, "")),
		newRoute("trade", http.MethodGet, "/carts", "查询购物车", "read"),
		newRoute("trade", http.MethodDelete, "/carts", "清空购物车", "write"),
		newRoute("trade", http.MethodDelete, "/carts/:id", "删除购物车条目", "write"),
		newRoute("trade", http.MethodGet, "/orders/page", "分页查询订单", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10"),
			q("status", "integer", "订单状态", false, "")),
		newRoute("trade", http.MethodGet, "/orders/prePlaceOrder", "下单预校验/试算", "read",
			q("courseId", "integer", "课程ID", true, "")),
		newRoute("trade", http.MethodPost, "/orders/placeOrder", "创建订单（购买课程）", "danger",
			b("courseId", "integer", "课程ID", true, ""), b("couponId", "integer", "优惠券ID", false, "")),
		newRoute("trade", http.MethodPost, "/orders/freeCourse/:courseId", "免费课报名", "write"),
		newRoute("trade", http.MethodGet, "/orders/:id", "订单详情", "read"),
		newRoute("trade", http.MethodGet, "/orders/:id/status", "订单状态", "read"),
		newRoute("trade", http.MethodPut, "/orders/:id/cancel", "取消订单", "write"),
		newRoute("trade", http.MethodDelete, "/orders/:id", "删除订单", "danger"),
		newRoute("trade", http.MethodGet, "/order-details/page", "分页查询订单明细", "read"),
		newRoute("trade", http.MethodGet, "/order-details/enrollNum", "统计报名人数", "read",
			q("courseId", "integer", "课程ID", false, "")),
		newRoute("trade", http.MethodGet, "/order-details/enrollCourse", "统计报名课程数", "read",
			q("studentIds", "array", "学生ID列表，逗号分隔", false, "")),
		newRoute("trade", http.MethodGet, "/order-details/purchaseInfo", "查询课程购买信息", "read",
			q("courseId", "integer", "课程ID", true, "")),
		newRoute("trade", http.MethodGet, "/order-details/course/:id", "校验是否已购买课程", "read"),
		newRoute("trade", http.MethodGet, "/order-details/:id", "订单明细详情", "read"),
		newRoute("trade", http.MethodPost, "/refund-apply", "提交退款申请", "danger",
			b("orderId", "integer", "订单ID", true, ""), b("reason", "string", "退款原因", false, "")),
		newRoute("trade", http.MethodPut, "/refund-apply/approval", "审批退款申请", "danger",
			b("id", "integer", "退款申请ID", true, ""), b("approve", "boolean", "是否通过", true, "")),
		newRoute("trade", http.MethodPut, "/refund-apply/cancel", "取消退款申请", "write",
			b("id", "integer", "退款申请ID", true, "")),
		newRoute("trade", http.MethodGet, "/refund-apply/page", "分页查询退款申请", "read"),
		newRoute("trade", http.MethodGet, "/refund-apply/next", "查询下一待审批退款", "read"),
		newRoute("trade", http.MethodGet, "/refund-apply/:id", "退款申请详情", "read"),
		newRoute("trade", http.MethodPost, "/pay/order", "订单发起支付", "danger",
			b("orderId", "integer", "订单ID", true, ""), b("payChannel", "string", "支付渠道", false, "")),
		newRoute("trade", http.MethodGet, "/pay/channels", "查询可用支付渠道", "read"),
	)

	// ---------- promotion ----------
	add(
		newRoute("promotion", http.MethodPost, "/coupons", "创建优惠券", "write"),
		newRoute("promotion", http.MethodGet, "/coupons/page", "分页查询优惠券", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("promotion", http.MethodGet, "/coupons/list", "查询可用优惠券", "read"),
		newRoute("promotion", http.MethodGet, "/coupons/:id", "优惠券详情及规则", "read"),
		newRoute("promotion", http.MethodPut, "/coupons/:id/issue", "发放优惠券", "write"),
		newRoute("promotion", http.MethodPut, "/coupons/:id/pause", "暂停优惠券", "write"),
		newRoute("promotion", http.MethodDelete, "/coupons/:id", "删除优惠券", "danger"),
		newRoute("promotion", http.MethodPost, "/user-coupons/:couponId/receive", "领取优惠券", "write"),
		newRoute("promotion", http.MethodPost, "/user-coupons/:code/exchange", "兑换码兑换", "write"),
		newRoute("promotion", http.MethodGet, "/user-coupons/page", "分页查询我的优惠券", "read",
			q("status", "integer", "状态", false, "")),
		newRoute("promotion", http.MethodPost, "/user-coupons/available", "查询可用优惠券", "read",
			b("courseIds", "array", "课程ID列表", true, "")),
		newRoute("promotion", http.MethodPost, "/user-coupons/discount", "计算优惠金额", "read",
			b("courseIds", "array", "课程ID列表", true, ""), b("couponId", "integer", "优惠券ID", false, "")),
		newRoute("promotion", http.MethodPut, "/user-coupons/use", "使用优惠券", "write"),
		newRoute("promotion", http.MethodPut, "/user-coupons/refund", "退回优惠券", "write"),
		newRoute("promotion", http.MethodGet, "/user-coupons/rules", "查询优惠券规则", "read",
			q("couponIds", "array", "优惠券ID列表，逗号分隔", false, "")),
		newRoute("promotion", http.MethodGet, "/codes/page", "分页查询兑换码", "read"),
	)

	// ---------- learning ----------
	add(
		newRoute("learning", http.MethodGet, "/lessons/page", "分页查询我的课程", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("learning", http.MethodGet, "/lessons/now", "查询正在学习", "read"),
		newRoute("learning", http.MethodGet, "/lessons/plans", "查询学习计划", "read"),
		newRoute("learning", http.MethodPost, "/lessons/plans", "保存学习计划", "write",
			b("courseId", "integer", "课程ID", true, ""), b("planDate", "string", "计划日期", false, "")),
		newRoute("learning", http.MethodGet, "/lessons/:courseId", "课程学习详情", "read"),
		newRoute("learning", http.MethodDelete, "/lessons/:courseId", "删除我的课程", "danger"),
		newRoute("learning", http.MethodGet, "/lessons/:courseId/count", "统计课时数", "read"),
		newRoute("learning", http.MethodGet, "/lessons/:courseId/valid", "校验课时是否有效/已购买", "read"),
		newRoute("learning", http.MethodGet, "/learning-records/course/:courseId", "查询课程学习进度", "read"),
		newRoute("learning", http.MethodPost, "/learning-records", "保存学习记录", "write",
			b("courseId", "integer", "课程ID", true, ""), b("sectionId", "integer", "小节ID", false, ""),
			b("moment", "integer", "观看秒数", false, "")),
		newRoute("learning", http.MethodPost, "/notes", "创建笔记", "write",
			b("courseId", "integer", "课程ID", true, ""), b("content", "string", "笔记内容", true, "")),
		newRoute("learning", http.MethodGet, "/notes/page", "分页查询笔记", "read"),
		newRoute("learning", http.MethodPost, "/notes/gathers/:id", "收藏笔记", "write"),
		newRoute("learning", http.MethodDelete, "/notes/gathers/:id", "取消收藏笔记", "write"),
		newRoute("learning", http.MethodPut, "/notes/:id", "更新笔记", "write"),
		newRoute("learning", http.MethodDelete, "/notes/:id", "删除笔记", "danger"),
		newRoute("learning", http.MethodGet, "/points/today", "查询今日积分", "read"),
		newRoute("learning", http.MethodGet, "/boards", "查询积分榜单", "read"),
		newRoute("learning", http.MethodGet, "/boards/seasons/list", "查询赛季列表", "read"),
		newRoute("learning", http.MethodPost, "/sign-records", "签到", "write"),
		newRoute("learning", http.MethodGet, "/sign-records", "查询签到记录", "read"),
		newRoute("learning", http.MethodPost, "/questions", "创建互动问答", "write",
			b("courseId", "integer", "课程ID", false, ""), b("title", "string", "问题标题", true, ""),
			b("content", "string", "问题内容", true, "")),
		newRoute("learning", http.MethodGet, "/questions/page", "分页查询互动问答", "read"),
		newRoute("learning", http.MethodGet, "/questions/:id", "互动问答详情", "read"),
		newRoute("learning", http.MethodPut, "/questions/:id", "更新互动问答", "write"),
		newRoute("learning", http.MethodDelete, "/questions/:id", "删除互动问答", "danger"),
		newRoute("learning", http.MethodPost, "/replies", "回复互动问答", "write",
			b("questionId", "integer", "问题ID", true, ""), b("content", "string", "回复内容", true, "")),
		newRoute("learning", http.MethodGet, "/replies/page", "分页查询回复", "read"),
		newRoute("learning", http.MethodGet, "/admin/notes/page", "管理端分页查询笔记", "read"),
		newRoute("learning", http.MethodPut, "/admin/notes/:id/hidden/:hidden", "管理端隐藏/显示笔记", "write"),
		newRoute("learning", http.MethodGet, "/admin/questions/page", "管理端分页查询问答", "read"),
		newRoute("learning", http.MethodPut, "/admin/questions/:id/hidden/:hidden", "管理端隐藏/显示问答", "write"),
		newRoute("learning", http.MethodGet, "/admin/replies/page", "管理端分页查询回复", "read"),
		newRoute("learning", http.MethodPut, "/admin/replies/:id/hidden/:hidden", "管理端隐藏/显示回复", "write"),
	)

	// ---------- exam ----------
	add(
		newRoute("exam", http.MethodPost, "/questions", "新增/保存题目", "write"),
		newRoute("exam", http.MethodGet, "/questions/page", "分页查询题目", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("exam", http.MethodGet, "/questions/list", "按ID列表查询题目", "read",
			q("ids", "array", "题目ID列表，逗号分隔", true, "")),
		newRoute("exam", http.MethodGet, "/questions/scores", "查询题目分数", "read",
			q("ids", "array", "题目ID列表，逗号分隔", true, "")),
		newRoute("exam", http.MethodGet, "/questions/numOfTeacher", "查询教师题目数量", "read"),
		newRoute("exam", http.MethodGet, "/questions/listOfBiz", "按业务查询题目", "read",
			q("bizId", "integer", "业务ID", false, ""), q("bizType", "integer", "业务类型", false, "")),
		newRoute("exam", http.MethodGet, "/questions/checkName", "校验题目名称", "read"),
		newRoute("exam", http.MethodGet, "/questions/:id", "题目详情", "read"),
		newRoute("exam", http.MethodPut, "/questions/:id", "更新题目", "write"),
		newRoute("exam", http.MethodDelete, "/questions/:id", "删除题目", "danger"),
		newRoute("exam", http.MethodPost, "/question-biz/list", "批量保存题目业务关联", "write"),
		newRoute("exam", http.MethodGet, "/question-biz/biz/list", "查询题目业务关联列表", "read"),
		newRoute("exam", http.MethodGet, "/question-biz/biz/:id", "按业务ID查询题目关联", "read"),
		newRoute("exam", http.MethodGet, "/question-biz/scores", "查询题目业务分数", "read"),
	)

	// ---------- remark ----------
	add(
		newRoute("remark", http.MethodPost, "/likes", "点赞业务", "write",
			b("bizId", "integer", "业务ID", true, ""), b("bizType", "integer", "业务类型", false, "")),
		newRoute("remark", http.MethodDelete, "/likes", "取消点赞", "write",
			b("bizId", "integer", "业务ID", true, ""), b("bizType", "integer", "业务类型", false, "")),
		newRoute("remark", http.MethodGet, "/likes/list", "查询是否点赞", "read",
			q("bizIds", "array", "业务ID列表，逗号分隔", true, "")),
	)

	// ---------- message ----------
	add(
		newRoute("message", http.MethodPost, "/sms/message", "发送短信", "danger",
			b("phone", "string", "手机号", true, "13800000000"), b("templateCode", "string", "短信模板编码", true, ""),
			b("templateParam", "string", "模板参数JSON", false, "")),
		newRoute("message", http.MethodPost, "/message-templates", "保存短信模板", "write"),
		newRoute("message", http.MethodGet, "/message-templates", "分页查询短信模板", "read"),
		newRoute("message", http.MethodPut, "/message-templates/:id", "更新短信模板", "write"),
		newRoute("message", http.MethodGet, "/message-templates/:id", "短信模板详情", "read"),
		newRoute("message", http.MethodPost, "/notice-templates", "保存通知模板", "write"),
		newRoute("message", http.MethodGet, "/notice-templates", "分页查询通知模板", "read"),
		newRoute("message", http.MethodPut, "/notice-templates/:id", "更新通知模板", "write"),
		newRoute("message", http.MethodGet, "/notice-templates/:id", "通知模板详情", "read"),
		newRoute("message", http.MethodPost, "/notice-tasks", "保存通知任务", "write"),
		newRoute("message", http.MethodGet, "/notice-tasks", "分页查询通知任务", "read"),
		newRoute("message", http.MethodPut, "/notice-tasks/:id", "更新通知任务", "write"),
		newRoute("message", http.MethodGet, "/notice-tasks/:id", "通知任务详情", "read"),
		newRoute("message", http.MethodPost, "/sms-platforms", "保存短信平台", "write"),
		newRoute("message", http.MethodGet, "/sms-platforms", "分页查询短信平台", "read"),
		newRoute("message", http.MethodPut, "/sms-platforms/:id", "更新短信平台", "write"),
		newRoute("message", http.MethodGet, "/sms-platforms/:id", "短信平台详情", "read"),
		newRoute("message", http.MethodPost, "/inboxes", "保存收件箱消息", "write"),
		newRoute("message", http.MethodGet, "/inboxes", "分页查询收件箱", "read"),
	)

	// ---------- pay ----------
	add(
		newRoute("pay", http.MethodGet, "/pay-channels/list", "查询支付渠道", "read"),
		newRoute("pay", http.MethodPost, "/pay-channels", "保存支付渠道", "write"),
		newRoute("pay", http.MethodPut, "/pay-channels/:id", "更新支付渠道", "write"),
		newRoute("pay", http.MethodPost, "/pay-orders", "创建支付订单", "danger",
			b("bizOrderId", "integer", "业务订单ID", true, ""), b("payChannel", "string", "支付渠道", false, "")),
		newRoute("pay", http.MethodGet, "/pay-orders/:bizOrderId/status", "查询支付订单状态", "read"),
		newRoute("pay", http.MethodPost, "/refund-orders", "创建退款订单", "danger",
			b("bizRefundOrderId", "integer", "业务退款单ID", true, "")),
		newRoute("pay", http.MethodGet, "/refund-orders/:bizRefundOrderId/status", "查询退款订单状态", "read"),
	)

	// ---------- data ----------
	add(
		newRoute("data", http.MethodGet, "/data/board", "查询数据看板", "read"),
		newRoute("data", http.MethodPut, "/data/board/set", "设置数据看板", "write"),
		newRoute("data", http.MethodGet, "/data/today", "查询今日数据", "read"),
		newRoute("data", http.MethodPut, "/data/today/set", "设置今日数据", "write"),
		newRoute("data", http.MethodGet, "/data/top10", "查询TOP10数据", "read"),
		newRoute("data", http.MethodPut, "/data/top10/set", "设置TOP10数据", "write"),
	)

	// ---------- media ----------
	add(
		newRoute("media", http.MethodPost, "/files", "上传文件", "write"),
		newRoute("media", http.MethodGet, "/files/:id", "查询文件信息", "read"),
		newRoute("media", http.MethodDelete, "/files/:id", "删除文件", "danger"),
		newRoute("media", http.MethodGet, "/medias", "分页查询媒资", "read"),
		newRoute("media", http.MethodPost, "/medias", "保存媒资", "write"),
		newRoute("media", http.MethodGet, "/medias/signature/upload", "获取上传签名", "read"),
		newRoute("media", http.MethodGet, "/medias/signature/play", "获取播放签名", "read",
			q("mediaId", "integer", "媒资ID", true, "")),
		newRoute("media", http.MethodGet, "/medias/signature/preview", "获取预览签名", "read",
			q("mediaId", "integer", "媒资ID", true, "")),
		newRoute("media", http.MethodDelete, "/medias", "批量删除媒资", "danger"),
		newRoute("media", http.MethodDelete, "/medias/:mediaId", "删除媒资", "danger"),
	)

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Module != routes[j].Module {
			return routes[i].Module < routes[j].Module
		}
		return routes[i].Path < routes[j].Path
	})
	return routes
}

// ToolNameCache 返回 toolName -> Route 的映射。
func ToolNameCache(routes []Route) map[string]Route {
	m := make(map[string]Route, len(routes))
	for _, r := range routes {
		m[r.ToolName] = r
	}
	return m
}

// GroupByModule 按模块分组。
func GroupByModule(routes []Route) map[string][]Route {
	m := make(map[string][]Route)
	for _, r := range routes {
		m[r.Module] = append(m[r.Module], r)
	}
	return m
}

// String 便于日志。
func (r Route) String() string {
	return fmt.Sprintf("%s %s %s", r.Module, r.Method, r.Path)
}
