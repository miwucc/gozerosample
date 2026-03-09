package cache

import (
	"context"
	"time"

	"gozerosample/common/cache/metrics"
)

// Cache 统一缓存接口，定义了所有缓存操作的标准方法
// 支持单个/批量操作、数据加载器、模式匹配失效等高级功能
type Cache interface {
	// Get 从缓存中获取单个值
	// key: 缓存键
	// val: 接收结果的指针（会自动反序列化）
	// 返回: 如果键不存在返回 ErrNotFound
	Get(ctx context.Context, key string, val interface{}) error

	// Set 设置单个缓存值
	// key: 缓存键
	// val: 要缓存的值（会自动序列化）
	// ttl: 过期时间，0 表示永不过期
	Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error

	// Del 删除一个或多个缓存键
	// keys: 要删除的键列表
	Del(ctx context.Context, keys ...string) error

	// Exists 检查键是否存在
	// key: 要检查的键
	// 返回: true 表示存在，false 表示不存在
	Exists(ctx context.Context, key string) (bool, error)

	// MGet 批量获取多个缓存值
	// keys: 缓存键列表
	// val: 接收结果的指针（必须是切片类型）
	MGet(ctx context.Context, keys []string, val interface{}) error

	// MSet 批量设置多个缓存值
	// kvs: 键值对映射
	// ttl: 统一的过期时间
	MSet(ctx context.Context, kvs map[string]interface{}, ttl time.Duration) error

	// GetWithLoader 带数据加载器的获取方法（防缓存击穿）
	// 如果缓存未命中，会调用 loader 函数加载数据并自动回填缓存
	// key: 缓存键
	// val: 接收结果的指针
	// loader: 数据加载函数（缓存未命中时调用）
	GetWithLoader(ctx context.Context, key string, val interface{}, loader LoaderFunc, ttl time.Duration) error

	// Invalidate 根据模式匹配失效缓存
	// pattern: 匹配模式（如 "order:*"）
	// 注意: 此操作在大数据量时性能较差，谨慎使用
	Invalidate(ctx context.Context, pattern string) error

	// GetMetrics 获取缓存监控指标
	GetMetrics() *metrics.CacheMetrics
}

// LoaderFunc 数据加载器函数类型
// 当缓存未命中时，会调用此函数从数据源（如数据库）加载数据
// 返回的数据会自动写入缓存
type LoaderFunc func(ctx context.Context) (interface{}, error)
