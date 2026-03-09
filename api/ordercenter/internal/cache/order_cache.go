package cache

import (
	"context"
	"time"

	"gozerosample/model"
	"gozerosample/common/cache"
	"gozerosample/common/cache/strategy"
)

// OrderCache 订单缓存封装
// 提供订单相关的缓存操作，屏蔽底层缓存实现细节
type OrderCache struct {
	cache      cache.Cache                  // 底层缓存实例
	strategy   *strategy.CacheAsideStrategy // 缓存策略
	orderModel model.OrderModel             // 订单 Model（用于数据加载）
	keyBuilder *cache.KeyBuilder            // Key 生成器
	defaultTTL time.Duration                // 默认过期时间
}

// NewOrderCache 创建订单缓存实例
// c: 底层缓存实例
// orderModel: 订单 Model
// prefix: 业务域前缀（如 "order"），必须提供，否则报错
func NewOrderCache(c cache.Cache, orderModel model.OrderModel, prefix string) *OrderCache {
	// 👇 强制检查前缀参数，不允许为空
	if prefix == "" {
		panic("OrderCache: prefix is required, cannot be empty")
	}

	return &OrderCache{
		cache:      c,
		strategy:   strategy.NewCacheAsideStrategy(c),
		orderModel: orderModel,
		keyBuilder: cache.NewKeyBuilder(prefix),
		defaultTTL: 3600 * time.Second, // 默认 1 小时
	}
}

// GetOrder 获取订单详情（带缓存）
// 流程：
// 1. 先从缓存查询
// 2. 缓存未命中则从数据库加载
// 3. 自动回填缓存
func (oc *OrderCache) GetOrder(ctx context.Context, orderId int64) (*model.Order, error) {
	// 构建缓存 Key: ordercenter:order:detail:{orderId}
	key := oc.keyBuilder.Build(OrderPrefix, OrderDetailKey, orderId)

	var order model.Order

	// 使用 Cache-Aside 策略获取数据
	err := oc.strategy.Get(ctx, key, &order, func(ctx context.Context) (interface{}, error) {
		// 缓存未命中，从数据库加载
		return oc.orderModel.FindOne(ctx, orderId)
	}, oc.defaultTTL)

	if err != nil {
		if err == cache.ErrNotFound {
			return nil, model.ErrNotFound
		}
		return nil, err
	}

	return &order, nil
}

// InvalidateOrder 失效订单缓存
// 在订单更新/删除后调用，删除对应的缓存
func (oc *OrderCache) InvalidateOrder(ctx context.Context, orderId int64) error {
	key := oc.keyBuilder.Build(OrderPrefix, OrderDetailKey, orderId)
	return oc.strategy.Delete(ctx, key)
}

// InvalidateOrderList 失效用户的订单列表缓存
// 在创建/更新/删除订单后调用
func (oc *OrderCache) InvalidateOrderList(ctx context.Context, userId int64) error {
	key := oc.keyBuilder.Build(OrderPrefix, OrderListKey, userId)
	return oc.strategy.Delete(ctx, key)
}

// GetOrderCountStat 获取订单统计数据（带缓存）
// 统计数据变化频率低，可以使用较长的缓存时间
func (oc *OrderCache) GetOrderCountStat(ctx context.Context) ([]*model.OrderCountStat, error) {
	// 构建缓存 Key: ordercenter:order:count:stat
	key := oc.keyBuilder.Build(OrderPrefix, OrderCountKey)

	var stats []*model.OrderCountStat

	// 使用 5 分钟缓存（统计数据可以接受一定延迟）
	err := oc.strategy.Get(ctx, key, &stats, func(ctx context.Context) (interface{}, error) {
		// 缓存未命中，从数据库加载
		return oc.orderModel.FindOrderCount(ctx)
	}, 5*time.Minute)

	if err != nil {
		if err == cache.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}

	return stats, nil
}

// InvalidateOrderCountStat 失效订单统计缓存
// 在订单状态变化后调用
func (oc *OrderCache) InvalidateOrderCountStat(ctx context.Context) error {
	key := oc.keyBuilder.Build(OrderPrefix, OrderCountKey)
	return oc.strategy.Delete(ctx, key)
}

// InvalidateAllOrderCache 失效所有订单相关缓存
// 谨慎使用：会删除所有 order:* 开头的缓存
func (oc *OrderCache) InvalidateAllOrderCache(ctx context.Context) error {
	pattern := oc.keyBuilder.Build(OrderPrefix, "*")
	return oc.strategy.InvalidatePattern(ctx, pattern)
}

// SetDefaultTTL 设置默认过期时间
func (oc *OrderCache) SetDefaultTTL(ttl time.Duration) {
	oc.defaultTTL = ttl
}
