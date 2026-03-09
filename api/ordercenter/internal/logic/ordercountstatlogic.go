// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"github.com/zeromicro/go-zero/core/logc"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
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
	// todo: add your logic here and delete this line

	//测试日志打印
	logc.Info(l.ctx, "logc OrderCountStat is deal!!!!~~~~~~~~~~~~~~")
	logx.Info("logx OrderCountStat is deal!!!!~~~~~~~~~~~~~~")

	// ✅ 使用缓存层查询订单统计（自动处理缓存逻辑）
	// 统计数据使用 5 分钟缓存，减少数据库压力
	// ⚠️ 注意：慢查询的 sleep 应该在数据库查询中，而不是在这里
	// 第一次请求会触发慢查询（1秒+），第二次请求从缓存读取（毫秒级）
	orderCountStats, err := l.svcCtx.OrderCache.GetOrderCountStat(l.ctx)
	if err != nil {
		l.Logger.Errorf("Failed to query order count from cache: %v", err)
		return nil, err
	}

	resp = make([]types.OrderCountStatResp, len(orderCountStats))
	for i, stat := range orderCountStats {
		resp[i] = types.OrderCountStatResp{
			UserId: stat.UserId,
			Status: stat.Status,
			Total:  stat.Total,
		}
	}
	return
}
