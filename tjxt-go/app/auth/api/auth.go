package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/auth/api/internal/config"
	"tjxt/app/auth/api/internal/handler"
	"tjxt/app/auth/api/internal/svc"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/auth/api/etc/auth.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},
		// ===== 账户 =====
		{Method: http.MethodPost, Path: "/login", Handler: handler.Login(ctx, c.Auth.AccessSecret, c.Auth.AccessExpire)},
		{Method: http.MethodPost, Path: "/accounts/login", Handler: handler.Login(ctx, c.Auth.AccessSecret, c.Auth.AccessExpire)},
		{Method: http.MethodPost, Path: "/accounts/logout", Handler: handler.Logout(ctx.DB)},
		{Method: http.MethodGet, Path: "/accounts/refresh", Handler: handler.RefreshToken(ctx, c.Auth.AccessExpire)},
		{Method: http.MethodGet, Path: "/jwks", Handler: handler.Jwks(ctx)},
		// ===== 角色 =====
		{Method: http.MethodGet, Path: "/roles/list", Handler: handler.ListAllRoles(ctx.DB)},
		{Method: http.MethodGet, Path: "/roles", Handler: handler.ListAllRoles(ctx.DB)},
		{Method: http.MethodPost, Path: "/roles", Handler: handler.SaveRole(ctx.DB)},
		{Method: http.MethodGet, Path: "/roles/:id", Handler: handler.QueryRoleById(ctx.DB)},
		{Method: http.MethodPut, Path: "/roles/:id", Handler: handler.UpdateRole(ctx.DB)},
		{Method: http.MethodDelete, Path: "/roles/:id", Handler: handler.DeleteRole(ctx.DB)},
		// ===== 菜单 =====
		{Method: http.MethodGet, Path: "/menus", Handler: handler.MenuList(ctx.DB)},
		{Method: http.MethodGet, Path: "/menus/me", Handler: handler.MenuMine(ctx.DB)},
		{Method: http.MethodGet, Path: "/menus/parent/:pid", Handler: handler.MenuByParent(ctx.DB)},
		{Method: http.MethodPost, Path: "/menus", Handler: handler.SaveMenu(ctx.DB)},
		{Method: http.MethodPost, Path: "/menus/role/:roleId", Handler: handler.AssignMenusToRole(ctx.DB)},
		{Method: http.MethodDelete, Path: "/menus/role/:roleId", Handler: handler.RemoveMenusFromRole(ctx.DB)},
		{Method: http.MethodGet, Path: "/menus/:id", Handler: handler.MenuDetail(ctx.DB)},
		{Method: http.MethodPut, Path: "/menus/:id", Handler: handler.UpdateMenu(ctx.DB)},
		{Method: http.MethodDelete, Path: "/menus/:id", Handler: handler.DeleteMenu(ctx.DB)},
		// ===== 权限 =====
		{Method: http.MethodGet, Path: "/privileges", Handler: handler.PrivilegeList(ctx.DB)},
		{Method: http.MethodGet, Path: "/privileges/options/:menuId", Handler: handler.PrivilegeOptions(ctx.DB)},
		{Method: http.MethodGet, Path: "/privileges/roles/:roleId/:menuId", Handler: handler.RolePrivilegesByMenu(ctx.DB)},
		{Method: http.MethodPost, Path: "/privileges", Handler: handler.SavePrivilege(ctx.DB)},
		{Method: http.MethodPost, Path: "/privileges/role/:roleId", Handler: handler.AssignPrivilegesToRole(ctx.DB)},
		{Method: http.MethodDelete, Path: "/privileges/role/:roleId", Handler: handler.RemovePrivilegesFromRole(ctx.DB)},
		{Method: http.MethodPut, Path: "/privileges/:id", Handler: handler.UpdatePrivilege(ctx.DB)},
		{Method: http.MethodDelete, Path: "/privileges/:id", Handler: handler.DeletePrivilege(ctx.DB)},
	})

	fmt.Printf("auth API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/auth"},
		})
	}

	server.Start()
}
