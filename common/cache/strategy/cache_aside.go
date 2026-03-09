package strategy

import (
	"context"
	"time"

	"gozerosample/common/cache"
)

// CacheAsideStrategy Cache-Aside（旁路缓存）策略
// 这是最常用的缓存策略：
// - 读操作：先查缓存，未命中则查数据库并回填缓存
// - 写操作：先写数据库，成功后删除缓存（而不是更新缓存）
//
// 优点：
// - 实现简单，适用于大多数场景
// - 缓存数据由读操作驱动，按需加载
// - 写操作只删除缓存，避免并发更新问题
//
// 缺点：
// - 首次读取会有缓存未命中
// - 写操作后下次读取需要重新加载
type CacheAsideStrategy struct {
	cache cache.Cache
}

// NewCacheAsideStrategy 创建 Cache-Aside 策略实例
func NewCacheAsideStrategy(c cache.Cache) *CacheAsideStrategy {
	return &CacheAsideStrategy{
		cache: c,
	}
}

// Get 读取数据（先查缓存，未命中则调用 loader 加载）
// key: 缓存键
// val: 接收结果的指针
// loader: 数据加载函数（从数据库加载）
// ttl: 缓存过期时间
func (s *CacheAsideStrategy) Get(ctx context.Context, key string, val interface{}, loader cache.LoaderFunc, ttl time.Duration) error {
	return s.cache.GetWithLoader(ctx, key, val, loader, ttl)
}

// Set 写入数据（先写数据库，成功后删除缓存）
// 注意：这里只是删除缓存，实际的数据库写入应该在调用此方法前完成
// key: 要删除的缓存键
func (s *CacheAsideStrategy) Delete(ctx context.Context, key string) error {
	return s.cache.Del(ctx, key)
}

// DeleteMulti 批量删除缓存
// keys: 要删除的缓存键列表
func (s *CacheAsideStrategy) DeleteMulti(ctx context.Context, keys ...string) error {
	return s.cache.Del(ctx, keys...)
}

// InvalidatePattern 根据模式删除缓存
// pattern: 匹配模式（如 "order:*"）
func (s *CacheAsideStrategy) InvalidatePattern(ctx context.Context, pattern string) error {
	return s.cache.Invalidate(ctx, pattern)
}
