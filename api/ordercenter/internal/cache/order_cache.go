package cache

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/model"
)

type orderQueryModel interface {
	FindOrderCountStat(ctx context.Context) ([]*model.OrderCountStat, error)
	FindByUserId(ctx context.Context, userId int64) ([]*model.Order, error)
}

// OrderCache 订单业务缓存封装
//
// 职责：封装 go-zero cache.Cache 的 TakeCtx/DelCtx，
//
//	为 Logic 层提供语义清晰的业务方法，屏蔽 key 拼接细节。
//
// 适用场景：无法通过 sqlc.CachedConn（主键缓存）覆盖的业务数据，例如：
//   - 聚合统计（非单行主键数据）
//   - 自定义 TTL 的热点数据
//
// 注意：单行主键查询（GetOrder by id）直接用 OrderModel.FindOne 即可，
//
//	该方法已由 goctl --cache 生成，自动带 Redis 缓存，无需在此封装。
type OrderCache struct {
	// ✅ 直接使用 go-zero 标准 cache.Cache 接口
	// 内置：SingleFlight 防击穿 | 空值占位符防穿透 | 随机TTL防雪崩 | 命中率统计
	c          cache.Cache
	orderModel orderQueryModel
}

// NewOrderCache 创建订单业务缓存
// c：由 servicecontext 注入的 cache.Cache（cache.NewNode 创建）
func NewOrderCache(c cache.Cache, orderModel orderQueryModel) *OrderCache {
	return &OrderCache{
		c:          c,
		orderModel: orderModel,
	}
}

// ─────────────────────────────────────────────────────────────────
// 订单统计缓存（聚合数据，非主键，需要业务层自行管理缓存）
// ─────────────────────────────────────────────────────────────────

// statCacheKey 订单统计缓存 key（全局唯一，无参数）
const statCacheKey = "biz:order:count:stat"

// GetOrderCountStat 获取订单统计数据（带 5 分钟缓存）
//
// 使用 cache.Cache.TakeCtx：
//   - 先查 Redis，命中直接返回
//   - 未命中：通过 SingleFlight 确保只有一个协程查 DB，其余等待共享结果， gozero cache TakeCtx内部用这个来防击穿
//   - 查到数据后自动回填 Redis，TTL 由 NewNode 的 WithExpiry 决定， gozero cache内部加了随机值来防雪崩
//   - 若 DB 返回空，写入占位符防穿透，也是gozero cache TakeCtx内部实现了这个逻辑
func (oc *OrderCache) GetOrderCountStat(ctx context.Context) ([]*model.OrderCountStat, error) {
	var stats []*model.OrderCountStat
	// ✅ TakeCtx = 读缓存 + 未命中查DB + 自动回填，是 go-zero 缓存的核心方法
	err := oc.c.TakeCtx(ctx, &stats, statCacheKey, func(v any) error {
		// 显式副本读：缓存回源查询走从库。
		result, err := oc.orderModel.FindOrderCountStat(sqlx.WithReadReplica(ctx))
		if err != nil {
			return err
		}
		// TakeCtx 的 query func 需要将数据写入 v（指针）
		*(v.(*[]*model.OrderCountStat)) = result
		return nil
	})
	if err != nil {
		if oc.c.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return stats, nil
}

// InvalidateOrderCountStat 失效订单统计缓存
// 在订单创建/更新/删除后调用（Cache-Aside 写策略：先写DB，再删缓存）
func (oc *OrderCache) InvalidateOrderCountStat(ctx context.Context) error {
	// ✅ DelCtx：协程异步重试删除，删除失败时框架自动放入 cleaner 队列重试
	return oc.c.DelCtx(ctx, statCacheKey)
}

// ─────────────────────────────────────────────────────────────────
// 订单列表缓存（按用户 ID 维度），动态key不是常量编程了函数拼接
// ─────────────────────────────────────────────────────────────────

func orderListKey(userId int64) string {
	return fmt.Sprintf("biz:order:list:user:%d", userId)
}

// InvalidateOrderList 失效用户订单列表缓存
// 在该用户有订单新增/修改/删除时调用
func (oc *OrderCache) InvalidateOrderList(ctx context.Context, userId int64) error {
	return oc.c.DelCtx(ctx, orderListKey(userId))
}

// GetOrderListByUser 获取用户订单列表（带缓存）
// 演示 TakeCtx 用于列表数据的写法
func (oc *OrderCache) GetOrderListByUser(ctx context.Context, userId int64) ([]*model.Order, error) {
	var orders []*model.Order
	err := oc.c.TakeCtx(ctx, &orders, orderListKey(userId), func(v any) error {
		// 显式副本读：缓存回源查询走从库。
		result, err := oc.orderModel.FindByUserId(sqlx.WithReadReplica(ctx), userId)
		if err != nil {
			return err
		}
		*(v.(*[]*model.Order)) = result
		return nil
	})
	if err != nil {
		if oc.c.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return orders, nil
}

// ─────────────────────────────────────────────────────────────────
// 补充说明：单行主键查询不在这里封装
// ─────────────────────────────────────────────────────────────────
//
// ❌ 不需要封装 GetOrder(ctx, id)：
//    Logic 层直接调用 svcCtx.OrderModel.FindOne(ctx, id) 即可
//    goctl --cache 生成的 FindOne 已内置完整的 Redis 缓存逻辑
//    缓存 key = "cache:gozerosample:order:id:{id}"
//    Update/Delete 后框架自动 DelCache，无需手动失效
//
// ✅ 只在这里封装 sqlc 不覆盖的场景：
//    - 聚合统计（多行 GROUP BY）
//    - 按非主键维度的列表（用户维度订单列表）
