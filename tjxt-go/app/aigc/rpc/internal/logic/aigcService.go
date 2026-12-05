package logic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"tjxt/app/aigc/rpc/internal/svc"
	pb "tjxt/rpc/aigc"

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
	return &AigcServiceServer{svcCtx: svcCtx}
}

// apiChatReq 与 aigc-api 的 /a2a/orchestrate 请求体对齐。
type apiChatReq struct {
	Question       string `json:"question"`
	ConversationID string `json:"conversationId,omitempty"`
}

// apiChatResp 与 aigc-api 的 Chat（主 Agent 编排）响应体对齐。
type apiChatResp struct {
	Answer         string `json:"answer"`
	ConversationID string `json:"conversationId"`
	Agent          string `json:"agent"`
	Intent         string `json:"intent"`
	NeedConfirm    bool   `json:"needConfirm,omitempty"`
}

// ChatText AI对话（非流式）。
// 注意：这里不再自己 new 一个 ChatModel/Agent，而是直接调用 aigc-api 定义的
// 对话编排入口（与前端 /chat、/a2a/orchestrate 完全同一条链路）。
func (l *AigcServiceServer) ChatText(ctx context.Context, in *pb.ChatReq) (*pb.ChatResp, error) {
	conversationID := in.ConversationId
	if conversationID == "" {
		conversationID = uuid.New().String()
	}
	resp, err := l.postChat(ctx, in.Question, conversationID, in.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "AI对话失败: "+err.Error())
	}
	if resp.ConversationID == "" {
		resp.ConversationID = conversationID
	}
	return &pb.ChatResp{
		Answer:         resp.Answer,
		ConversationId: resp.ConversationID,
	}, nil
}

// ChatStream AI对话（流式）。直接代理 aigc-api 的 SSE（/a2a/orchestrate/stream），
// 逐条把 content 事件转成 gRPC 流，保证与 API 前端看到的是同一个主 Agent 输出。
func (l *AigcServiceServer) ChatStream(in *pb.ChatReq, stream grpc.ServerStreamingServer[pb.ChatResp]) error {
	ctx := stream.Context()
	conversationID := in.ConversationId
	if conversationID == "" {
		conversationID = uuid.New().String()
	}

	body, _ := json.Marshal(apiChatReq{Question: in.Question, ConversationID: conversationID})
	url := strings.TrimRight(l.svcCtx.ApiBaseURL, "/") + "/a2a/orchestrate/stream"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	l.setHeaders(req, in.UserId)
	req.Header.Set("Accept", "text/event-stream")

	client := l.svcCtx.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 0}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("调用 aigc-api 流式接口失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("aigc-api 流式接口 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		payload, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "[DONE]" {
			break
		}
		var ev struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "session":
			var sess struct {
				ConversationID string `json:"conversationId"`
			}
			if json.Unmarshal(ev.Data, &sess) == nil && sess.ConversationID != "" {
				conversationID = sess.ConversationID
			}
		case "content":
			var chunk string
			if json.Unmarshal(ev.Data, &chunk) == nil && chunk != "" {
				if err := stream.Send(&pb.ChatResp{Answer: chunk, ConversationId: conversationID}); err != nil {
					return err
				}
			}
		case "error":
			var e struct {
				Message string `json:"message"`
			}
			_ = json.Unmarshal(ev.Data, &e)
			if e.Message != "" {
				_ = stream.Send(&pb.ChatResp{Answer: "\n[错误] " + e.Message, ConversationId: conversationID})
			}
		}
	}
	return scanner.Err()
}

// postChat 调用 aigc-api 的非流式对话编排入口。
func (l *AigcServiceServer) postChat(ctx context.Context, question, conversationID string, userID int64) (*apiChatResp, error) {
	body, _ := json.Marshal(apiChatReq{Question: question, ConversationID: conversationID})
	url := strings.TrimRight(l.svcCtx.ApiBaseURL, "/") + "/a2a/orchestrate"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	l.setHeaders(req, userID)

	client := l.svcCtx.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 120 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("aigc-api HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out apiChatResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("解析 aigc-api 响应失败: %w", err)
	}
	return &out, nil
}

func (l *AigcServiceServer) setHeaders(req *http.Request, userID int64) {
	req.Header.Set("Content-Type", "application/json")
	if userID > 0 {
		// 与网关一致：透传用户身份，API 的 UserInfo 中间件会写入 context。
		req.Header.Set("user-info", fmt.Sprintf("%d", userID))
	}
}
