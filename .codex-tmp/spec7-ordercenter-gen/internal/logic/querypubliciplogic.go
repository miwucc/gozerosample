// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryPublicIPLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPublicIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPublicIPLogic {
	return &QueryPublicIPLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryPublicIPLogic) QueryPublicIP() (resp *types.QueryPublicIPResp, err error) {
	// todo: add your logic here and delete this line

	return
}
