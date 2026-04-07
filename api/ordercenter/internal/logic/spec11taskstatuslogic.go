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

type Spec11TaskStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec11TaskStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec11TaskStatusLogic {
	return &Spec11TaskStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec11TaskStatusLogic) Spec11TaskStatus(req *types.Spec11TaskStatusReq) (resp *types.Spec11TaskStatusResp, err error) {
	status, err := spec11Store(l.svcCtx).GetTaskStatus(req.TaskId)
	if err != nil {
		return nil, err
	}
	if status.TaskID == "" {
		return nil, fmt.Errorf("task not found: %s", req.TaskId)
	}

	return &types.Spec11TaskStatusResp{
		TaskId:      status.TaskID,
		TaskType:    status.TaskType,
		Status:      status.Status,
		LastAttempt: status.LastAttempt,
		LastError:   status.LastError,
		ScheduledAt: status.ScheduledAt,
		UpdatedAt:   status.UpdatedAt,
		History:     status.History,
	}, nil
}
