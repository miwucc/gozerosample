package logic

import (
	"context"
	"time"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetOrderLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderLogic {
	return &GetOrderLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取订单信息
func (l *GetOrderLogic) GetOrder(in *ordercenter.GetOrderReq) (*ordercenter.GetOrderResp, error) {
	// todo: add your logic here and delete this line
	if in.Id != 123 {
		return nil, nil
	} else {
		return &ordercenter.GetOrderResp{
			Order: &ordercenter.OrderInfo{
				Id:        in.Id,
				UserId:    1001,
				ProductId: 2001,
				Quantity:  2,
				Status:    "created",
				CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
			},
		}, nil
	}

	//return &ordercenter.GetOrderResp{}, nil
}
