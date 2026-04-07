package logic

import (
	"context"
	"strings"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5BreakerRawLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5BreakerRawLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5BreakerRawLogic {
	return &Spec5BreakerRawLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/*
*
这段代码用于批量触发失败以观察熔断器行为：
参数限制：重复次数默认 20 次，上限 200 次
循环调用：多次调用下游故障接口，每次带超时控制
失败统计：记录失败次数和被熔断器拒绝的次数（错误信息含"breaker"或"open"）
返回结果：返回总尝试数、失败数、熔断拒绝数和最后错误信息
*/
func (l *Spec5BreakerRawLogic) Spec5BreakerRaw(req *types.Spec5BreakerReq) (*types.Spec5BreakerRawResp, error) {
	repeat := req.Repeat
	// 批量触发失败，观察调用侧 breaker 从“放行失败”到“快速拒绝”的变化。
	if repeat <= 0 {
		repeat = 20
	}
	if repeat > 200 {
		repeat = 200
	}

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "spec5 breaker raw demo"
	}

	var failed int64
	var breakerRejected int64
	var lastErr string

	//该循环用于批量触发下游故障接口调用，以观察熔断器（Breaker）的行为变化。具体逻辑如下：
	//带超时调用：每次请求都设置 1.2 秒的短超时，防止单次阻塞影响统计节奏。
	//失败统计：记录调用失败的总次数。
	//熔断识别：通过检查错误信息是否包含 "breaker" 或 "open" 关键词，专门统计被熔断器拒绝的次数。
	//目的：验证熔断器从“放行失败”到“快速拒绝”的状态切换过程
	for range repeat {
		// 每次都带短超时，避免单次请求阻塞影响熔断统计节奏。
		callCtx, cancel := context.WithTimeout(l.ctx, 1200*time.Millisecond)
		_, err := l.svcCtx.OrderCenterRpc.Fail(callCtx, &ordercenter.FailReq{Reason: reason})
		//释放与 callCtx 关联的资源（如停止计时器、关闭通道等）。通常在 defer 中调用，或在像本例中请求完成后立即调用，以防止资源泄漏。
		cancel()
		if err == nil {
			continue
		}
		failed++
		lastErr = err.Error()
		lower := strings.ToLower(lastErr)
		// breaker 打开后，常见错误文案会包含 breaker/open，用于教学统计。
		if strings.Contains(lower, "breaker") || strings.Contains(lower, "open") {
			breakerRejected++
		}
	}

	//返回断路器触发统计结果
	return &types.Spec5BreakerRawResp{
		Attempts:        repeat,
		Failed:          failed,
		BreakerRejected: breakerRejected,
		LastError:       lastErr,
	}, nil
}
