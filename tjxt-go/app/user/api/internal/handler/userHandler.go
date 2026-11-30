package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/app/user/api/internal/svc"
	"tjxt/common/core/response"
	pbAuth "tjxt/rpc/auth"
	pbCourse "tjxt/rpc/course"
	pbTrade "tjxt/rpc/trade"
	pb "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type LoginReq struct {
	CellPhone string `json:"cellPhone"`
	Password  string `json:"password"`
}

type LoginHandler struct {
	svcCtx *svc.ServiceContext
}

func NewLoginHandler(svcCtx *svc.ServiceContext) *LoginHandler {
	return &LoginHandler{svcCtx: svcCtx}
}

func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginReq
	if err := httpx.Parse(r, &req); err != nil {
		response.Fail(w, r, "参数错误: "+err.Error())
		return
	}

	// 优先通过 user-rpc 校验登录（API 调用 RPC）
	if h.svcCtx.UserRpc != nil {
		resp, err := h.svcCtx.UserRpc.QueryUserDetail(r.Context(), &pb.LoginReq{
			CellPhone: req.CellPhone,
			Password:  req.Password,
		})
		if err != nil {
			response.Fail(w, r, "手机号或密码错误")
			return
		}
		if resp.Status != 1 {
			response.Fail(w, r, "账号已被禁用")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"id":       resp.UserId,
			"username": resp.Username,
			"type":     resp.Type,
			"status":   resp.Status,
		})
		return
	}

	// RPC 未配置时回退到本地数据库查询
	type User struct {
		ID        int64  `gorm:"column:id"`
		Username  string `gorm:"column:username"`
		CellPhone string `gorm:"column:cell_phone"`
		Password  string `gorm:"column:password"`
		Status    int    `gorm:"column:status"`
		Type      int    `gorm:"column:type"`
	}

	var user User
	err := h.svcCtx.DB.Where("cell_phone = ? AND password = ?", req.CellPhone, req.Password).First(&user).Error
	if err != nil {
		response.Fail(w, r, "手机号或密码错误")
		return
	}

	if user.Status != 1 {
		response.Fail(w, r, "账号已被禁用")
		return
	}

	// 返回用户信息（不返回密码）
	result := map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"type":     user.Type,
		"status":   user.Status,
	}

	response.OkWithData(w, r, result)
}

type QueryUserHandler struct {
	svcCtx *svc.ServiceContext
}

func NewQueryUserHandler(svcCtx *svc.ServiceContext) *QueryUserHandler {
	return &QueryUserHandler{svcCtx: svcCtx}
}

func (h *QueryUserHandler) QueryUser(w http.ResponseWriter, r *http.Request) {
	// 路由是 /users/:id，优先取路径参数，兼容 ?id= 查询参数
	idStr := pathvar.Vars(r)["id"]
	if idStr == "" {
		idStr = r.URL.Query().Get("id")
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, r, "无效的用户ID")
		return
	}

	// 优先通过 user-rpc 查询用户（API 调用 RPC）
	if h.svcCtx.UserRpc != nil {
		resp, err := h.svcCtx.UserRpc.QueryUserById(r.Context(), &pb.UserIdReq{Id: id})
		if err != nil {
			response.Fail(w, r, "用户不存在")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"id":        resp.Id,
			"username":  resp.Username,
			"cellPhone": resp.CellPhone,
			"status":    resp.Status,
			"type":      resp.Type,
		})
		return
	}

	// RPC 未配置时回退到本地数据库查询
	type User struct {
		ID        int64  `gorm:"column:id" json:"id"`
		Username  string `gorm:"column:username" json:"username"`
		CellPhone string `gorm:"column:cell_phone" json:"cellPhone"`
		Status    int    `gorm:"column:status" json:"status"`
		Type      int    `gorm:"column:type" json:"type"`
	}

	var user User
	if err := h.svcCtx.DB.Where("id = ?", id).First(&user).Error; err != nil {
		response.Fail(w, r, "用户不存在")
		return
	}

	response.OkWithData(w, r, user)
}

func pageParams(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("pageNo"))
	if page < 1 {
		page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	}
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if pageSize < 1 {
		pageSize = 10
	}
	return page, pageSize
}

// StudentPage 学生分页，补充已购课程数（Trade RPC countEnrollCourseOfStudent）
func StudentPage(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		type U struct {
			ID        int64  `gorm:"column:id" json:"id"`
			Username  string `gorm:"column:username" json:"username"`
			CellPhone string `gorm:"column:cell_phone" json:"cellPhone"`
			Status    int    `gorm:"column:status" json:"status"`
			Type      int    `gorm:"column:type" json:"type"`
		}
		query := svcCtx.DB.Table("user").Where("type = 2")
		if name := r.URL.Query().Get("name"); name != "" {
			query = query.Where("username LIKE ?", "%"+name+"%")
		}
		var total int64
		query.Count(&total)
		var users []U
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&users)

		ids := make([]int64, 0, len(users))
		for _, u := range users {
			ids = append(ids, u.ID)
		}
		enrollMap := make(map[int64]int32)
		if svcCtx.TradeRpc != nil && len(ids) > 0 {
			if resp, err := svcCtx.TradeRpc.CountEnrollCourseOfStudent(r.Context(), &pbTrade.StudentIdsReq{StudentIds: ids}); err == nil {
				enrollMap = resp.CourseMap
			}
		}

		items := make([]map[string]interface{}, 0, len(users))
		for _, u := range users {
			items = append(items, map[string]interface{}{
				"id": u.ID, "username": u.Username, "cellPhone": u.CellPhone,
				"status": u.Status, "type": u.Type, "courseNum": enrollMap[u.ID],
			})
		}
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, items)
	}
}

// TeacherPage 教师分页，补充课程/课时数（Course RPC infoByTeacherIds）
func TeacherPage(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		type T struct {
			ID    int64  `gorm:"column:id" json:"id"`
			Name  string `gorm:"column:name" json:"name"`
			Icon  string `gorm:"column:icon" json:"icon"`
			Job   string `gorm:"column:job" json:"job"`
			Intro string `gorm:"column:intro" json:"intro"`
		}
		query := svcCtx.DB.Table("user_detail").Where("type = 3")
		if name := r.URL.Query().Get("name"); name != "" {
			query = query.Where("name LIKE ?", "%"+name+"%")
		}
		var total int64
		query.Count(&total)
		var teachers []T
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&teachers)

		ids := make([]int64, 0, len(teachers))
		for _, t := range teachers {
			ids = append(ids, t.ID)
		}
		courseNumMap := make(map[int64]int32)
		subNumMap := make(map[int64]int32)
		if svcCtx.CourseRpc != nil && len(ids) > 0 {
			if resp, err := svcCtx.CourseRpc.InfoByTeacherIds(r.Context(), &pbCourse.TeacherIdsReq{TeacherIds: ids}); err == nil {
				for _, it := range resp.Items {
					courseNumMap[it.TeacherId] = it.CourseNum
					subNumMap[it.TeacherId] = it.SubNum
				}
			}
		}

		items := make([]map[string]interface{}, 0, len(teachers))
		for _, t := range teachers {
			items = append(items, map[string]interface{}{
				"id": t.ID, "name": t.Name, "icon": t.Icon, "job": t.Job, "intro": t.Intro,
				"courseNum": courseNumMap[t.ID], "subNum": subNumMap[t.ID],
			})
		}
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, items)
	}
}

// StaffPage 员工分页，补充角色名（Auth RPC listAllRoles）
func StaffPage(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		type S struct {
			ID         int64     `gorm:"column:id" json:"id"`
			Name       string    `gorm:"column:name" json:"name"`
			Icon       string    `gorm:"column:icon" json:"icon"`
			Job        string    `gorm:"column:job" json:"job"`
			RoleID     *int64    `gorm:"column:role_id" json:"roleId"`
			CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
		}
		query := svcCtx.DB.Table("user_detail").Where("type = 1")
		if name := r.URL.Query().Get("name"); name != "" {
			query = query.Where("name LIKE ?", "%"+name+"%")
		}
		var total int64
		query.Count(&total)
		var staffs []S
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&staffs)

		roleNames := make(map[int64]string)
		if svcCtx.AuthRpc != nil {
			if resp, err := svcCtx.AuthRpc.ListAllRoles(r.Context(), &pbAuth.Empty{}); err == nil {
				for _, role := range resp.Roles {
					roleNames[role.Id] = role.Name
				}
			}
		}

		items := make([]map[string]interface{}, 0, len(staffs))
		for _, s := range staffs {
			var roleId int64
			if s.RoleID != nil {
				roleId = *s.RoleID
			}
			items = append(items, map[string]interface{}{
				"id": s.ID, "name": s.Name, "icon": s.Icon, "job": s.Job,
				"roleId": roleId, "roleName": roleNames[roleId], "createTime": s.CreateTime,
			})
		}
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, items)
	}
}
