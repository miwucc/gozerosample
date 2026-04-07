// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/types"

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

	return
}
