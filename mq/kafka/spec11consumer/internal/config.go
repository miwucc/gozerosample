package internal

import (
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Config 是 Kafka consumer 的运行配置。
// Main: 主消费主题；Dlq: 死信主题；State: 状态 Redis；Retry: 最大重试次数。
type Config struct {
	Main  kq.KqConf
	Dlq   kq.KqConf
	State redis.RedisConf
	Retry RetryConf
}

// RetryConf 定义失败重试上限。
type RetryConf struct {
	MaxRetry int64 `json:",default=3"`
}
