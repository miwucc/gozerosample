// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec11KafkaStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec11KafkaStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec11KafkaStatusLogic {
	return &Spec11KafkaStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec11KafkaStatusLogic) Spec11KafkaStatus(req *types.Spec11KafkaStatusReq) (resp *types.Spec11KafkaStatusResp, err error) {
	status, err := spec11Store(l.svcCtx).GetKafkaStatus(req.EventId)
	if err != nil {
		return nil, err
	}
	if status.EventID == "" {
		return nil, fmt.Errorf("kafka event not found: %s", req.EventId)
	}

	return &types.Spec11KafkaStatusResp{
		EventId:     status.EventID,
		EventType:   status.EventType,
		BizId:       status.BizID,
		Status:      status.Status,
		LastAttempt: status.LastAttempt,
		RetryCount:  status.RetryCount,
		InDlq:       status.InDlq,
		LastError:   status.LastError,
		UpdatedAt:   status.UpdatedAt,
		History:     status.History,
	}, nil
}
