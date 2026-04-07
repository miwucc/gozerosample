package cache

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/collection"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/model"
)

type orderDetailQueryModel interface {
	FindOne(ctx context.Context, id int64) (*model.OrderDetail, error)
}

type OrderDetailCache struct {
	c                cache.Cache
	localCache       *collection.Cache
	orderDetailModel orderDetailQueryModel
}

func NewOrderDetailCache(c cache.Cache, localCache *collection.Cache, orderDetailModel orderDetailQueryModel) *OrderDetailCache {
	return &OrderDetailCache{
		c:                c,
		localCache:       localCache,
		orderDetailModel: orderDetailModel,
	}
}

func orderDetailKey(id int64) string {
	return fmt.Sprintf("order-svc:order-detail:id:%d", id)
}

func (c *OrderDetailCache) GetOrderDetail(ctx context.Context, id int64) (*model.OrderDetail, error) {
	localKey := fmt.Sprintf("order-detail:%d", id)
	val, err := c.localCache.Take(localKey, func() (any, error) {
		return c.getFromRedis(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return val.(*model.OrderDetail), nil
}

func (c *OrderDetailCache) getFromRedis(ctx context.Context, id int64) (*model.OrderDetail, error) {
	var detail model.OrderDetail
	err := c.c.TakeCtx(ctx, &detail, orderDetailKey(id), func(v any) error {
		// 显式副本读：缓存回源查询走从库。
		result, err := c.orderDetailModel.FindOne(sqlx.WithReadReplica(ctx), id)
		if err != nil {
			return err
		}
		*(v.(*model.OrderDetail)) = *result
		return nil
	})
	if err != nil {
		if c.c.IsNotFound(err) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &detail, nil
}

func (c *OrderDetailCache) InvalidateOrderDetail(ctx context.Context, id int64) error {
	localKey := fmt.Sprintf("order-detail:%d", id)
	c.localCache.Del(localKey)
	return c.c.DelCtx(ctx, orderDetailKey(id))
}
