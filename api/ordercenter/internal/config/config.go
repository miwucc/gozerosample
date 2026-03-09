// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	DataSource string
	// Redis 配置（必须嵌入 redis.RedisConf）
	Redis redis.RedisConf
	// Cache 缓存配置
	Cache CacheConfig
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Order DomainCacheConfig `json:",optional"` // 订单业务域缓存配置
	//User      DomainCacheConfig `json:",optional"` // 用户业务域缓存配置（预留）
	//Inventory DomainCacheConfig `json:",optional"` // 库存业务域缓存配置（预留）
}

// DomainCacheConfig 单个业务域缓存配置
type DomainCacheConfig struct {
	KeyPrefix string // 该业务域的缓存key前缀，必须配置
}
