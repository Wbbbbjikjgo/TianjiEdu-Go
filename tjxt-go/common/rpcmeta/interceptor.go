// Package rpcmeta 通过 gRPC metadata 透传用户与请求标识（对应 Java FeignRelayUserInterceptor）。
// 服务A 收到请求，ctx 里有 userId=123
//
//	↓ 服务A 调用 服务B（gRPC）
//	↓ 如果什么都不做，服务B 的 ctx 里没有 userId，丢失了
//	↓ 这段代码负责：调用前把 userId 塞进 metadata → 服务B 收到后还原到 ctx
package rpcmeta

import (
	"context"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	UserHeader      = "user-info"
	RequestIDHeader = "request-id"
)

func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, "userId", id)
}

func UserID(ctx context.Context) int64 {
	switch v := ctx.Value("userId").(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	}
	return 0
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, "requestId", id)
}

func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value("requestId").(string); ok {
		return v
	}
	return ""
}

func attach(ctx context.Context) context.Context {
	pairs := make([]string, 0, 4)
	if id := UserID(ctx); id > 0 {
		pairs = append(pairs, UserHeader, strconv.FormatInt(id, 10))
	}
	if rid := RequestID(ctx); rid != "" {
		pairs = append(pairs, RequestIDHeader, rid)
	}
	if len(pairs) == 0 {
		return ctx
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	for i := 0; i+1 < len(pairs); i += 2 {
		md.Set(pairs[i], pairs[i+1])
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func extract(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	if vals := md.Get(UserHeader); len(vals) > 0 {
		if id, err := strconv.ParseInt(vals[0], 10, 64); err == nil && id > 0 {
			ctx = WithUserID(ctx, id)
		}
	}
	if vals := md.Get(RequestIDHeader); len(vals) > 0 {
		ctx = WithRequestID(ctx, vals[0])
	}
	return ctx
}

// UnaryClientInterceptor 把 context 中的 userId/requestId 写入 gRPC metadata
func UnaryClientInterceptor(ctx context.Context, method string, req, reply any,
	cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	return invoker(attach(ctx), method, req, reply, cc, opts...)
}

// UnaryServerInterceptor 从 gRPC metadata 还原 userId/requestId 到 context
func UnaryServerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler) (any, error) {
	return handler(extract(ctx), req)
}

// StreamClientInterceptor 流式透传
func StreamClientInterceptor(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn,
	method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	return streamer(attach(ctx), desc, cc, method, opts...)
}

// StreamServerInterceptor 流式还原
func StreamServerInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo,
	handler grpc.StreamHandler) error {
	return handler(srv, &wrappedStream{ServerStream: ss, ctx: extract(ss.Context())})
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context { return w.ctx }
