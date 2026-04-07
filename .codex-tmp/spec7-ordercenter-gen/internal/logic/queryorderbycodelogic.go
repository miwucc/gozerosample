// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryOrderByCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderByCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderByCodeLogic {
	return &QueryOrderByCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryOrderByCodeLogic) QueryOrderByCode(req *types.GetOrderByCodeReq) (resp *types.GetOrderByCodeResp, err error) {
	// todo: add your logic here and delete this line

	return
}
