// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryOrdersByUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrdersByUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrdersByUserLogic {
	return &QueryOrdersByUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryOrdersByUserLogic) QueryOrdersByUser(req *types.GetOrdersByUserReq) (resp *types.GetOrdersByUserResp, err error) {
	// todo: add your logic here and delete this line

	return
}
