package interceptor

import (
	"context"

	"google.golang.org/grpc"
)

// Unary builds the client unary interceptor chain.
// Execution order: metadata -> log -> grpc invoker.
func Unary(defaultMeta Meta) grpc.UnaryClientInterceptor {
	return chainUnary(
		unaryMetadata(defaultMeta),
		unaryLog(),
	)
}

// Stream builds the client stream interceptor chain.
// Execution order: metadata -> log -> grpc streamer.
func Stream(defaultMeta Meta) grpc.StreamClientInterceptor {
	return chainStream(
		streamMetadata(defaultMeta),
		streamLog(),
	)
}

func chainUnary(interceptors ...grpc.UnaryClientInterceptor) grpc.UnaryClientInterceptor {
	switch len(interceptors) {
	case 0:
		return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
	case 1:
		return interceptors[0]
	default:
		return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			next := invoker
			for i := len(interceptors) - 1; i >= 0; i-- {
				cur := interceptors[i]
				prevNext := next
				next = func(currentCtx context.Context, currentMethod string, currentReq, currentReply any, currentCC *grpc.ClientConn, currentOpts ...grpc.CallOption) error {
					return cur(currentCtx, currentMethod, currentReq, currentReply, currentCC, prevNext, currentOpts...)
				}
			}
			return next(ctx, method, req, reply, cc, opts...)
		}
	}
}

func chainStream(interceptors ...grpc.StreamClientInterceptor) grpc.StreamClientInterceptor {
	switch len(interceptors) {
	case 0:
		return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
			return streamer(ctx, desc, cc, method, opts...)
		}
	case 1:
		return interceptors[0]
	default:
		return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
			next := streamer
			for i := len(interceptors) - 1; i >= 0; i-- {
				cur := interceptors[i]
				prevNext := next
				next = func(currentCtx context.Context, currentDesc *grpc.StreamDesc, currentCC *grpc.ClientConn, currentMethod string, currentOpts ...grpc.CallOption) (grpc.ClientStream, error) {
					return cur(currentCtx, currentDesc, currentCC, currentMethod, prevNext, currentOpts...)
				}
			}
			return next(ctx, desc, cc, method, opts...)
		}
	}
}
