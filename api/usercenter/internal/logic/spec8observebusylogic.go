package logic

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
)

type Spec8ObserveBusyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec8ObserveBusyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec8ObserveBusyLogic {
	return &Spec8ObserveBusyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec8ObserveBusyLogic) Spec8ObserveBusy(req *types.Spec8ObserveBusyReq) (*types.Spec8ObserveBusyResp, error) {
	cpuMs := req.CpuMs
	if cpuMs <= 0 {
		cpuMs = 800
	}
	if cpuMs > 10000 {
		cpuMs = 10000
	}

	allocMb := req.AllocMb
	if allocMb < 0 {
		return nil, fmt.Errorf("allocMb cannot be negative")
	}
	if allocMb > 256 {
		allocMb = 256
	}

	logc.Infow(l.ctx, "spec8 busy workload started",
		logc.Field("cpuMs", cpuMs),
		logc.Field("allocMb", allocMb),
	)

	// 可选分配一段内存，用于在 Pyroscope 中观察 alloc / inuse 变化。
	var buf []byte
	if allocMb > 0 {
		buf = make([]byte, allocMb*1024*1024)
		for i := 0; i < len(buf); i += 4096 {
			buf[i] = byte(i)
		}
	}

	deadline := time.Now().Add(time.Duration(cpuMs) * time.Millisecond)
	var (
		iterations int64
		checksum   uint64
	)
	for time.Now().Before(deadline) {
		// 用纯 CPU 运算制造一个稳定的热点，方便在 profiling 中观察。
		for i := 0; i < 5000; i++ {
			checksum += uint64((i * i) ^ (i << 3))
		}
		iterations++
	}

	runtime.KeepAlive(buf)

	logc.Infow(l.ctx, "spec8 busy workload finished",
		logc.Field("cpuMs", cpuMs),
		logc.Field("allocMb", allocMb),
		logc.Field("iterations", iterations),
		logc.Field("checksum", checksum),
	)

	return &types.Spec8ObserveBusyResp{
		Message:      "spec8 busy workload finished",
		CpuMs:        cpuMs,
		AllocMb:      allocMb,
		Iterations:   iterations,
		Checksum:     checksum,
		AllocatedLen: len(buf),
	}, nil
}
