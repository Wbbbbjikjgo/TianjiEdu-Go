package logic

import (
	"context"

	"tjxt/app/message/rpc/internal/svc"
	pb "tjxt/rpc/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type MessageServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedMessageServiceServer
}

func NewMessageServiceServer(svcCtx *svc.ServiceContext) *MessageServiceServer {
	return &MessageServiceServer{
		svcCtx: svcCtx,
	}
}

// SendSms 发送短信通知（对接阿里云SMS，此处保留接口，模拟发送）
func (l *MessageServiceServer) SendSms(ctx context.Context, in *pb.SmsReq) (*pb.SmsResp, error) {
	// TODO: 对接阿里云SMS SDK发送短信
	logx.Infof("[SMS] 发送短信: phone=%s, templateCode=%s, params=%s", in.Phone, in.TemplateCode, in.TemplateParam)
	return &pb.SmsResp{
		Success: true,
		Message: "短信发送成功（模拟）",
	}, nil
}

// SendSmsBatch 批量发送短信
func (l *MessageServiceServer) SendSmsBatch(ctx context.Context, in *pb.SmsBatchReq) (*pb.SmsBatchResp, error) {
	successCount := int32(0)
	for _, msg := range in.Messages {
		if _, err := l.SendSms(ctx, msg); err == nil {
			successCount++
		}
	}
	return &pb.SmsBatchResp{
		SuccessCount: successCount,
		FailCount:    int32(len(in.Messages)) - successCount,
	}, nil
}
