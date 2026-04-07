package ordercenterclient

import (
	"context"

	clientinterceptor "gozerosample/rpc/ordercenter/ordercenterclient/interceptor"

	"github.com/zeromicro/go-zero/zrpc"
)

// Meta is alias of the shared ordercenter client metadata type.
type Meta = clientinterceptor.Meta

// WithCallMeta adds per-call metadata to context.
func WithCallMeta(ctx context.Context, meta Meta) context.Context {
	return clientinterceptor.WithCallMeta(ctx, meta)
}

// MustNew creates ordercenter rpc client with built-in client interceptors.
// Callers only pass rpc conf + default metadata, interceptor wiring is hidden.
func MustNew(conf zrpc.RpcClientConf, defaultMeta Meta) OrderCenter {
	cli := zrpc.MustNewClient(
		conf,
		zrpc.WithUnaryClientInterceptor(clientinterceptor.Unary(defaultMeta)),
		zrpc.WithStreamClientInterceptor(clientinterceptor.Stream(defaultMeta)),
	)
	return NewOrderCenter(cli)
}
