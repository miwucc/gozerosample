package interceptor

import (
	"context"
	"reflect"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestUnary_DefaultMeta(t *testing.T) {
	defaultMeta := Meta{
		JwtToken: "default-token",
		UserId:   1001,
	}

	interceptor := Unary(defaultMeta)
	err := interceptor(context.Background(), "/ordercenter.OrderCenter/Ping", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("metadata not found")
			}
			if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer default-token" {
				t.Fatalf("unexpected authorization: %v", got)
			}
			if got := md.Get("x-user-id"); len(got) == 0 || got[0] != "1001" {
				t.Fatalf("unexpected x-user-id: %v", got)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestUnary_ContextMetaOverride(t *testing.T) {
	defaultMeta := Meta{
		JwtToken: "default-token",
		UserId:   1001,
	}
	ctx := WithCallMeta(context.Background(), Meta{
		JwtToken: "request-token",
		UserId:   2002,
	})

	interceptor := Unary(defaultMeta)
	err := interceptor(ctx, "/ordercenter.OrderCenter/Ping", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				t.Fatal("metadata not found")
			}
			if got := md.Get("authorization"); len(got) == 0 || got[0] != "Bearer request-token" {
				t.Fatalf("unexpected authorization: %v", got)
			}
			if got := md.Get("x-user-id"); len(got) == 0 || got[0] != "2002" {
				t.Fatalf("unexpected x-user-id: %v", got)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
}

func TestChainUnary_Order(t *testing.T) {
	var calls []string
	i1 := func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		calls = append(calls, "i1-before")
		err := invoker(ctx, method, req, reply, cc, opts...)
		calls = append(calls, "i1-after")
		return err
	}
	i2 := func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		calls = append(calls, "i2-before")
		err := invoker(ctx, method, req, reply, cc, opts...)
		calls = append(calls, "i2-after")
		return err
	}

	chain := chainUnary(i1, i2)
	err := chain(context.Background(), "/ordercenter.OrderCenter/Ping", nil, nil, nil,
		func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
			calls = append(calls, "invoker")
			return nil
		},
	)
	if err != nil {
		t.Fatalf("chain returned error: %v", err)
	}

	want := []string{"i1-before", "i2-before", "invoker", "i2-after", "i1-after"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("unexpected order, got=%v want=%v", calls, want)
	}
}
