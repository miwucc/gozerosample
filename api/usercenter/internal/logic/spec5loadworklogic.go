package logic

import (
	"context"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5LoadWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5LoadWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5LoadWorkLogic {
	return &Spec5LoadWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/*
*
模拟短耗时作业
*/
func (l *Spec5LoadWorkLogic) Spec5LoadWork(req *types.Spec5LoadWorkReq) (*types.Spec5LoadWorkResp, error) {
	sleepMs := req.SleepMs
	// 该接口作为“降载/压测入口”，通过短耗时模拟可并发的业务工作负载。
	if sleepMs <= 0 {
		sleepMs = 200
	}
	if sleepMs > 5000 {
		sleepMs = 5000
	}

	time.Sleep(time.Duration(sleepMs) * time.Millisecond)
	return &types.Spec5LoadWorkResp{
		SleptMs: sleepMs,
		Message: "work completed",
	}, nil
}
