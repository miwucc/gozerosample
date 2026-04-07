package logic

import (
	"context"
	"strings"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FailLogic {
	return &FailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 人为失败接口，用于熔断/降级演示
func (l *FailLogic) Fail(in *ordercenter.FailReq) (*ordercenter.FailResp, error) {
	reason := strings.TrimSpace(in.GetReason())
	if reason == "" {
		reason = "forced failure for breaker demo"
	}

	// 固定返回 Internal 错误，便于调用方稳定触发 breaker/fallback 演示。
	return nil, status.Error(codes.Internal, reason)
}
