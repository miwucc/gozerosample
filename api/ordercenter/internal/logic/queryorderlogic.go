// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	//"time"

	"gozerosample/model"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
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
	// todo: add your logic here and delete this line

	//return l.svcCtx..GetUser(l.ctx, id)

	//mock代码暂时注释掉
	//if req.Id == 123 {
	//	return &types.GetOrderResp{
	//		Order: types.OrderInfo{
	//			Id:        req.Id,
	//			UserId:    1001,
	//			ProductId: 2001,
	//			Quantity:  2,
	//			Status:    "created",
	//			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	//		},
	//	}, nil
	//} else {
	//	return nil, nil
	//}

	//下面改为通过id从数据库中查询订单信息

	// 参数验证
	if req == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	if req.Id <= 0 {
		return nil, fmt.Errorf("invalid order id: %d", req.Id)
	}

	// ✅ 使用缓存层查询订单（自动处理缓存逻辑）
	// 流程：先查缓存 -> 未命中则查数据库 -> 自动回填缓存
	order, err := l.svcCtx.OrderCache.GetOrder(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("order not found with id: %d", req.Id)
		}
		l.Logger.Errorf("Failed to query order from cache: %v", err)
		return nil, err
	}

	// 构造响应
	resp = &types.GetOrderResp{
		Order: types.OrderInfo{
			Id:        order.Id,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}

	l.Logger.Infof("Successfully queried order with ID: %d (with cache)", order.Id)
	return resp, nil

}
