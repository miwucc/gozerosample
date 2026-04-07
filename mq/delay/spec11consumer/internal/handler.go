package internal

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/zeromicro/go-queue/dq"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/mq/common"
)

// TaskHandler 负责延时任务处理与失败重投。
type TaskHandler struct {
	store       *common.Store
	delayPusher dq.Producer
	retryDelay  time.Duration
}

// NewTaskHandler 创建任务处理器。
func NewTaskHandler(store *common.Store, delayPusher dq.Producer, retryDelay time.Duration) *TaskHandler {
	return &TaskHandler{
		store:       store,
		delayPusher: delayPusher,
		retryDelay:  retryDelay,
	}
}

// ConsumeTaskMessage 是 dq consumer 的任务消费回调入口。实现了Consume(body []byte)函数类型
// 处理规则：
// - 失败次数未达阈值：按 retryDelay 延时重投
// - 达到阈值：标记成功/失败并结束
func (h *TaskHandler) ConsumeTaskMessage(body []byte) {
	var task common.QueueTask
	if err := json.Unmarshal(body, &task); err != nil {
		logx.Errorf("decode dq task failed: %v", err)
		return
	}

	//把redis中的消息状态改为running
	if err := h.store.MarkTaskRunning(task); err != nil {
		logx.Errorf("mark dq task running failed: %v", err)
	}

	// 通过 FailTimes 演示“失败后重投”流程。重试次数到之前设置的阈值，则任务失败。
	if task.Attempt < task.FailTimes {
		next := task
		next.Attempt++

		nextBody, err := json.Marshal(next)
		if err != nil {
			logx.Errorf("marshal dq retry task failed: %v", err)
			return
		}

		if err := h.requeueDelayTask(nextBody, h.retryDelay); err != nil {
			logx.Errorf("requeue dq task failed: %v", err)
			return
		}

		if err := h.store.MarkTaskRetry(task, next.Attempt, fmt.Sprintf("simulated task failure, attempt=%d failTimes=%d", task.Attempt, task.FailTimes), h.retryDelay); err != nil {
			logx.Errorf("mark dq task retry failed: %v", err)
		}
		return
	}

	//重试次数过了则设置为真正消费
	if err := h.store.MarkTaskConsumed(task); err != nil {
		logx.Errorf("mark dq task consumed failed: %v", err)
	}

	logx.Infof("spec11 dq task consumed: taskId=%s type=%s attempt=%d", task.TaskID, task.TaskType, task.Attempt)
}

// requeueDelayTask 将失败任务重新投回 delay tube。
func (h *TaskHandler) requeueDelayTask(body []byte, delay time.Duration) error {
	_, err := h.delayPusher.Delay(body, delay)
	return err
}
