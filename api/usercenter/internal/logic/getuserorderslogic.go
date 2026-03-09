// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserOrdersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserOrdersLogic {
	return &GetUserOrdersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserOrdersLogic) GetUserOrders(req *types.GetUserOrdersRequest) (resp *types.GetUserOrdersResponse, err error) {
	rpcResp, err := l.svcCtx.OrderCenterRpc.GetUserOrders(l.ctx, &ordercenter.GetUserOrdersReq{
		UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}

	var orders []types.OrderInfo
	for _, order := range rpcResp.Orders {
		orders = append(orders, types.OrderInfo{
			Id:        order.Id,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  order.Quantity,
			Status:    order.Status,
			CreatedAt: order.CreatedAt,
		})
	}

	return &types.GetUserOrdersResponse{Orders: orders}, nil
}
