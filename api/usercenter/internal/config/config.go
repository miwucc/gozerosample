// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	DB             sqlx.SqlConf
	OrderCenterRpc zrpc.RpcClientConf
	Auth           AuthConf
	IdGen          IdGenConf
	Spec5          Spec5Conf
}

// AuthConf JWT 配置（共享密钥，HS256）。
type AuthConf struct {
	AccessSecret  string
	AccessExpire  int64
	RefreshSecret string
	RefreshExpire int64
}

// IdGenConf 分布式 ID 生成配置。
type IdGenConf struct {
	Etcd EtcdSnowflakeConf
}

// EtcdSnowflakeConf etcd 抢占 workerId + 本地雪花生成器配置。
type EtcdSnowflakeConf struct {
	Enabled       bool
	Endpoints     []string
	DialTimeoutMs int64
	LeaseTTL      int64
	Prefix        string
	WorkerIDBits  uint8
	SequenceBits  uint8
	EpochMs       int64
}

// Spec5Conf 演示接口配置。
type Spec5Conf struct {
	RateLimit Spec5RateLimitConf
}

// Spec5RateLimitConf 限流演示配置（Redis 跨进程限流）。
type Spec5RateLimitConf struct {
	Enabled bool `json:",default=true"`
	Debug   bool `json:",default=false"`
	Redis   redis.RedisConf
	Token   Spec5TokenLimitConf
	Period  Spec5PeriodLimitConf
}

// Spec5TokenLimitConf Redis 令牌桶限流配置。
type Spec5TokenLimitConf struct {
	Rate      int    `json:",default=5"`
	Burst     int    `json:",default=10"`
	KeyPrefix string `json:",default=spec5:rl:token:"`
}

// Spec5PeriodLimitConf Redis 固定窗口限流配置。
type Spec5PeriodLimitConf struct {
	PeriodSeconds int    `json:",default=10"`
	Quota         int    `json:",default=5"`
	KeyPrefix     string `json:",default=spec5:rl:period:"`
}
