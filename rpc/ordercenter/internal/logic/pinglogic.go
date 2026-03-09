package logic

import (
	"context"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type PingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PingLogic {
	return &PingLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PingLogic) Ping(in *ordercenter.Request) (*ordercenter.Response, error) {
	// todo: add your logic here and delete this line
	return &ordercenter.Response{
		Pong: "pong",
	}, nil
	//return &ordercenter.Response{}, nil
}
