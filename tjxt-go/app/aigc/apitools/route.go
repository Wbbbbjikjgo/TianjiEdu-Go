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
	// RawBodyParam 非空时，请求体直接使用该参数的值（顶层 JSON 数组），
	// 用于后端要求 body 为 [] 的接口（如保存章节、批量保存题目关联）。
	RawBodyParam string `json:"rawBodyParam,omitempty"`
}

// withRawBody 标记某个参数作为顶层数组请求体。
func withRawBody(r Route, param string) Route {
	r.RawBodyParam = param
	return r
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
// 这里罗列该模块下所有能力，保证主 Agent 能完整理解“该模块到底能做什么”。
var ModuleDesc = map[string]string{
	"auth": "认证与权限：账号密码登录/退出/刷新 token、JWT 公钥(jwks)；" +
		"角色的查询/新增/更新/删除；菜单的查询(全部/我的/按父级/详情)/新增/更新/删除、给角色分配/移除菜单；" +
		"权限点的查询(列表/按菜单选项/按角色+菜单)/新增/更新/删除、给角色分配/移除权限。",
	"user": "用户：登录、当前用户信息；按 ID 批量查询用户、手机号换用户 ID、校验手机号是否注册、查询用户类型/详情；" +
		"创建用户、重置默认密码、修改用户状态、更新用户资料；学生注册、修改密码；学生/教师/员工分页查询。",
	"course": "课程：课程基本信息查询/保存、上架/下架/删除、分页查询、课程名校验；课程目录查询与保存、目录小节索引；" +
		"课程教师查询与保存；课程题目(试卷)查询与保存；课程简介批量查询、上架前校验、课程媒资保存；" +
		"分类的查询(列表/全部/一级)/新增/更新/删除；章节批量查询。",
	"search": "搜索与推荐：门户课程搜索(关键词/分类/免费/排序/分页)、按名称搜索课程 ID、课程索引上架/下架；" +
		"用户兴趣的保存与查询、按兴趣推荐课程；精品/最新/免费课程推荐。",
	"message": "消息：发送短信、短信模板的增删改查、通知模板的增删改查、通知任务的增删改查、短信平台的增删改查、收件箱消息保存与分页查询。",
	"trade": "交易：购物车的加入/查询/清空/删除条目；订单的下单预校验、创建订单、免费课报名、分页查询、详情、状态、取消、删除；" +
		"订单明细分页/详情、报名人数统计、学生报名课程数统计、课程购买信息、是否已购买校验；" +
		"退款申请的提交/审批/取消/分页/下一条/详情；订单发起支付、支付渠道查询。",
	"learning": "学习：我的课程分页/正在学习/详情/删除/学习人数/有效性；学习计划查询与保存；课程学习进度查询、学习记录上报；" +
		"笔记的创建/分页/收藏/取消收藏/更新/删除；今日积分、积分榜、赛季列表、签到与签到记录；" +
		"互动问答的创建/分页/详情/更新/删除、回复创建与分页；管理端笔记/问答/回复的分页与隐藏/显示。",
	"remark": "互动：对业务对象点赞、取消点赞、批量查询已点赞的业务 ID。",
	"media": "媒资：申请文件上传/查询文件/删除文件；媒资分页查询与保存、上传/播放/预览签名、批量删除与单个删除媒资。",
	"exam": "考试：题目的新增/更新/删除/分页/批量查询/详情、题目分数查询、教师出题数统计、按业务查询题目、题目名校验；" +
		"题目业务关联的批量保存、按业务批量查询/按业务 ID 查询、题目业务总分查询。",
	"pay": "支付：支付渠道的查询/新增/更新；支付订单创建与状态查询；退款订单创建与状态查询。",
	"promotion": "营销：优惠券的创建/分页/可领取列表/详情/发放/暂停/删除；" +
		"用户优惠券的领取、兑换码兑换、我的优惠券分页、可用优惠券、优惠金额计算、核销、退还、优惠规则查询；兑换码分页。",
	"data": "数据看板：查询看板(用户/课程/订单总量)、设置看板、查询今日数据、设置今日数据、查询课程 TOP10、设置 TOP10。",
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
			b("cellPhone", "string", "手机号", true, "13800000001"), b("password", "string", "密码", true, "123456")),
		newRoute("auth", http.MethodPost, "/accounts/login", "账号登录（同 /login）", "write",
			b("cellPhone", "string", "手机号", true, ""), b("password", "string", "密码", true, "")),
		newRoute("auth", http.MethodPost, "/accounts/logout", "退出登录", "write"),
		newRoute("auth", http.MethodGet, "/accounts/refresh", "刷新 token", "read"),
		newRoute("auth", http.MethodGet, "/jwks", "获取 JWT 公钥集", "read"),
		newRoute("auth", http.MethodGet, "/roles/list", "查询所有角色", "read"),
		newRoute("auth", http.MethodGet, "/roles", "查询所有角色", "read"),
		newRoute("auth", http.MethodPost, "/roles", "新增/保存角色", "write",
			b("id", "integer", "角色ID（更新时）", false, ""), b("code", "string", "角色编码", false, ""),
			b("name", "string", "角色名", true, ""), b("type", "integer", "角色类型", false, "")),
		newRoute("auth", http.MethodGet, "/roles/:id", "根据ID查询角色", "read"),
		newRoute("auth", http.MethodPut, "/roles/:id", "更新角色", "write",
			b("code", "string", "角色编码", false, ""), b("name", "string", "角色名", false, ""),
			b("type", "integer", "角色类型", false, "")),
		newRoute("auth", http.MethodDelete, "/roles/:id", "删除角色", "danger"),
		newRoute("auth", http.MethodGet, "/menus", "查询菜单列表（可按父ID过滤）", "read",
			q("parentId", "integer", "父菜单ID，缺省查询全部", false, "")),
		newRoute("auth", http.MethodGet, "/menus/me", "查询当前用户菜单", "read"),
		newRoute("auth", http.MethodGet, "/menus/parent/:pid", "按父ID查询菜单", "read"),
		newRoute("auth", http.MethodPost, "/menus", "新增/保存菜单", "write",
			b("id", "integer", "菜单ID（更新时）", false, ""), b("parentId", "integer", "父菜单ID", false, "0"),
			b("hasChildren", "integer", "是否有子菜单", false, ""), b("label", "string", "菜单名称", true, ""),
			b("path", "string", "菜单路由", false, ""), b("icon", "string", "菜单图标", false, ""),
			b("priority", "integer", "排序优先级", false, "")),
		newRoute("auth", http.MethodPost, "/menus/role/:roleId", "给角色分配菜单", "write",
			b("menuIds", "array", "菜单ID列表", true, "")),
		newRoute("auth", http.MethodDelete, "/menus/role/:roleId", "移除角色菜单", "danger"),
		newRoute("auth", http.MethodGet, "/menus/:id", "菜单详情", "read"),
		newRoute("auth", http.MethodPut, "/menus/:id", "更新菜单", "write",
			b("parentId", "integer", "父菜单ID", false, ""), b("label", "string", "菜单名称", false, ""),
			b("path", "string", "菜单路由", false, ""), b("icon", "string", "菜单图标", false, ""),
			b("priority", "integer", "排序优先级", false, "")),
		newRoute("auth", http.MethodDelete, "/menus/:id", "删除菜单", "danger"),
		newRoute("auth", http.MethodGet, "/privileges", "查询权限点列表（可按菜单过滤）", "read",
			q("menuId", "integer", "菜单ID，缺省查询全部", false, "")),
		newRoute("auth", http.MethodGet, "/privileges/options/:menuId", "查询菜单下的权限选项", "read"),
		newRoute("auth", http.MethodGet, "/privileges/roles/:roleId/:menuId", "查询角色在某菜单的权限", "read"),
		newRoute("auth", http.MethodPost, "/privileges", "新增/保存权限点", "write",
			b("id", "integer", "权限ID（更新时）", false, ""), b("menuId", "integer", "所属菜单ID", true, ""),
			b("intro", "string", "权限说明", false, ""), b("method", "string", "HTTP方法", false, ""),
			b("uri", "string", "接口地址", false, ""), b("internal", "integer", "是否内部权限", false, "")),
		newRoute("auth", http.MethodPost, "/privileges/role/:roleId", "给角色分配权限", "write",
			b("privilegeIds", "array", "权限ID列表", true, "")),
		newRoute("auth", http.MethodDelete, "/privileges/role/:roleId", "移除角色权限", "danger"),
		newRoute("auth", http.MethodPut, "/privileges/:id", "更新权限点", "write",
			b("menuId", "integer", "所属菜单ID", false, ""), b("intro", "string", "权限说明", false, ""),
			b("method", "string", "HTTP方法", false, ""), b("uri", "string", "接口地址", false, ""),
			b("internal", "integer", "是否内部权限", false, "")),
		newRoute("auth", http.MethodDelete, "/privileges/:id", "删除权限点", "danger"),
	)

	// ---------- user ----------
	add(
		newRoute("user", http.MethodPost, "/users/login", "用户登录", "write",
			b("cellPhone", "string", "手机号", true, ""), b("password", "string", "密码", true, "")),
		newRoute("user", http.MethodGet, "/users/me", "查询当前登录用户信息", "read"),
		newRoute("user", http.MethodGet, "/users/list", "按ID列表批量查询用户", "read",
			q("ids", "array", "用户ID列表，逗号分隔", true, "1,2,3")),
		newRoute("user", http.MethodGet, "/users/ids", "手机号换取用户ID", "read",
			q("phone", "string", "手机号", true, "13800000000")),
		newRoute("user", http.MethodGet, "/users/checkCellphone", "校验手机号是否已注册", "read",
			q("cellphone", "string", "手机号", true, "13800000000")),
		newRoute("user", http.MethodGet, "/users/:id/type", "查询用户类型", "read"),
		newRoute("user", http.MethodGet, "/users/:id", "查询用户详情", "read"),
		newRoute("user", http.MethodPost, "/users", "创建用户", "write",
			b("username", "string", "用户名", true, ""), b("cellPhone", "string", "手机号", true, ""),
			b("password", "string", "密码", false, ""), b("type", "integer", "用户类型 1员工 2学生 3教师", false, "2"),
			b("name", "string", "展示昵称", false, "")),
		newRoute("user", http.MethodPut, "/users/:id/password/default", "重置为默认密码", "danger"),
		newRoute("user", http.MethodPut, "/users/:id/status/:status", "修改用户状态", "write"),
		newRoute("user", http.MethodPut, "/users/:id", "更新用户资料", "write",
			b("name", "string", "昵称", false, ""), b("icon", "string", "头像", false, ""),
			b("job", "string", "职位", false, "")),
		newRoute("user", http.MethodPost, "/students/register", "学生注册", "write",
			b("username", "string", "用户名", true, ""), b("cellPhone", "string", "手机号", true, ""),
			b("password", "string", "密码", false, ""), b("type", "integer", "用户类型", false, "2"),
			b("name", "string", "昵称", false, "")),
		newRoute("user", http.MethodPut, "/students/password", "修改学生密码", "write",
			b("oldPassword", "string", "旧密码", true, ""), b("newPassword", "string", "新密码", true, "")),
		newRoute("user", http.MethodGet, "/students/page", "分页查询学生", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("name", "string", "姓名/用户名", false, "")),
		newRoute("user", http.MethodGet, "/teachers/page", "分页查询教师", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("name", "string", "姓名", false, "")),
		newRoute("user", http.MethodGet, "/staffs/page", "分页查询员工", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("name", "string", "姓名", false, "")),
	)

	// ---------- course ----------
	add(
		newRoute("course", http.MethodGet, "/courses/baseInfo/:id", "查询课程基本信息", "read"),
		newRoute("course", http.MethodPost, "/courses/baseInfo/save", "保存课程基本信息", "write",
			b("name", "string", "课程名称", true, ""), b("courseType", "integer", "课程类型", false, ""),
			b("coverUrl", "string", "封面地址", false, ""), b("firstCateId", "integer", "一级分类ID", false, ""),
			b("secondCateId", "integer", "二级分类ID", false, ""), b("thirdCateId", "integer", "三级分类ID", false, ""),
			b("free", "integer", "是否免费 0否 1是", false, ""), b("price", "integer", "价格(分)", false, "")),
		newRoute("course", http.MethodPost, "/courses/upShelf", "课程上架", "write", b("id", "integer", "课程ID", true, "")),
		newRoute("course", http.MethodPost, "/courses/downShelf", "课程下架", "write", b("id", "integer", "课程ID", true, "")),
		newRoute("course", http.MethodDelete, "/courses/delete/:id", "删除课程", "danger"),
		newRoute("course", http.MethodGet, "/courses/page", "分页查询课程", "read",
			q("page", "integer", "页码", false, "1"), q("pageNo", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("keyword", "string", "课程名称关键词", false, "")),
		newRoute("course", http.MethodGet, "/courses/checkName", "校验课程名是否重复", "read",
			q("name", "string", "课程名", true, ""), q("id", "integer", "排除的课程ID", false, "")),
		newRoute("course", http.MethodGet, "/courses/catas/:id", "查询课程目录", "read"),
		withRawBody(newRoute("course", http.MethodPost, "/courses/catas/save/:id/:step", "保存课程目录（章节+小节）", "write",
			b("chapters", "array", "章节树（含 sections），元素字段 id/type/name/index/sections", true, "")), "chapters"),
		newRoute("course", http.MethodGet, "/courses/teachers/:id", "查询课程教师", "read"),
		newRoute("course", http.MethodPost, "/courses/teachers/save", "保存课程教师", "write",
			b("courseId", "integer", "课程ID", true, ""), b("teacherIds", "array", "教师ID列表", true, "")),
		newRoute("course", http.MethodPost, "/courses/subjects/save/:id", "保存课程题目", "write",
			b("subjectIds", "array", "题目ID列表", true, "")),
		newRoute("course", http.MethodGet, "/courses/subjects/get/:id", "查询课程题目", "read"),
		newRoute("course", http.MethodGet, "/courses/simpleInfo/list", "批量查询课程简介", "read",
			q("ids", "array", "课程ID列表，逗号分隔", true, "1,2,3")),
		newRoute("course", http.MethodGet, "/courses/catas/index/list/:id", "查询目录下的小节索引", "read"),
		newRoute("course", http.MethodGet, "/courses/checkBeforeUpShelf/:id", "上架前校验", "read"),
		newRoute("course", http.MethodPost, "/courses/media/save/:id", "保存课程媒资", "write",
			b("catalogueId", "integer", "小节ID", true, ""), b("mediaId", "integer", "媒资ID", true, ""),
			b("videoName", "string", "视频名称", false, "")),
		newRoute("course", http.MethodGet, "/categorys/list", "查询分类列表（可按父ID过滤）", "read",
			q("parentId", "integer", "父分类ID", false, "")),
		newRoute("course", http.MethodPost, "/categorys/add", "新增分类", "write",
			b("name", "string", "分类名", true, ""), b("parentId", "integer", "父分类ID", false, "0"),
			b("level", "integer", "层级 1/2/3", false, ""), b("priority", "integer", "排序优先级", false, "")),
		newRoute("course", http.MethodDelete, "/categorys/:id", "删除分类", "danger"),
		newRoute("course", http.MethodPut, "/categorys/update", "更新分类", "write",
			b("id", "integer", "分类ID", true, ""), b("name", "string", "分类名", false, ""),
			b("priority", "integer", "排序优先级", false, "")),
		newRoute("course", http.MethodGet, "/categorys/all", "查询全部分类（树）", "read"),
		newRoute("course", http.MethodGet, "/categorys/getAllOfOneLevel", "查询所有一级分类", "read"),
		newRoute("course", http.MethodGet, "/catalogues/batchQuery", "批量查询目录", "read",
			q("ids", "array", "目录ID列表，逗号分隔", true, "")),
	)

	// ---------- search ----------
	add(
		newRoute("search", http.MethodGet, "/courses/portal", "课程门户搜索（关键词/分类/免费/排序/分页）", "read",
			q("keyword", "string", "课程关键词", false, ""), q("category", "integer", "分类ID", false, ""),
			q("free", "boolean", "是否只看免费课", false, "true"), q("sortBy", "string", "排序：new/hot/默认评分", false, "hot"),
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("search", http.MethodGet, "/courses/name", "按名称搜索课程ID", "read",
			q("keyword", "string", "课程关键词，如 Go、Java", true, "Go")),
		newRoute("search", http.MethodPost, "/courses/up", "课程上架索引更新（内部）", "write"),
		newRoute("search", http.MethodPost, "/courses/down", "课程下架索引更新（内部）", "write"),
		newRoute("search", http.MethodPost, "/interests", "保存用户兴趣", "write",
			b("interests", "array", "兴趣标签列表", true, "")),
		newRoute("search", http.MethodGet, "/interests", "查询用户兴趣", "read"),
		newRoute("search", http.MethodGet, "/interests/:id/courses", "按兴趣推荐课程", "read"),
		newRoute("search", http.MethodGet, "/recommend/best", "推荐热门/精品课程", "read"),
		newRoute("search", http.MethodGet, "/recommend/new", "推荐最新课程", "read"),
		newRoute("search", http.MethodGet, "/recommend/free", "推荐免费课程", "read"),
	)

	// ---------- trade ----------
	add(
		newRoute("trade", http.MethodPost, "/carts", "加入购物车", "write",
			b("courseId", "integer", "课程ID", true, "")),
		newRoute("trade", http.MethodGet, "/carts", "查询购物车", "read"),
		newRoute("trade", http.MethodDelete, "/carts", "清空购物车", "write"),
		newRoute("trade", http.MethodDelete, "/carts/:id", "删除购物车条目", "write"),
		newRoute("trade", http.MethodGet, "/orders/page", "分页查询我的订单", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("status", "integer", "订单状态", false, "")),
		newRoute("trade", http.MethodGet, "/orders/prePlaceOrder", "下单预校验/试算", "read",
			q("courseIds", "array", "课程ID列表，逗号分隔", true, "")),
		newRoute("trade", http.MethodPost, "/orders/placeOrder", "创建订单（购买课程）", "danger",
			b("courseIds", "array", "课程ID列表", true, "")),
		newRoute("trade", http.MethodPost, "/orders/freeCourse/:courseId", "免费课报名", "write"),
		newRoute("trade", http.MethodGet, "/orders/:id", "订单详情", "read"),
		newRoute("trade", http.MethodGet, "/orders/:id/status", "订单状态", "read"),
		newRoute("trade", http.MethodPut, "/orders/:id/cancel", "取消订单", "write"),
		newRoute("trade", http.MethodDelete, "/orders/:id", "删除订单", "danger"),
		newRoute("trade", http.MethodGet, "/order-details/page", "分页查询订单明细", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("orderId", "integer", "订单ID", false, "")),
		newRoute("trade", http.MethodGet, "/order-details/enrollNum", "统计课程报名人数", "read",
			q("courseIdList", "array", "课程ID列表，逗号分隔", true, "")),
		newRoute("trade", http.MethodGet, "/order-details/enrollCourse", "统计学生报名课程数", "read",
			q("studentIds", "array", "学生ID列表，逗号分隔", true, "")),
		newRoute("trade", http.MethodGet, "/order-details/purchaseInfo", "查询课程购买信息", "read",
			q("courseId", "integer", "课程ID", true, "")),
		newRoute("trade", http.MethodGet, "/order-details/course/:id", "校验是否已购买课程", "read"),
		newRoute("trade", http.MethodGet, "/order-details/:id", "订单明细详情", "read"),
		newRoute("trade", http.MethodPost, "/refund-apply", "提交退款申请", "danger",
			b("orderDetailId", "integer", "订单明细ID", true, ""), b("refundReason", "string", "退款原因", false, "")),
		newRoute("trade", http.MethodPut, "/refund-apply/approval", "审批退款申请", "danger",
			b("id", "integer", "退款申请ID", true, ""), b("agree", "boolean", "是否同意", true, "")),
		newRoute("trade", http.MethodPut, "/refund-apply/cancel", "取消退款申请", "write",
			b("id", "integer", "退款申请ID", true, "")),
		newRoute("trade", http.MethodGet, "/refund-apply/page", "分页查询退款申请", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("trade", http.MethodGet, "/refund-apply/next", "查询下一待审批退款", "read"),
		newRoute("trade", http.MethodGet, "/refund-apply/:id", "退款申请详情", "read"),
		newRoute("trade", http.MethodPost, "/pay/order", "订单发起支付", "danger",
			b("orderId", "integer", "订单ID", true, ""), b("payType", "integer", "支付类型", false, ""),
			b("payChannel", "string", "支付渠道", false, "")),
		newRoute("trade", http.MethodGet, "/pay/channels", "查询可用支付渠道", "read"),
	)

	// ---------- promotion ----------
	add(
		newRoute("promotion", http.MethodPost, "/coupons", "创建优惠券", "write",
			b("name", "string", "券名称", true, ""), b("type", "integer", "券类型", false, ""),
			b("discountType", "integer", "优惠类型 1满减 2满折 3折扣 4无门槛", false, ""),
			b("specific", "integer", "是否限定范围", false, ""), b("discountValue", "integer", "优惠值", false, ""),
			b("thresholdAmount", "integer", "门槛金额(分)", false, ""), b("maxDiscountAmount", "integer", "最高优惠(分)", false, ""),
			b("obtainWay", "integer", "领取方式", false, ""), b("status", "integer", "状态", false, ""),
			b("totalNum", "integer", "发放总量", false, ""), b("userLimit", "integer", "每人限领", false, "")),
		newRoute("promotion", http.MethodGet, "/coupons/page", "分页查询优惠券", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("promotion", http.MethodGet, "/coupons/list", "查询可领取优惠券", "read"),
		newRoute("promotion", http.MethodGet, "/coupons/:id", "优惠券详情及规则", "read"),
		newRoute("promotion", http.MethodPut, "/coupons/:id/issue", "发放优惠券", "write"),
		newRoute("promotion", http.MethodPut, "/coupons/:id/pause", "暂停优惠券", "write"),
		newRoute("promotion", http.MethodDelete, "/coupons/:id", "删除优惠券", "danger"),
		newRoute("promotion", http.MethodPost, "/user-coupons/:couponId/receive", "领取优惠券", "write"),
		newRoute("promotion", http.MethodPost, "/user-coupons/:code/exchange", "兑换码兑换", "write"),
		newRoute("promotion", http.MethodGet, "/user-coupons/page", "分页查询我的优惠券", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10"),
			q("status", "integer", "状态", false, "")),
		newRoute("promotion", http.MethodPost, "/user-coupons/available", "查询我的可用优惠券", "read"),
		newRoute("promotion", http.MethodPost, "/user-coupons/discount", "计算优惠金额", "read",
			b("totalAmount", "integer", "订单总金额(分)", true, ""), b("couponIds", "array", "指定用户优惠券ID列表", false, "")),
		newRoute("promotion", http.MethodPut, "/user-coupons/use", "使用优惠券", "write",
			b("couponIds", "array", "用户优惠券ID列表", true, "")),
		newRoute("promotion", http.MethodPut, "/user-coupons/refund", "退回优惠券", "write",
			b("couponIds", "array", "用户优惠券ID列表", true, "")),
		newRoute("promotion", http.MethodGet, "/user-coupons/rules", "查询优惠券规则", "read"),
		newRoute("promotion", http.MethodGet, "/codes/page", "分页查询兑换码", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10")),
	)

	// ---------- learning ----------
	add(
		newRoute("learning", http.MethodGet, "/lessons/page", "分页查询我的课程", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("status", "integer", "课程状态", false, "")),
		newRoute("learning", http.MethodGet, "/lessons/now", "查询正在学习", "read"),
		newRoute("learning", http.MethodGet, "/lessons/plans", "查询学习计划", "read"),
		newRoute("learning", http.MethodPost, "/lessons/plans", "保存学习计划", "write",
			b("courseId", "integer", "课程ID", true, ""), b("weekFreq", "integer", "每周学习频率", false, "")),
		newRoute("learning", http.MethodGet, "/lessons/:courseId", "课程学习详情", "read"),
		newRoute("learning", http.MethodDelete, "/lessons/:courseId", "删除我的课程", "danger"),
		newRoute("learning", http.MethodGet, "/lessons/:courseId/count", "统计课程学习人数", "read"),
		newRoute("learning", http.MethodGet, "/lessons/:courseId/valid", "校验课时是否有效/已购买", "read"),
		newRoute("learning", http.MethodGet, "/learning-records/course/:courseId", "查询课程学习进度", "read"),
		newRoute("learning", http.MethodPost, "/learning-records", "保存学习记录", "write",
			b("courseId", "integer", "课程ID", true, ""), b("sectionId", "integer", "小节ID", false, ""),
			b("moment", "integer", "观看秒数", false, ""), b("finished", "boolean", "是否学完", false, "")),
		newRoute("learning", http.MethodPost, "/notes", "创建笔记", "write",
			b("courseId", "integer", "课程ID", true, ""), b("chapterId", "integer", "章节ID", false, ""),
			b("sectionId", "integer", "小节ID", false, ""), b("noteMoment", "integer", "笔记时间点(秒)", false, ""),
			b("content", "string", "笔记内容", true, ""), b("isPrivate", "integer", "是否私密 0/1", false, ""),
			b("hidden", "integer", "是否隐藏 0/1", false, "")),
		newRoute("learning", http.MethodGet, "/notes/page", "分页查询笔记", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("mine", "boolean", "是否只看我的", false, ""),
			q("courseId", "integer", "课程ID", false, ""), q("courseName", "string", "课程名关键词", false, "")),
		newRoute("learning", http.MethodPost, "/notes/gathers/:id", "收藏笔记", "write"),
		newRoute("learning", http.MethodDelete, "/notes/gathers/:id", "取消收藏笔记", "write"),
		newRoute("learning", http.MethodPut, "/notes/:id", "更新笔记", "write",
			b("content", "string", "笔记内容", true, ""), b("isPrivate", "integer", "是否私密 0/1", false, "")),
		newRoute("learning", http.MethodDelete, "/notes/:id", "删除笔记", "danger"),
		newRoute("learning", http.MethodGet, "/points/today", "查询今日积分", "read"),
		newRoute("learning", http.MethodGet, "/boards", "查询积分榜单", "read"),
		newRoute("learning", http.MethodGet, "/boards/seasons/list", "查询赛季列表", "read"),
		newRoute("learning", http.MethodPost, "/sign-records", "签到", "write"),
		newRoute("learning", http.MethodGet, "/sign-records", "查询签到记录", "read"),
		newRoute("learning", http.MethodPost, "/questions", "创建互动问答", "write",
			b("title", "string", "问题标题", true, ""), b("description", "string", "问题描述", false, ""),
			b("courseId", "integer", "课程ID", false, ""), b("chapterId", "integer", "章节ID", false, ""),
			b("sectionId", "integer", "小节ID", false, ""), b("anonymity", "integer", "是否匿名 0/1", false, "")),
		newRoute("learning", http.MethodGet, "/questions/page", "分页查询互动问答", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("courseId", "integer", "课程ID", false, ""),
			q("courseName", "string", "课程名关键词", false, "")),
		newRoute("learning", http.MethodGet, "/questions/:id", "互动问答详情", "read"),
		newRoute("learning", http.MethodPut, "/questions/:id", "更新互动问答", "write",
			b("title", "string", "问题标题", true, ""), b("description", "string", "问题描述", false, "")),
		newRoute("learning", http.MethodDelete, "/questions/:id", "删除互动问答", "danger"),
		newRoute("learning", http.MethodPost, "/replies", "回复互动问答", "write",
			b("questionId", "integer", "问题ID", true, ""), b("content", "string", "回复内容", true, ""),
			b("answerId", "integer", "回复的目标回答ID", false, ""), b("anonymity", "integer", "是否匿名 0/1", false, "")),
		newRoute("learning", http.MethodGet, "/replies/page", "分页查询回复", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("questionId", "integer", "问题ID", false, "")),
		newRoute("learning", http.MethodGet, "/admin/notes/page", "管理端分页查询笔记", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("hidden", "integer", "隐藏状态", false, "")),
		newRoute("learning", http.MethodPut, "/admin/notes/:id/hidden/:hidden", "管理端隐藏/显示笔记", "write"),
		newRoute("learning", http.MethodGet, "/admin/questions/page", "管理端分页查询问答", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("hidden", "integer", "隐藏状态", false, "")),
		newRoute("learning", http.MethodPut, "/admin/questions/:id/hidden/:hidden", "管理端隐藏/显示问答", "write"),
		newRoute("learning", http.MethodGet, "/admin/replies/page", "管理端分页查询回复", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("hidden", "integer", "隐藏状态", false, "")),
		newRoute("learning", http.MethodPut, "/admin/replies/:id/hidden/:hidden", "管理端隐藏/显示回复", "write"),
	)

	// ---------- exam ----------
	add(
		newRoute("exam", http.MethodPost, "/questions", "新增/保存题目", "write",
			b("name", "string", "题干", true, ""), b("type", "integer", "题目类型", true, ""),
			b("difficulty", "integer", "难度", false, ""), b("cateId1", "integer", "一级分类ID", false, ""),
			b("cateId2", "integer", "二级分类ID", false, ""), b("cateId3", "integer", "三级分类ID", false, ""),
			b("score", "integer", "分值", false, ""), b("options", "string", "选项(JSON/文本)", false, ""),
			b("answer", "string", "答案", false, ""), b("analysis", "string", "解析", false, "")),
		newRoute("exam", http.MethodGet, "/questions/page", "分页查询题目", "read",
			q("pageNo", "integer", "页码", false, "1"), q("pageSize", "integer", "每页数量", false, "10"),
			q("name", "string", "题干关键词", false, ""), q("type", "integer", "题目类型", false, "")),
		newRoute("exam", http.MethodGet, "/questions/list", "按ID列表查询题目", "read",
			q("ids", "array", "题目ID列表，逗号分隔", true, "")),
		newRoute("exam", http.MethodGet, "/questions/scores", "查询题目分数", "read",
			q("ids", "array", "题目ID列表，逗号分隔", true, "")),
		newRoute("exam", http.MethodGet, "/questions/numOfTeacher", "查询教师题目数量", "read",
			q("ids", "array", "教师ID列表，逗号分隔", false, "")),
		newRoute("exam", http.MethodGet, "/questions/listOfBiz", "按业务查询题目", "read",
			q("bizId", "integer", "业务ID", true, "")),
		newRoute("exam", http.MethodGet, "/questions/checkName", "校验题目名称", "read",
			q("name", "string", "题干名称", true, "")),
		newRoute("exam", http.MethodGet, "/questions/:id", "题目详情", "read"),
		newRoute("exam", http.MethodPut, "/questions/:id", "更新题目", "write",
			b("name", "string", "题干", false, ""), b("type", "integer", "题目类型", false, ""),
			b("difficulty", "integer", "难度", false, ""), b("score", "integer", "分值", false, ""),
			b("cateId1", "integer", "一级分类ID", false, ""), b("cateId2", "integer", "二级分类ID", false, ""),
			b("cateId3", "integer", "三级分类ID", false, ""), b("options", "string", "选项", false, ""),
			b("answer", "string", "答案", false, ""), b("analysis", "string", "解析", false, "")),
		newRoute("exam", http.MethodDelete, "/questions/:id", "删除题目", "danger"),
		withRawBody(newRoute("exam", http.MethodPost, "/question-biz/list", "批量保存题目业务关联", "write",
			b("items", "array", "元素字段 bizId/questionId", true, "")), "items"),
		newRoute("exam", http.MethodGet, "/question-biz/biz/list", "查询题目业务关联列表", "read",
			q("ids", "array", "业务ID列表，逗号分隔", true, "")),
		newRoute("exam", http.MethodGet, "/question-biz/biz/:id", "按业务ID查询题目关联", "read"),
		newRoute("exam", http.MethodGet, "/question-biz/scores", "查询题目业务分数", "read",
			q("ids", "array", "业务ID列表，逗号分隔", true, "")),
	)

	// ---------- remark ----------
	add(
		newRoute("remark", http.MethodPost, "/likes", "点赞业务", "write",
			b("bizId", "integer", "业务ID", true, ""), b("bizType", "string", "业务类型", false, "")),
		newRoute("remark", http.MethodDelete, "/likes", "取消点赞", "write",
			q("bizId", "integer", "业务ID", true, "")),
		newRoute("remark", http.MethodGet, "/likes/list", "批量查询是否点赞", "read",
			q("bizIds", "array", "业务ID列表，逗号分隔", true, "")),
	)

	// ---------- message ----------
	add(
		newRoute("message", http.MethodPost, "/sms/message", "发送短信", "danger",
			b("phone", "string", "手机号", true, "13800000000"), b("templateCode", "string", "短信模板编码", true, ""),
			b("templateParam", "string", "模板参数JSON", false, "")),
		newRoute("message", http.MethodPost, "/message-templates", "保存短信模板", "write",
			b("name", "string", "模板名称", true, ""), b("platformCode", "string", "短信平台编码", false, ""),
			b("signName", "string", "签名", false, ""), b("thirdTemplateCode", "string", "第三方模板编码", false, ""),
			b("content", "string", "模板内容", true, ""), b("status", "integer", "状态", false, "")),
		newRoute("message", http.MethodGet, "/message-templates", "分页查询短信模板", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("message", http.MethodPut, "/message-templates/:id", "更新短信模板", "write",
			b("name", "string", "模板名称", false, ""), b("platformCode", "string", "短信平台编码", false, ""),
			b("signName", "string", "签名", false, ""), b("thirdTemplateCode", "string", "第三方模板编码", false, ""),
			b("content", "string", "模板内容", false, ""), b("status", "integer", "状态", false, "")),
		newRoute("message", http.MethodGet, "/message-templates/:id", "短信模板详情", "read"),
		newRoute("message", http.MethodPost, "/notice-templates", "保存通知模板", "write",
			b("name", "string", "模板名称", true, ""), b("code", "string", "模板编码", false, ""),
			b("type", "integer", "通知类型", false, ""), b("status", "integer", "状态", false, ""),
			b("title", "string", "通知标题", false, ""), b("content", "string", "通知内容", false, ""),
			b("isSmsTemplate", "integer", "是否同时发短信", false, "")),
		newRoute("message", http.MethodGet, "/notice-templates", "分页查询通知模板", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("message", http.MethodPut, "/notice-templates/:id", "更新通知模板", "write",
			b("name", "string", "模板名称", false, ""), b("code", "string", "模板编码", false, ""),
			b("type", "integer", "通知类型", false, ""), b("status", "integer", "状态", false, ""),
			b("title", "string", "通知标题", false, ""), b("content", "string", "通知内容", false, ""),
			b("isSmsTemplate", "integer", "是否同时发短信", false, "")),
		newRoute("message", http.MethodGet, "/notice-templates/:id", "通知模板详情", "read"),
		newRoute("message", http.MethodPost, "/notice-tasks", "保存通知任务", "write",
			b("templateId", "integer", "通知模板ID", true, ""), b("name", "string", "任务名称", true, ""),
			b("partial", "integer", "是否分批", false, ""), b("maxTimes", "integer", "最大重试次数", false, ""),
			b("interval", "integer", "间隔(秒)", false, ""), b("finished", "integer", "是否完成", false, "")),
		newRoute("message", http.MethodGet, "/notice-tasks", "分页查询通知任务", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("message", http.MethodPut, "/notice-tasks/:id", "更新通知任务", "write",
			b("templateId", "integer", "通知模板ID", false, ""), b("name", "string", "任务名称", false, ""),
			b("partial", "integer", "是否分批", false, ""), b("maxTimes", "integer", "最大重试次数", false, ""),
			b("interval", "integer", "间隔(秒)", false, ""), b("finished", "integer", "是否完成", false, "")),
		newRoute("message", http.MethodGet, "/notice-tasks/:id", "通知任务详情", "read"),
		newRoute("message", http.MethodPost, "/sms-platforms", "保存短信平台", "write",
			b("name", "string", "平台名称", true, ""), b("code", "string", "平台编码", true, ""),
			b("priority", "integer", "优先级", false, ""), b("status", "integer", "状态", false, "")),
		newRoute("message", http.MethodGet, "/sms-platforms", "分页查询短信平台", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
		newRoute("message", http.MethodPut, "/sms-platforms/:id", "更新短信平台", "write",
			b("name", "string", "平台名称", false, ""), b("code", "string", "平台编码", false, ""),
			b("priority", "integer", "优先级", false, ""), b("status", "integer", "状态", false, "")),
		newRoute("message", http.MethodGet, "/sms-platforms/:id", "短信平台详情", "read"),
		newRoute("message", http.MethodPost, "/inboxes", "保存收件箱消息", "write",
			b("userId", "integer", "接收用户ID", true, ""), b("type", "integer", "消息类型", true, ""),
			b("title", "string", "标题", true, ""), b("content", "string", "内容", true, "")),
		newRoute("message", http.MethodGet, "/inboxes", "分页查询收件箱", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10")),
	)

	// ---------- pay ----------
	add(
		newRoute("pay", http.MethodGet, "/pay-channels/list", "查询支付渠道", "read"),
		newRoute("pay", http.MethodPost, "/pay-channels", "保存支付渠道", "write",
			b("name", "string", "渠道名称", true, ""), b("channelCode", "string", "渠道编码", true, ""),
			b("channelPriority", "integer", "渠道优先级", false, ""), b("channelIcon", "string", "渠道图标", false, ""),
			b("status", "integer", "状态", false, "")),
		newRoute("pay", http.MethodPut, "/pay-channels/:id", "更新支付渠道", "write",
			b("name", "string", "渠道名称", false, ""), b("channelCode", "string", "渠道编码", false, ""),
			b("channelPriority", "integer", "渠道优先级", false, ""), b("channelIcon", "string", "渠道图标", false, ""),
			b("status", "integer", "状态", false, "")),
		newRoute("pay", http.MethodPost, "/pay-orders", "创建支付订单", "danger",
			b("bizOrderNo", "integer", "业务订单号", true, ""), b("bizUserId", "integer", "业务用户ID", false, ""),
			b("payChannelCode", "string", "支付渠道编码", true, ""), b("amount", "integer", "支付金额(分)", true, ""),
			b("payType", "integer", "支付类型", false, ""), b("notifyUrl", "string", "回调地址", false, "")),
		newRoute("pay", http.MethodGet, "/pay-orders/:bizOrderId/status", "查询支付订单状态", "read"),
		newRoute("pay", http.MethodPost, "/refund-orders", "创建退款订单", "danger",
			b("bizOrderNo", "integer", "业务订单号", true, ""), b("bizRefundOrderNo", "integer", "业务退款单号", true, ""),
			b("payOrderNo", "integer", "支付订单号", false, ""), b("refundAmount", "integer", "退款金额(分)", true, ""),
			b("totalAmount", "integer", "原订单总额(分)", false, ""), b("payChannelCode", "string", "支付渠道编码", false, "")),
		newRoute("pay", http.MethodGet, "/refund-orders/:bizRefundOrderId/status", "查询退款订单状态", "read"),
	)

	// ---------- data ----------
	add(
		newRoute("data", http.MethodGet, "/data/board", "查询数据看板（用户/课程/订单总量）", "read"),
		newRoute("data", http.MethodPut, "/data/board/set", "设置/刷新数据看板", "write"),
		newRoute("data", http.MethodGet, "/data/today", "查询今日数据（新增用户/订单/课程）", "read"),
		newRoute("data", http.MethodPut, "/data/today/set", "设置/刷新今日数据", "write"),
		newRoute("data", http.MethodGet, "/data/top10", "查询课程 TOP10（按评分）", "read"),
		newRoute("data", http.MethodPut, "/data/top10/set", "设置/刷新 TOP10", "write"),
	)

	// ---------- media ----------
	add(
		newRoute("media", http.MethodPost, "/files", "申请文件上传", "write",
			b("filename", "string", "文件名", true, ""), b("platform", "integer", "存储平台 1阿里 2腾讯 等", false, "")),
		newRoute("media", http.MethodGet, "/files/:id", "查询文件信息", "read"),
		newRoute("media", http.MethodDelete, "/files/:id", "删除文件", "danger"),
		newRoute("media", http.MethodGet, "/medias", "分页查询媒资", "read",
			q("pageNo", "integer", "页码", false, "1"), q("page", "integer", "页码(兼容)", false, ""),
			q("pageSize", "integer", "每页数量", false, "10"), q("filename", "string", "文件名关键词", false, "")),
		newRoute("media", http.MethodPost, "/medias", "保存媒资", "write",
			b("fileId", "string", "文件ID", true, ""), b("filename", "string", "文件名", true, ""),
			b("mediaUrl", "string", "媒资地址", true, ""), b("coverUrl", "string", "封面地址", false, ""),
			b("duration", "number", "时长(秒)", false, ""), b("requestId", "string", "上传请求ID", false, ""),
			b("status", "integer", "状态", false, ""), b("size", "integer", "大小(字节)", false, ""),
			b("creater", "integer", "创建人ID", false, "")),
		newRoute("media", http.MethodGet, "/medias/signature/upload", "获取上传签名", "read"),
		newRoute("media", http.MethodGet, "/medias/signature/play", "获取播放签名", "read",
			q("sectionId", "integer", "小节ID", true, "")),
		newRoute("media", http.MethodGet, "/medias/signature/preview", "获取预览签名", "read",
			q("mediaId", "integer", "媒资ID", true, "")),
		newRoute("media", http.MethodDelete, "/medias", "批量删除媒资", "danger",
			q("ids", "array", "媒资ID列表，逗号分隔", true, "")),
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
