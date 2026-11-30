package logic

import (
	"context"

	"tjxt/app/search/rpc/internal/svc"
	pb "tjxt/rpc/search"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SearchServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedSearchServiceServer
}

func NewSearchServiceServer(svcCtx *svc.ServiceContext) *SearchServiceServer {
	return &SearchServiceServer{
		svcCtx: svcCtx,
	}
}

// QueryCoursesIdByName 根据课程名称查询课程ID列表
func (l *SearchServiceServer) QueryCoursesIdByName(ctx context.Context, in *pb.KeywordReq) (*pb.CourseIdListResp, error) {
	if in.Keyword == "" {
		return &pb.CourseIdListResp{Ids: []int64{}}, nil
	}

	var ids []int64
	err := l.svcCtx.DB.Table("tj_course.course").
		Where("name LIKE ? AND deleted = 0 AND status = 2", "%"+in.Keyword+"%").
		Pluck("id", &ids).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "搜索课程失败: "+err.Error())
	}

	if ids == nil {
		ids = []int64{}
	}
	return &pb.CourseIdListResp{Ids: ids}, nil
}
