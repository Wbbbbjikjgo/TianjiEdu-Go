package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Role 角色表
type Role struct {
	ID   int64  `gorm:"column:id;primaryKey" json:"id"`
	Name string `gorm:"column:name" json:"name"`
}

func (Role) TableName() string { return "role" }

// Menu 菜单表
type Menu struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	Name     string `gorm:"column:name" json:"name"`
	ParentID int64  `gorm:"column:parent_id" json:"parentId"`
	Path     string `gorm:"column:path" json:"path"`
	Icon     string `gorm:"column:icon" json:"icon"`
	Sort     int    `gorm:"column:sort" json:"sort"`
}

func (Menu) TableName() string { return "menu" }

// QueryRoleById 根据ID查询角色
func QueryRoleById(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, _ := strconv.ParseInt(idStr, 10, 64)
		var role Role
		if err := db.Where("id = ?", id).First(&role).Error; err != nil {
			response.Fail(w, r, "角色不存在")
			return
		}
		response.OkWithData(w, r, role)
	}
}

// ListAllRoles 查询所有角色
func ListAllRoles(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var roles []Role
		db.Find(&roles)
		response.OkWithData(w, r, roles)
	}
}

// Login 登录
func Login(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CellPhone string `json:"cellPhone"`
			Password  string `json:"password"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		response.OkWithData(w, r, map[string]string{"token": "mock-jwt-token"})
	}
}
