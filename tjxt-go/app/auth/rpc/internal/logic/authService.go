package logic

import (
	"context"

	"tjxt/app/auth/rpc/internal/model"
	"tjxt/app/auth/rpc/internal/svc"
	pb "tjxt/rpc/auth"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedAuthServiceServer
}

func NewAuthServiceServer(svcCtx *svc.ServiceContext) *AuthServiceServer {
	return &AuthServiceServer{
		svcCtx: svcCtx,
	}
}

// QueryRoleById 根据ID查询角色（含权限列表）
func (l *AuthServiceServer) QueryRoleById(ctx context.Context, in *pb.RoleIdReq) (*pb.RoleResp, error) {
	var role model.Role
	if err := l.svcCtx.DB.Where("id = ? AND deleted = 0", in.Id).First(&role).Error; err != nil {
		return nil, status.Error(codes.NotFound, "角色不存在")
	}

	return &pb.RoleResp{
		Id:         role.ID,
		Name:       role.Name,
		Privileges: l.queryRolePrivileges(role.ID),
	}, nil
}

// ListAllRoles 查询所有角色
func (l *AuthServiceServer) ListAllRoles(ctx context.Context, in *pb.Empty) (*pb.RoleListResp, error) {
	var roles []model.Role
	if err := l.svcCtx.DB.Where("deleted = 0").Find(&roles).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询角色失败: "+err.Error())
	}

	resp := &pb.RoleListResp{}
	for _, r := range roles {
		resp.Roles = append(resp.Roles, &pb.RoleResp{
			Id:         r.ID,
			Name:       r.Name,
			Privileges: l.queryRolePrivileges(r.ID),
		})
	}
	return resp, nil
}

// queryRolePrivileges 查询角色拥有的权限（返回权限URI）
func (l *AuthServiceServer) queryRolePrivileges(roleId int64) []string {
	var privileges []model.Privilege
	l.svcCtx.DB.Table("privilege").
		Select("privilege.id, privilege.uri, privilege.intro").
		Joins("JOIN role_privilege rp ON rp.privilege_id = privilege.id").
		Where("rp.role_id = ? AND privilege.deleted = 0", roleId).
		Find(&privileges)

	result := make([]string, 0, len(privileges))
	for _, p := range privileges {
		result = append(result, p.URI)
	}
	return result
}
