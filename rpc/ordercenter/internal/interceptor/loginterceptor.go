package interceptor

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

// UnaryLogInterceptor logs unary RPC method/cost/error.
func UnaryLogInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	logx.WithContext(ctx).Infof("rpc unary method=%s cost=%s err=%v", info.FullMethod, time.Since(start), err)
	return resp, err
}

// StreamLogInterceptor logs stream RPC method/cost/error.
func StreamLogInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, ss)
	logx.WithContext(ss.Context()).Infof(
		"rpc stream method=%s client_stream=%v server_stream=%v cost=%s err=%v",
		info.FullMethod, info.IsClientStream, info.IsServerStream, time.Since(start), err,
	)
	return err
}
