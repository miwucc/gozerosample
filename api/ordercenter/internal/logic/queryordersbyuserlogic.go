// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
)

type QueryOrdersByUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrdersByUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrdersByUserLogic {
	return &QueryOrdersByUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryOrdersByUserLogic) QueryOrdersByUser(req *types.GetOrdersByUserReq) (resp *types.GetOrdersByUserResp, err error) {
	if req.UserId <= 0 {
		return nil, fmt.Errorf("invalid user id: %d", req.UserId)
	}

	// 这里演示业务缓存，而不是 goctl 生成的主键缓存。
	// OrderCache.GetOrderListByUser 内部会先查 Redis，
	// 缓存未命中时再回源 DB，并在创建订单后通过 Cache-Aside 失效。
	orders, err := l.svcCtx.OrderCache.GetOrderListByUser(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	resp = &types.GetOrdersByUserResp{
		Orders: make([]types.OrderInfo, 0, len(orders)),
	}
	for _, order := range orders {
		resp.Orders = append(resp.Orders, types.OrderInfo{
			Id:        order.Id,
			OrderCode: order.OrderCode,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return resp, nil
}
