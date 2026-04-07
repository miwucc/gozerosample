// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
)

type QueryOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderLogic {
	return &QueryOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryOrderLogic) QueryOrder(req *types.GetOrderReq) (resp *types.GetOrderResp, err error) {
	if req.Id <= 0 {
		return nil, fmt.Errorf("invalid order id: %d", req.Id)
	}

	// ─── 使用 sqlc.CachedConn 主键缓存 ───────────────────────────
	//
	// ✅ 直接调用 OrderModel.FindOne，框架自动处理 Redis 缓存：
	//   流程：读 Redis → 命中直接返回 → 未命中走 SingleFlight 查 DB → 回填 Redis
	//   缓存 key：cache:gozerosample:order:id:{id}
	//   TTL：由 config.Cache 中 WithExpiry 控制（默认 7×24h）
	// 显式标记读副本：走 go-zero 官方读写分离路由。
	readCtx := sqlx.WithReadReplica(l.ctx)
	order, err := l.svcCtx.OrderModel.FindOne(readCtx, req.Id)
	if err != nil {
		if errors.Is(err, sqlc.ErrNotFound) {
			return nil, fmt.Errorf("order not found: %d", req.Id)
		}
		return nil, err
	}

	return &types.GetOrderResp{
		Order: types.OrderInfo{
			Id:        order.Id,
			OrderCode: order.OrderCode,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}
