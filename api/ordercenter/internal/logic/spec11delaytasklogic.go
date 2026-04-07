// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
	"gozerosample/mq/common"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec11DelayTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec11DelayTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec11DelayTaskLogic {
	return &Spec11DelayTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec11DelayTaskLogic) Spec11DelayTask(req *types.Spec11DelayTaskReq) (resp *types.Spec11TaskResp, err error) {
	if req.TaskName == "" {
		return nil, fmt.Errorf("taskName is required")
	}
	if req.Payload == "" {
		return nil, fmt.Errorf("payload is required")
	}

	var scheduledAt time.Time
	mode := "delay"
	if req.ExecuteAtUnix > 0 {
		scheduledAt = time.Unix(req.ExecuteAtUnix, 0)
		mode = "at"
	} else {
		delaySeconds := req.DelaySeconds
		if delaySeconds <= 0 {
			delaySeconds = 10
		}
		scheduledAt = time.Now().Add(time.Duration(delaySeconds) * time.Second)
	}

	task := common.QueueTask{
		TaskID:        common.NewMessageID("task"),
		TaskType:      common.TaskTypeDelayCheck,
		TaskName:      req.TaskName,
		Payload:       req.Payload,
		Attempt:       0,
		FailTimes:     normalizeFailTimes(req.FailTimes),
		ScheduledAtMs: scheduledAt.UnixMilli(),
		ProducedAtMs:  time.Now().UnixMilli(),
	}
	if req.ShouldFail && task.FailTimes == 0 {
		task.FailTimes = 1
	}

	payload, err := marshalSpec11(task)
	if err != nil {
		return nil, err
	}

	store := spec11Store(l.svcCtx)
	if err := store.InitTask(task, "scheduled"); err != nil {
		return nil, err
	}
	if err := store.MarkTaskScheduled(task, mode); err != nil {
		return nil, err
	}

	if req.ExecuteAtUnix > 0 {
		if _, err := l.svcCtx.Spec11DelayPusher.At([]byte(payload), scheduledAt); err != nil {
			return nil, err
		}
	} else {
		if _, err := l.svcCtx.Spec11DelayPusher.Delay([]byte(payload), time.Until(scheduledAt)); err != nil {
			return nil, err
		}
	}

	l.Logger.Infof("spec11 delay task published: taskId=%s tube=%s mode=%s", task.TaskID, l.svcCtx.Config.Spec11.Dq.DelayTube, mode)

	return &types.Spec11TaskResp{
		TaskId:      task.TaskID,
		TaskType:    task.TaskType,
		Message:     "Beanstalkd delay task published",
		ScheduledAt: common.FormatMillis(task.ScheduledAtMs),
	}, nil
}
