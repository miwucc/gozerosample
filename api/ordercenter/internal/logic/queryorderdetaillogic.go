// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
	"gozerosample/model"
)

type QueryOrderDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderDetailLogic {
	return &QueryOrderDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryOrderDetailLogic) QueryOrderDetail(req *types.GetOrderDetailReq) (resp *types.GetOrderDetailResp, err error) {
	if req.Id <= 0 {
		return nil, fmt.Errorf("invalid id: %d", req.Id)
	}

	// Logic 层只调业务方法，不感知缓存细节
	// 缓存逻辑（key、TakeCtx、IsNotFound）全部在 OrderDetailCache 内部
	// 显式标记读副本：缓存未命中后的数据库查询走从库。
	readCtx := sqlx.WithReadReplica(l.ctx)
	detail, err := l.svcCtx.OrderDetailCache.GetOrderDetail(readCtx, req.Id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, fmt.Errorf("order detail not found: %d", req.Id)
		}
		l.Logger.Errorf("failed to query order detail %d: %v", req.Id, err)
		return nil, err
	}

	return &types.GetOrderDetailResp{
		Id:        detail.Id,
		OrderId:   detail.OrderId,
		SkuId:     detail.SkuId,
		SkuName:   detail.SkuName,
		UnitPrice: detail.UnitPrice,
		Quantity:  detail.Quantity,
		CreatedAt: detail.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
