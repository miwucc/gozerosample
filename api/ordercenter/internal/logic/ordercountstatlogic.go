// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
)

type OrderCountStatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOrderCountStatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrderCountStatLogic {
	return &OrderCountStatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OrderCountStatLogic) OrderCountStat() (resp []types.OrderCountStatResp, err error) {
	logc.Info(l.ctx, "OrderCountStat called")

	// ─── 演示②：cache.Cache.TakeCtx 业务缓存 ────────────────────────
	//
	// 订单统计是聚合查询（GROUP BY），不是单行主键查询，
	// 因此不在 sqlc.CachedConn 的覆盖范围，需要在业务层自行缓存。
	//
	// OrderCache.GetOrderCountStat 内部使用 cache.Cache.TakeCtx：
	//   - 第一次请求：TakeCtx 缓存未命中 → SingleFlight 防击穿 → 查 DB（慢查询约1s）→ 写缓存
	//   - 后续请求：直接从 Redis 返回（毫秒级）
	//   - TTL：由 servicecontext 中 cache.WithExpiry 控制
	//
	// 可以通过日志观察效果：
	//   第一次请求日志会有较长延迟（DB 查询）
	//   后续请求日志几乎无延迟（缓存命中）
	//   每分钟 stat.log 会输出 cache(ordercenter-biz) 命中率统计
	stats, err := l.svcCtx.OrderCache.GetOrderCountStat(l.ctx)
	if err != nil {
		l.Logger.Errorf("failed to get order count stat: %v", err)
		return nil, err
	}

	resp = make([]types.OrderCountStatResp, len(stats))
	for i, s := range stats {
		resp[i] = types.OrderCountStatResp{
			UserId: s.UserId,
			Status: s.Status,
			Total:  s.Total,
		}
	}
	return resp, nil
}
