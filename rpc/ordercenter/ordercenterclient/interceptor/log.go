package interceptor

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

func unaryLog() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		logx.WithContext(ctx).Infof("rpc client unary method=%s cost=%s err=%v", method, time.Since(start), err)
		return err
	}
}

func streamLog() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		start := time.Now()
		cs, err := streamer(ctx, desc, cc, method, opts...)
		logx.WithContext(ctx).Infof(
			"rpc client stream method=%s client_stream=%v server_stream=%v cost=%s err=%v",
			method, desc.ClientStreams, desc.ServerStreams, time.Since(start), err,
		)
		return cs, err
	}
}
