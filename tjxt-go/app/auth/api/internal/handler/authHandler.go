package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/app/auth/api/internal/svc"
	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"
	"tjxt/pkg/jwtauth"
	pbUser "tjxt/rpc/user"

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
	Code string `gorm:"column:code" json:"code"`
	Name string `gorm:"column:name" json:"name"`
	Type int    `gorm:"column:type" json:"type"`
}

func (Role) TableName() string { return "role" }

// Menu 菜单表
type Menu struct {
	ID          int64  `gorm:"column:id;primaryKey" json:"id"`
	ParentID    int64  `gorm:"column:parent_id" json:"parentId"`
	HasChildren int    `gorm:"column:has_children" json:"hasChildren"`
	Label       string `gorm:"column:label" json:"label"`
	Path        string `gorm:"column:path" json:"path"`
	Icon        string `gorm:"column:icon" json:"icon"`
	Priority    int    `gorm:"column:priority" json:"priority"`
}

func (Menu) TableName() string { return "menu" }

// Privilege 权限表
type Privilege struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	MenuID   int64  `gorm:"column:menu_id" json:"menuId"`
	Intro    string `gorm:"column:intro" json:"intro"`
	Method   string `gorm:"column:method" json:"method"`
	URI      string `gorm:"column:uri" json:"uri"`
	Internal int    `gorm:"column:internal" json:"internal"`
}

func (Privilege) TableName() string { return "privilege" }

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

		// 与 Java 一致：RS256 签名，payload 使用 user 字段保存 LoginUser
		ttl := time.Duration(accessExpire) * time.Second
		if ttl <= 0 {
			ttl = 30 * 24 * time.Hour
		}
		tokenStr, err := jwtauth.CreateToken(ctx.PrivateKey, jwtauth.LoginUser{
			UserId:     userId,
			RoleId:     0,
			RememberMe: false,
		}, ttl)
		if err != nil {
			response.Fail(w, r, "生成token失败")
			return
		}

		_ = accessSecret
		_ = userType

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

// Logout 登出（JWT 无状态，直接返回成功）
func Logout(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.Ok(w, r)
	}
}

// ========== 角色 ==========

// ListAllRoles 查询所有角色
func ListAllRoles(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var roles []Role
		db.Where("deleted = 0").Find(&roles)
		response.OkWithData(w, r, roles)
	}
}

// QueryRoleById 根据ID查询角色
func QueryRoleById(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var role Role
		if err := db.Where("id = ? AND deleted = 0", id).First(&role).Error; err != nil {
			response.Fail(w, r, "角色不存在")
			return
		}
		response.OkWithData(w, r, role)
	}
}

// SaveRole 新增角色
func SaveRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var role Role
		if err := httpx.Parse(r, &role); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&role).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": role.ID})
	}
}

// UpdateRole 修改角色
func UpdateRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var role Role
		if err := httpx.Parse(r, &role); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&Role{}).Where("id = ?", id).Updates(map[string]interface{}{
			"code": role.Code, "name": role.Name, "type": role.Type,
		})
		response.Ok(w, r)
	}
}

// DeleteRole 删除角色
func DeleteRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&Role{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// ========== 菜单 ==========

// MenuList 菜单列表（可按 parentId 过滤）
func MenuList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := db.Model(&Menu{}).Where("deleted = 0")
		if pid := r.URL.Query().Get("parentId"); pid != "" {
			query = query.Where("parent_id = ?", pid)
		}
		var list []Menu
		query.Order("priority ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// MenuByParent 根据父级查询菜单
func MenuByParent(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pid := pathvar.Vars(r)["pid"]
		var list []Menu
		db.Where("parent_id = ? AND deleted = 0", pid).Order("priority ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// MenuDetail 菜单详情
func MenuDetail(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var menu Menu
		if err := db.Where("id = ? AND deleted = 0", id).First(&menu).Error; err != nil {
			response.Fail(w, r, "菜单不存在")
			return
		}
		response.OkWithData(w, r, menu)
	}
}

// MenuMine 我的菜单（简化：返回全部启用菜单）
func MenuMine(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Menu
		db.Where("deleted = 0").Order("priority ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// SaveMenu 新增菜单
func SaveMenu(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var menu Menu
		if err := httpx.Parse(r, &menu); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&menu).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": menu.ID})
	}
}

// UpdateMenu 修改菜单
func UpdateMenu(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var menu Menu
		if err := httpx.Parse(r, &menu); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&Menu{}).Where("id = ?", id).Updates(map[string]interface{}{
			"parent_id": menu.ParentID, "label": menu.Label, "path": menu.Path,
			"icon": menu.Icon, "priority": menu.Priority,
		})
		response.Ok(w, r)
	}
}

// DeleteMenu 删除菜单
func DeleteMenu(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&Menu{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// AssignMenusToRole 给角色分配菜单
func AssignMenusToRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId, _ := strconv.ParseInt(pathvar.Vars(r)["roleId"], 10, 64)
		var req struct {
			MenuIds []int64 `json:"menuIds"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Exec("DELETE FROM role_menu WHERE role_id = ?", roleId)
		for _, menuId := range req.MenuIds {
			db.Exec("INSERT INTO role_menu (role_id, menu_id) VALUES (?, ?)", roleId, menuId)
		}
		response.Ok(w, r)
	}
}

// RemoveMenusFromRole 移除角色菜单
func RemoveMenusFromRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId, _ := strconv.ParseInt(pathvar.Vars(r)["roleId"], 10, 64)
		db.Exec("DELETE FROM role_menu WHERE role_id = ?", roleId)
		response.Ok(w, r)
	}
}

// ========== 权限 ==========

// PrivilegeList 权限列表（可按 menuId 过滤）
func PrivilegeList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := db.Model(&Privilege{}).Where("deleted = 0")
		if menuId := r.URL.Query().Get("menuId"); menuId != "" {
			query = query.Where("menu_id = ?", menuId)
		}
		var list []Privilege
		query.Find(&list)
		response.OkWithData(w, r, list)
	}
}

// PrivilegeOptions 某菜单下的权限选项
func PrivilegeOptions(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		menuId := pathvar.Vars(r)["menuId"]
		var list []Privilege
		db.Where("menu_id = ? AND deleted = 0", menuId).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// RolePrivilegesByMenu 角色在某菜单下已分配的权限
func RolePrivilegesByMenu(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId := pathvar.Vars(r)["roleId"]
		menuId := pathvar.Vars(r)["menuId"]
		var list []Privilege
		db.Table("privilege p").
			Joins("JOIN role_privilege rp ON rp.privilege_id = p.id").
			Where("rp.role_id = ? AND p.menu_id = ? AND p.deleted = 0", roleId, menuId).
			Find(&list)
		response.OkWithData(w, r, list)
	}
}

// SavePrivilege 新增权限
func SavePrivilege(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p Privilege
		if err := httpx.Parse(r, &p); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&p).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": p.ID})
	}
}

// UpdatePrivilege 修改权限
func UpdatePrivilege(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var p Privilege
		if err := httpx.Parse(r, &p); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&Privilege{}).Where("id = ?", id).Updates(map[string]interface{}{
			"menu_id": p.MenuID, "intro": p.Intro, "method": p.Method, "uri": p.URI, "internal": p.Internal,
		})
		response.Ok(w, r)
	}
}

// DeletePrivilege 删除权限
func DeletePrivilege(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&Privilege{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// AssignPrivilegesToRole 给角色分配权限
func AssignPrivilegesToRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId, _ := strconv.ParseInt(pathvar.Vars(r)["roleId"], 10, 64)
		var req struct {
			PrivilegeIds []int64 `json:"privilegeIds"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Exec("DELETE FROM role_privilege WHERE role_id = ?", roleId)
		for _, pid := range req.PrivilegeIds {
			db.Exec("INSERT INTO role_privilege (role_id, privilege_id) VALUES (?, ?)", roleId, pid)
		}
		response.Ok(w, r)
	}
}

// RemovePrivilegesFromRole 移除角色权限
func RemovePrivilegesFromRole(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleId, _ := strconv.ParseInt(pathvar.Vars(r)["roleId"], 10, 64)
		db.Exec("DELETE FROM role_privilege WHERE role_id = ?", roleId)
		response.Ok(w, r)
	}
}

// Jwks 暴露 RSA 公钥（Base64(x509 DER)），与 Java JwkController 一致
func Jwks(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b64, err := jwtauth.PublicKeyBase64(ctx.PublicKey)
		if err != nil {
			response.Fail(w, r, "获取公钥失败")
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(b64))
	}
}

// RefreshToken 刷新 token（简化：直接用当前登录用户重新签发）
func RefreshToken(ctx *svc.ServiceContext, accessExpire int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := ctxdata.GetUserId(r.Context())
		if userId == 0 {
			response.Fail(w, r, "登录超时")
			return
		}
		ttl := time.Duration(accessExpire) * time.Second
		if ttl <= 0 {
			ttl = 30 * 24 * time.Hour
		}
		token, err := jwtauth.CreateToken(ctx.PrivateKey, jwtauth.LoginUser{UserId: userId}, ttl)
		if err != nil {
			response.Fail(w, r, "刷新失败")
			return
		}
		response.OkWithData(w, r, map[string]string{"token": token})
	}
}
