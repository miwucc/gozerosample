package logic

import (
	"context"
	"errors"
	"strings"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5RpcTimeoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec5RpcTimeoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5RpcTimeoutLogic {
	return &Spec5RpcTimeoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 【逻辑思路】
// 1. 参数提取与防御性校验：
//   - 获取请求中的睡眠时长 (sleepMs) 和超时阈值 (timeoutMs)。
//   - 设置默认值（防止零值导致逻辑异常）和上限值（防止过大数值拖垮演示环境）。
//
// 2. 上下文超时控制：
//   - 记录开始时间用于后续耗时统计。
//   - 基于 timeoutMs 创建带有超时取消机制的 context，确保 RPC 调用不会无限阻塞。
//
// 3. 发起下游 RPC 调用：
//   - 调用 OrderCenter 服务的 Sleep 方法，传入处理后的睡眠时长。
//
// 4. 异常处理与降级策略：
//   - 若调用出错，重点判断是否为“超时”错误（通过 errors.Is 匹配标准错误码或字符串匹配 "deadline"）。
//   - 若是超时：不直接返回 HTTP 500 错误，而是执行“友好降级”，返回包含超时标记和提示信息的成功响应结构体。
//   - 若是其他错误：直接返回原始错误，由上层统一处理。
//
// 5. 成功响应构建：
//   - 若调用成功，组装包含实际耗时、下游实例信息及成功标志的响应数据。
func (l *Spec5RpcTimeoutLogic) Spec5RpcTimeout(req *types.Spec5RpcTimeoutReq) (*types.Spec5RpcTimeoutResp, error) {

	sleepMs := req.SleepMs
	timeoutMs := req.TimeoutMs
	// 设默认值 + 上限，避免“无限大超时/睡眠”影响演示环境稳定性。
	if sleepMs <= 0 {
		sleepMs = 1200
	}
	if timeoutMs <= 0 {
		timeoutMs = 500
	}
	if sleepMs > 30000 {
		sleepMs = 30000
	}
	if timeoutMs > 30000 {
		timeoutMs = 30000
	}

	start := time.Now()
	// 调用方超时边界：超过 timeoutMs 主动取消 RPC。
	callCtx, cancel := context.WithTimeout(l.ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()

	//控制callCtx超时时间，传入下游函数睡眠时间
	rpcResp, err := l.svcCtx.OrderCenterRpc.Sleep(callCtx, &ordercenter.SleepReq{SleepMs: sleepMs})
	elapsedMs := time.Since(start).Milliseconds()
	if err != nil {
		// 超时场景在演示接口里做友好降级，不直接抛错到 HTTP 500。
		// 这里既判断标准错误，也兜底匹配 grpc deadline 文案，便于不同链路下稳定识别。
		if errors.Is(err, context.DeadlineExceeded) ||
			strings.Contains(strings.ToLower(err.Error()), "deadline") {
			return &types.Spec5RpcTimeoutResp{
				SleepMs:      sleepMs,
				TimeoutMs:    timeoutMs,
				ElapsedMs:    elapsedMs,
				TimedOut:     true,
				FallbackUsed: true,
				Message:      "rpc timeout, fallback response from api layer",
			}, nil
		}
		return nil, err
	}

	return &types.Spec5RpcTimeoutResp{
		SleepMs:      sleepMs,
		TimeoutMs:    timeoutMs,
		ElapsedMs:    elapsedMs,
		TimedOut:     false,
		FallbackUsed: false,
		Instance:     rpcResp.GetInstance(),
		Message:      "rpc call success",
	}, nil
}
