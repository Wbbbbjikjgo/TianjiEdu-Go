package logic

import (
	"context"

	"tjxt/app/remark/rpc/internal/model"
	"tjxt/app/remark/rpc/internal/svc"
	pb "tjxt/rpc/remark"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RemarkServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedRemarkServiceServer
}

func NewRemarkServiceServer(svcCtx *svc.ServiceContext) *RemarkServiceServer {
	return &RemarkServiceServer{
		svcCtx: svcCtx,
	}
}

// IsBizLiked 查询用户已点赞的业务ID集合
func (l *RemarkServiceServer) IsBizLiked(ctx context.Context, in *pb.BizIdsReq) (*pb.LikedSetResp, error) {
	var records []model.LikedRecord
	err := l.svcCtx.DB.Where("user_id = ? AND biz_id IN ?", in.UserId, in.BizIds).
		Find(&records).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "查询点赞记录失败: "+err.Error())
	}

	liked := make([]int64, 0, len(records))
	for _, r := range records {
		liked = append(liked, r.BizID)
	}
	return &pb.LikedSetResp{LikedBizIds: liked}, nil
}
