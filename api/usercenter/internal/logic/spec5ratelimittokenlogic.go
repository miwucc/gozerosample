package logic

import (
	"context"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5RateLimitTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5RateLimitTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5RateLimitTokenLogic {
	return &Spec5RateLimitTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec5RateLimitTokenLogic) Spec5RateLimitToken() (*types.Spec5RateLimitTokenResp, error) {
	return &types.Spec5RateLimitTokenResp{
		Message: "redis token limiter passed",
		NowUnix: time.Now().Unix(),
	}, nil
}
