package interceptor

import "context"

type metaCtxKey struct{}

// WithCallMeta binds per-request metadata into context.
// Per-request values override default client metadata during interception.
func WithCallMeta(ctx context.Context, meta Meta) context.Context {
	return context.WithValue(ctx, metaCtxKey{}, meta)
}

func fromContext(ctx context.Context) Meta {
	val := ctx.Value(metaCtxKey{})
	if val == nil {
		return Meta{}
	}

	meta, ok := val.(Meta)
	if !ok {
		return Meta{}
	}

	return meta
}

func mergeMeta(base, override Meta) Meta {
	out := base
	if override.JwtToken != "" {
		out.JwtToken = override.JwtToken
	}
	if override.UserId > 0 {
		out.UserId = override.UserId
	}
	return out
}
