package logic

import (
	"context"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5HttpSleepLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5HttpSleepLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5HttpSleepLogic {
	return &Spec5HttpSleepLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec5HttpSleepLogic) Spec5HttpSleep(req *types.Spec5HttpSleepReq) (*types.Spec5HttpSleepResp, error) {
	sleepMs := req.SleepMs
	// 演示 HTTP 服务超时中间件时，给出可控睡眠时长并做上限保护。
	if sleepMs <= 0 {
		sleepMs = 500
	}
	if sleepMs > 20000 {
		sleepMs = 20000
	}

	time.Sleep(time.Duration(sleepMs) * time.Millisecond)
	return &types.Spec5HttpSleepResp{
		SleptMs: sleepMs,
		Message: "http handler sleep done",
	}, nil
}
