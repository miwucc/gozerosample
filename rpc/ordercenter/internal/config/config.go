package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	InstanceName string `json:",optional"`
	DataSource   string
	Cache        cache.CacheConf
	RpcAuth      AuthConf
}

// AuthConf defines auth rules for RPC metadata validation.
type AuthConf struct {
	// AccessSecret enables JWT verification (HS256) on authorization bearer token.
	AccessSecret string
	// JwtToken is optional static fallback token for demo/debug cases.
	JwtToken string `json:",optional"`
	// UserId optionally pins expected userId.
	UserId int64 `json:",optional"`
}
