package cache

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"gozerosample/common/cache/metrics"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"golang.org/x/sync/singleflight"
)

// RedisCache Redis 缓存实现
type RedisCache struct {
	client     *redis.Redis           // go-zero 的 Redis 客户端
	serializer Serializer            // 序列化器
	opts       *Options              // 配置选项
	sf         singleflight.Group    // 防缓存击穿（同一时刻只有一个请求加载数据）
	metrics    *metrics.CacheMetrics // 监控指标
}

// NewRedisCache 创建 Redis 缓存实例
// client: go-zero 的 Redis 客户端
// options: 可选配置项
func NewRedisCache(client *redis.Redis, options ...Option) Cache {
	opts := DefaultOptions()
	for _, opt := range options {
		opt(opts)
	}

	// 初始化监控指标
	var m *metrics.CacheMetrics
	if opts.EnableMetrics {
		if opts.EnablePrometheus {
			// 启用 Prometheus 指标
			m = metrics.NewCacheMetrics(
				metrics.WithPrometheusMetrics(opts.MetricsNamespace, opts.MetricsSubsystem),
			)
		} else {
			// 仅启用内存指标
			m = metrics.NewCacheMetrics()
		}
	} else {
		// 不启用指标，创建一个空的指标实例（避免 nil 检查）
		m = metrics.NewCacheMetrics()
	}

	return &RedisCache{
		client:     client,
		serializer: NewJSONSerializer(),
		opts:       opts,
		metrics:    m,
	}
}

// Get 从缓存中获取单个值
func (rc *RedisCache) Get(ctx context.Context, key string, val interface{}) error {
	start := time.Now()
	defer func() {
		rc.metrics.RecordLatency(time.Since(start))
	}()

	// 获取原始数据
	data, err := rc.client.Get(key)
	if err != nil {
		if err == redis.Nil {
			rc.metrics.RecordMiss()
			return ErrNotFound
		}
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("redis get error, key: %s, err: %v", key, err)
		return err
	}

	// 检查是否为空字符串（Redis 返回空值的情况）
	if data == "" {
		rc.metrics.RecordMiss()
		return ErrNotFound
	}

	// 反序列化
	if err := rc.serializer.Unmarshal([]byte(data), val); err != nil {
		// 如果是空值标记，返回 ErrNotFound
		if err == ErrNullValue {
			rc.metrics.RecordMiss()
			return ErrNotFound
		}
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("unmarshal error, key: %s, err: %v", key, err)
		return err
	}

	rc.metrics.RecordHit()
	return nil
}

// Set 设置单个缓存值
func (rc *RedisCache) Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error {
	start := time.Now()
	defer func() {
		rc.metrics.RecordLatency(time.Since(start))
	}()

	// 序列化
	data, err := rc.serializer.Marshal(val)
	if err != nil {
		logx.WithContext(ctx).Errorf("marshal error, key: %s, err: %v", key, err)
		return err
	}

	// 计算实际 TTL（支持随机化防止雪崩）
	actualTTL := rc.calculateTTL(ttl)

	// 写入 Redis
	if actualTTL > 0 {
		err = rc.client.Setex(key, string(data), int(actualTTL.Seconds()))
	} else {
		err = rc.client.Set(key, string(data))
	}

	if err != nil {
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("redis set error, key: %s, err: %v", key, err)
		return err
	}

	return nil
}

// Del 删除一个或多个缓存键
func (rc *RedisCache) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	start := time.Now()
	defer func() {
		rc.metrics.RecordLatency(time.Since(start))
	}()

	_, err := rc.client.Del(keys...)
	if err != nil {
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("redis del error, keys: %v, err: %v", keys, err)
		return err
	}

	return nil
}

// Exists 检查键是否存在
func (rc *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	start := time.Now()
	defer func() {
		rc.metrics.RecordLatency(time.Since(start))
	}()

	exists, err := rc.client.Exists(key)
	if err != nil {
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("redis exists error, key: %s, err: %v", key, err)
		return false, err
	}

	return exists, nil
}

// MGet 批量获取多个缓存值
func (rc *RedisCache) MGet(ctx context.Context, keys []string, val interface{}) error {
	if len(keys) == 0 {
		return nil
	}
	start := time.Now()
	defer func() {
		rc.metrics.RecordLatency(time.Since(start))
	}()

	// 调用 Redis MGET
	values, err := rc.client.Mget(keys...)
	if err != nil {
		rc.metrics.RecordError()
		logx.WithContext(ctx).Errorf("redis mget error, keys: %v, err: %v", keys, err)
		return err
	}

	// 反序列化结果
	// 注意: val 必须是切片类型的指针
	return rc.serializer.Unmarshal([]byte(fmt.Sprintf("%v", values)), val)
}

// MSet 批量设置多个缓存值
func (rc *RedisCache) MSet(ctx context.Context, kvs map[string]interface{}, ttl time.Duration) error {
	if len(kvs) == 0 {
		return nil
	}

	// Redis 的 MSET 不支持 TTL，需要使用 Pipeline
	// 这里简化实现，循环调用 Set
	for key, val := range kvs {
		if err := rc.Set(ctx, key, val, ttl); err != nil {
			return err
		}
	}

	return nil
}

// GetWithLoader 带数据加载器的获取方法（防缓存击穿）
// 使用 singleflight 确保同一时刻只有一个请求加载数据
func (rc *RedisCache) GetWithLoader(ctx context.Context, key string, val interface{}, loader LoaderFunc, ttl time.Duration) error {
	// 先尝试从缓存获取
	err := rc.Get(ctx, key, val)
	if err == nil {
		return nil // 缓存命中
	}

	if err != ErrNotFound {
		// 其他错误直接返回
		return err
	}

	// 缓存未命中，使用 singleflight 加载数据
	// 同一个 key 同时只有一个请求会执行 loader
	v, err, _ := rc.sf.Do(key, func() (interface{}, error) {
		// 再次检查缓存（可能其他协程已经加载了）
		if err := rc.Get(ctx, key, val); err == nil {
			return val, nil
		}

		// 调用 loader 加载数据
		data, err := loader(ctx)
		if err != nil {
			logx.WithContext(ctx).Errorf("loader error, key: %s, err: %v", key, err)
			return nil, err
		}

		// 如果数据为空且启用了空值缓存
		if data == nil && rc.opts.EnableNullCache {
			// 缓存空值（使用较短的 TTL）
			if err := rc.Set(ctx, key, nil, rc.opts.EmptyTTL); err != nil {
				logx.WithContext(ctx).Errorf("set null cache error, key: %s, err: %v", key, err)
			}
			return nil, ErrNotFound
		}

		// 回填缓存
		if data != nil {
			actualTTL := ttl
			if actualTTL == 0 {
				actualTTL = rc.opts.DefaultTTL
			}
			if err := rc.Set(ctx, key, data, actualTTL); err != nil {
				logx.WithContext(ctx).Errorf("set cache error, key: %s, err: %v", key, err)
				// 缓存写入失败不影响返回数据
			}
		}

		return data, nil
	})

	if err != nil {
		return err
	}

	// 将加载的数据赋值给 val
	if v != nil {
		// 序列化再反序列化（确保类型正确）
		data, err := rc.serializer.Marshal(v)
		if err != nil {
			return err
		}
		return rc.serializer.Unmarshal(data, val)
	}

	return ErrNotFound
}

// Invalidate 根据模式匹配失效缓存
// 注意: KEYS 命令在生产环境慎用，数据量大时会阻塞 Redis
func (rc *RedisCache) Invalidate(ctx context.Context, pattern string) error {
	// 直接使用 KEYS 命令（开发环境可用，生产环境建议使用其他方案）
	keys, err := rc.client.Keys(pattern)
	if err != nil {
		logx.WithContext(ctx).Errorf("redis keys error, pattern: %s, err: %v", pattern, err)
		return err
	}

	// 删除匹配的键
	if len(keys) > 0 {
		return rc.Del(ctx, keys...)
	}

	return nil
}

// calculateTTL 计算实际 TTL（支持随机化）
func (rc *RedisCache) calculateTTL(ttl time.Duration) time.Duration {
	if ttl == 0 {
		ttl = rc.opts.DefaultTTL
	}

	// 如果启用随机 TTL，添加 ±10% 的随机偏移
	if rc.opts.EnableRandomTTL && ttl > 0 {
		offset := float64(ttl) * 0.1
		randomOffset := time.Duration(rand.Float64()*offset*2 - offset)
		ttl += randomOffset
	}

	return ttl
}

// GetMetrics 获取缓存监控指标
func (rc *RedisCache) GetMetrics() *metrics.CacheMetrics {
	return rc.metrics
}
