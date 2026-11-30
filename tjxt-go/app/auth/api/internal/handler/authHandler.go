package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/app/auth/api/internal/svc"
	"tjxt/common/core/response"
	pbUser "tjxt/rpc/user"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// User 用户表
type User struct {
	ID        int64  `gorm:"column:id;primaryKey" json:"id"`
	Username  string `gorm:"column:username" json:"username"`
	CellPhone string `gorm:"column:cell_phone" json:"cellPhone"`
	Password  string `gorm:"column:password" json:"-"`
	Status    int    `gorm:"column:status" json:"status"`
	Type      int    `gorm:"column:type" json:"type"`
}

func (User) TableName() string { return "user" }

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
func Login(ctx *svc.ServiceContext, accessSecret string, accessExpire int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CellPhone string `json:"cellPhone"`
			Password  string `json:"password"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}

		// 登录校验：优先调用 User RPC，未配置时降级直连用户库
		var (
			userId    int64
			username  string
			cellPhone = req.CellPhone
			userType  int
		)

		if ctx.UserRpc != nil {
			resp, err := ctx.UserRpc.QueryUserDetail(r.Context(), &pbUser.LoginReq{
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
			userId = resp.UserId
			username = resp.Username
			userType = int(resp.Type)
		} else {
			var user User
			if err := ctx.UserDB.Where("cell_phone = ? AND status = 1", req.CellPhone).First(&user).Error; err != nil {
				response.Fail(w, r, "手机号或密码错误")
				return
			}
			if user.Password != req.Password {
				response.Fail(w, r, "手机号或密码错误")
				return
			}
			userId = user.ID
			username = user.Username
			cellPhone = user.CellPhone
			userType = user.Type
		}

		// 生成JWT Token
		now := time.Now().Unix()
		claims := jwt.MapClaims{
			"userId": userId,
			"type":   userType,
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		token.Header["alg"] = "HS256"
		tokenStr, err := token.SignedString([]byte(accessSecret))
		if err != nil {
			response.Fail(w, r, "生成token失败")
			return
		}

		_ = now
		_ = accessExpire

		response.OkWithData(w, r, map[string]interface{}{
			"token": tokenStr,
			"user": map[string]interface{}{
				"id":        userId,
				"username":  username,
				"nickname":  username,
				"cellPhone": cellPhone,
			},
		})
	}
}
