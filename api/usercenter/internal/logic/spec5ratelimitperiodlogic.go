package logic

import (
	"context"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5RateLimitPeriodLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5RateLimitPeriodLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5RateLimitPeriodLogic {
	return &Spec5RateLimitPeriodLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec5RateLimitPeriodLogic) Spec5RateLimitPeriod() (*types.Spec5RateLimitPeriodResp, error) {
	return &types.Spec5RateLimitPeriodResp{
		Message: "redis period limiter passed",
		NowUnix: time.Now().Unix(),
	}, nil
}
