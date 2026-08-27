package server

import (
	"tjxt/app/aigc/rpc/internal/logic"
	"tjxt/app/aigc/rpc/internal/svc"
	pb "tjxt/rpc/aigc"
)

type AigcServiceServer struct {
	svcCtx *svc.ServiceContext
}

func NewAigcServiceServer(svcCtx *svc.ServiceContext) *AigcServiceServer {
	return &AigcServiceServer{svcCtx: svcCtx}
}

// RegisterServer 注册AIGC RPC服务
func (s *AigcServiceServer) RegisterServer() *logic.AigcServiceServer {
	return logic.NewAigcServiceServer(s.svcCtx)
}

// 确保pb被使用
var _ = pb.UnimplementedAigcServiceServer{}
