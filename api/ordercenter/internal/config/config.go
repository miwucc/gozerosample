// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

// Config 服务配置
// ✅ go-zero 规范：
//   - DataSource：MySQL 连接字符串
//   - Cache：go-zero 标准缓存配置（cache.CacheConf），支持单节点和集群
//     单节点：Cache: [{Host: "127.0.0.1:6379"}]
//     集群：  Cache: [{Host: "127.0.0.1:6379", Weight: 100}, {Host: "127.0.0.1:6380", Weight: 100}]
type Config struct {
	rest.RestConf
	// DB 使用 go-zero 官方 SqlConf，支持主从与副本策略（Replicas/Policy）。
	DB sqlx.SqlConf
	// Auth 用于 JWT 认证配置（共享密钥方案）。
	Auth AuthConf
	// Upload 配置文件上传保存目录与限制。
	Upload UploadConf
	// Cache 是 go-zero 标准缓存配置，直接传给 model.NewOrderModel
	// 内部封装了 Redis 连接、SingleFlight、空值占位符、随机TTL 等所有能力
	Cache cache.CacheConf
	// Spec11 为 MQ 教学示例配置。
	Spec11 Spec11Conf
}

// AuthConf JWT 认证配置
type AuthConf struct {
	AccessSecret string
}

// UploadConf 文件上传配置
type UploadConf struct {
	Dir       string
	MaxSizeMB int64 `json:",default=10"`
}

// Spec11Conf MQ 教学示例配置。
type Spec11Conf struct {
	Enabled bool `json:",default=true"`
	Kafka   Spec11KafkaConf
	Dq      Spec11DqConf
	State   Spec11StateConf
}

// Spec11KafkaConf Kafka 教学配置。
type Spec11KafkaConf struct {
	Brokers  []string
	Topic    string
	DlqTopic string
	MaxRetry int64 `json:",default=3"`
}

// Spec11DqConf Beanstalkd 任务队列配置。
type Spec11DqConf struct {
	Endpoint          string
	DelayTube         string
	RetryDelaySeconds int64 `json:",default=3"`
}

// Spec11StateConf 状态存储配置。
type Spec11StateConf struct {
	Redis redis.RedisConf
}
