package logic

import (
	"context"

	"tjxt/app/user/rpc/internal/svc"
	"tjxt/app/user/rpc/internal/model"
	pb "tjxt/rpc/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedUserServiceServer
}

func NewUserServiceServer(svcCtx *svc.ServiceContext) *UserServiceServer {
	return &UserServiceServer{
		svcCtx: svcCtx,
	}
}

// ExchangeUserIdWithPhone 通过手机号换取用户ID
func (l *UserServiceServer) ExchangeUserIdWithPhone(ctx context.Context, in *pb.PhoneReq) (*pb.UserIdResp, error) {
	var user model.User
	err := l.svcCtx.DB.Where("cell_phone = ?", in.Phone).First(&user).Error
	if err != nil {
		return &pb.UserIdResp{UserId: 0}, nil
	}
	return &pb.UserIdResp{UserId: user.ID}, nil
}

// QueryUserDetail 查询用户详情（登录用）
func (l *UserServiceServer) QueryUserDetail(ctx context.Context, in *pb.LoginReq) (*pb.LoginUserResp, error) {
	var user model.User
	err := l.svcCtx.DB.Where("cell_phone = ? AND password = ?", in.CellPhone, in.Password).First(&user).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "用户不存在或密码错误")
	}

	resp := &pb.LoginUserResp{
		UserId:   user.ID,
		Username: user.Username,
		Type:     int32(user.Type),
		Status:   int32(user.Status),
	}

	// 查询用户详情
	var detail model.UserDetail
	if err := l.svcCtx.DB.Where("id = ?", user.ID).First(&detail).Error; err == nil {
		resp.Name = detail.Name
		resp.Icon = detail.Icon
	}

	return resp, nil
}

// QueryUserType 查询用户类型
func (l *UserServiceServer) QueryUserType(ctx context.Context, in *pb.UserIdReq) (*pb.UserTypeResp, error) {
	var user model.User
	err := l.svcCtx.DB.Select("type").Where("id = ?", in.Id).First(&user).Error
	if err != nil {
		return &pb.UserTypeResp{Type: 0}, nil
	}
	return &pb.UserTypeResp{Type: int32(user.Type)}, nil
}

// QueryUserByIds 批量查询用户信息
func (l *UserServiceServer) QueryUserByIds(ctx context.Context, in *pb.UserIdsReq) (*pb.UserListResp, error) {
	var users []model.User
	err := l.svcCtx.DB.Where("id IN ?", in.Ids).Find(&users).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "查询失败: " + err.Error())
	}

	resp := &pb.UserListResp{}
	for _, u := range users {
		resp.Users = append(resp.Users, &pb.UserResp{
			Id:       u.ID,
			Username: u.Username,
			CellPhone: u.CellPhone,
			Status:   int32(u.Status),
			Type:     int32(u.Type),
		})
	}
	return resp, nil
}

// QueryUserById 查询单个用户信息
func (l *UserServiceServer) QueryUserById(ctx context.Context, in *pb.UserIdReq) (*pb.UserResp, error) {
	var user model.User
	err := l.svcCtx.DB.Where("id = ?", in.Id).First(&user).Error
	if err != nil {
		return nil, status.Error(codes.NotFound, "用户不存在")
	}
	return &pb.UserResp{
		Id:        user.ID,
		Username:  user.Username,
		CellPhone: user.CellPhone,
		Status:    int32(user.Status),
		Type:      int32(user.Type),
	}, nil
}

// QueryTeacherDetail 查询教师详情
func (l *UserServiceServer) QueryTeacherDetail(ctx context.Context, in *pb.UserIdReq) (*pb.TeacherResp, error) {
	var detail model.UserDetail
	err := l.svcCtx.DB.Where("id = ? AND type = 3", in.Id).First(&detail).Error
	if err != nil {
		return nil, status.Error(codes.NotFound, "教师不存在")
	}
	return &pb.TeacherResp{
		Id:     detail.ID,
		Name:   detail.Name,
		Icon:   detail.Icon,
		Intro:  detail.Intro,
		Job:    detail.Job,
		UserId: detail.ID,
	}, nil
}

// QueryTeachersByIds 批量查询教师信息
func (l *UserServiceServer) QueryTeachersByIds(ctx context.Context, in *pb.UserIdsReq) (*pb.TeacherListResp, error) {
	var details []model.UserDetail
	err := l.svcCtx.DB.Where("id IN ? AND type = 3", in.Ids).Find(&details).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "查询失败: " + err.Error())
	}

	resp := &pb.TeacherListResp{}
	for _, d := range details {
		resp.Teachers = append(resp.Teachers, &pb.TeacherResp{
			Id:     d.ID,
			Name:   d.Name,
			Icon:   d.Icon,
			Intro:  d.Intro,
			Job:    d.Job,
			UserId: d.ID,
		})
	}
	return resp, nil
}
