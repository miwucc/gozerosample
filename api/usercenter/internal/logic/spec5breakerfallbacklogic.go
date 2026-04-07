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

type Spec5BreakerFallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5BreakerFallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5BreakerFallbackLogic {
	return &Spec5BreakerFallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
这段代码实现了一个熔断降级逻辑：
参数处理：清理并验证 Reason 参数，为空时使用默认值
超时控制：设置 1200ms 的调用超时
RPC 调用：调用下游订单中心的故障接口
降级处理：当下游故障时返回兜底数据（FallbackUsed: true），而非抛出错误，实现业务降级
*/

func (l *Spec5BreakerFallbackLogic) Spec5BreakerFallback(req *types.Spec5BreakerReq) (*types.Spec5BreakerFallbackResp, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "spec5 breaker fallback demo"
	}

	callCtx, cancel := context.WithTimeout(l.ctx, 1200*time.Millisecond)
	defer cancel()

	_, err := l.svcCtx.OrderCenterRpc.Fail(callCtx, &ordercenter.FailReq{Reason: reason})
	if err != nil {
		// 这里演示“业务降级”：下游故障时返回可用的兜底数据，而不是继续向上抛错。
		return &types.Spec5BreakerFallbackResp{
			FallbackUsed: true,
			Message:      "rpc failed, return fallback mock payload",
			Source:       "fallback-mock",
		}, nil
	}

	return &types.Spec5BreakerFallbackResp{
		FallbackUsed: false,
		Message:      "rpc success",
		Source:       "rpc",
	}, nil
}
