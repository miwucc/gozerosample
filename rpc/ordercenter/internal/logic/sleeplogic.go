package logic

import (
	"context"
	"time"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SleepLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSleepLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SleepLogic {
	return &SleepLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 人为慢接口，用于超时演示
func (l *SleepLogic) Sleep(in *ordercenter.SleepReq) (*ordercenter.SleepResp, error) {
	sleepMs := in.GetSleepMs()
	// 做输入约束，防止异常参数影响 RPC 服务可用性。
	if sleepMs < 0 {
		sleepMs = 0
	}
	if sleepMs > 30000 {
		sleepMs = 30000
	}

	timer := time.NewTimer(time.Duration(sleepMs) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-l.ctx.Done():
		// 调用方超时后，服务端及时结束，避免无意义占用 goroutine。
		return nil, status.Error(codes.DeadlineExceeded, "sleep canceled by context deadline")
	}

	return &ordercenter.SleepResp{
		Instance: l.svcCtx.Instance,
		SleptMs:  sleepMs,
	}, nil
}
