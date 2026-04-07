package logic

import (
	"context"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInstanceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInstanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInstanceLogic {
	return &GetInstanceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 返回当前实例信息，用于负载均衡观测
func (l *GetInstanceLogic) GetInstance(in *ordercenter.GetInstanceReq) (*ordercenter.GetInstanceResp, error) {
	// 返回实例名 + 监听地址，供上游统计负载均衡命中分布。
	return &ordercenter.GetInstanceResp{
		Instance: l.svcCtx.Instance,
		ListenOn: l.svcCtx.Config.ListenOn,
	}, nil
}
