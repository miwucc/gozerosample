package interceptor

// Meta defines RPC metadata used by ordercenter client interceptors.
type Meta struct {
	JwtToken string
	UserId   int64
}
