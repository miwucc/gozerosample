package interceptor

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	authorizationKey = "authorization"
	userIDKey        = "x-user-id"
)

func unaryMetadata(defaultMeta Meta) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = withMeta(ctx, mergeMeta(defaultMeta, fromContext(ctx)))
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func streamMetadata(defaultMeta Meta) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		ctx = withMeta(ctx, mergeMeta(defaultMeta, fromContext(ctx)))
		return streamer(ctx, desc, cc, method, opts...)
	}
}

func withMeta(ctx context.Context, meta Meta) context.Context {
	var pairs []string
	if meta.JwtToken != "" {
		pairs = append(pairs, authorizationKey, fmt.Sprintf("Bearer %s", meta.JwtToken))
	}
	if meta.UserId > 0 {
		pairs = append(pairs, userIDKey, fmt.Sprintf("%d", meta.UserId))
	}
	if len(pairs) == 0 {
		return ctx
	}

	// Preserve existing outgoing metadata.
	return metadata.AppendToOutgoingContext(ctx, pairs...)
}
