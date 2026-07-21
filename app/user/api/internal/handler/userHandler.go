package handler

import (
	"net/http"
	"strconv"

	"tjxt/app/user/api/internal/svc"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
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

	// 查询用户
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
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, r, "无效的用户ID")
		return
	}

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
