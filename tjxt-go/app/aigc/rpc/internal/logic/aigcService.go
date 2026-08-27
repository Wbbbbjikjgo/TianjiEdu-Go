package logic

import (
	"context"
	"fmt"

	"tjxt/app/aigc/rpc/internal/svc"
	pb "tjxt/rpc/aigc"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AigcServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedAigcServiceServer
}

func NewAigcServiceServer(svcCtx *svc.ServiceContext) *AigcServiceServer {
	return &AigcServiceServer{
		svcCtx: svcCtx,
	}
}

// ChatText AI对话（非流式）
func (l *AigcServiceServer) ChatText(ctx context.Context, in *pb.ChatReq) (*pb.ChatResp, error) {
	conversationId := in.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	// 从Redis加载历史对话
	history, _ := l.svcCtx.RedisMem.GetMessages(ctx, conversationId)

	// 构建消息
	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(in.Question))

	// 调用ChatModel
	resp, err := l.svcCtx.ChatModel.Generate(ctx, messages)
	if err != nil {
		return nil, status.Error(codes.Internal, "AI对话失败: " + err.Error())
	}

	// 保存对话记录
	l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(in.Question))
	l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(resp.Content, nil))

	// 同时保存到MongoDB（持久化）
	l.saveToMongo(ctx, conversationId, in.Question, resp.Content)

	return &pb.ChatResp{
		Answer:         resp.Content,
		ConversationId: conversationId,
	}, nil
}

// ChatStream AI对话（流式）
func (l *AigcServiceServer) ChatStream(in *pb.ChatReq, stream grpc.ServerStreamingServer[pb.ChatResp]) error {
	ctx := stream.Context()
	conversationId := in.ConversationId
	if conversationId == "" {
		conversationId = uuid.New().String()
	}

	history, _ := l.svcCtx.RedisMem.GetMessages(ctx, conversationId)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(in.Question))

	// 流式调用
	chatStream, err := l.svcCtx.ChatModel.Stream(ctx, messages)
	if err != nil {
		return fmt.Errorf("AI流式对话失败: %w", err)
	}
	defer chatStream.Close()

	var fullAnswer string
	for {
		chunk, err := chatStream.Recv()
		if err != nil {
			break
		}
		fullAnswer += chunk.Content

		// 发送每个chunk
		if err := stream.Send(&pb.ChatResp{
			Answer:         chunk.Content,
			ConversationId: conversationId,
		}); err != nil {
			return err
		}
	}

	// 保存完整对话
	if fullAnswer != "" {
		l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.UserMessage(in.Question))
		l.svcCtx.RedisMem.AddMessage(ctx, conversationId, schema.AssistantMessage(fullAnswer, nil))
		l.saveToMongo(ctx, conversationId, in.Question, fullAnswer)
	}

	return nil
}

// saveToMongo 保存对话记录到MongoDB
func (l *AigcServiceServer) saveToMongo(ctx context.Context, conversationId, question, answer string) {
	collection := l.svcCtx.MongoDB.Collection("chat_record")
	filter := map[string]interface{}{"conversationId": conversationId}
	update := map[string]interface{}{
		"$push": map[string]interface{}{
			"messages": map[string]interface{}{
				"$each": []string{question, answer},
			},
		},
	}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 {
		// 创建新记录
		record := map[string]interface{}{
			"conversationId": conversationId,
			"messages":       []string{question, answer},
		}
		collection.InsertOne(ctx, record)
	}
}
