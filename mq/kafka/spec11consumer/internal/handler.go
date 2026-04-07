package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/mq/common"
)

// MainHandler 负责主 topic 消费，以及失败后的重试/DLQ 转发。
// 主要是定义消费者相应的接口方法，函数式选项实现
type MainHandler struct {
	store     *common.Store
	retryMax  int64
	pusher    *kq.Pusher
	dlqPusher *kq.Pusher
}

// NewMainHandler 创建主消费 handler。
func NewMainHandler(store *common.Store, retryMax int64, pusher, dlqPusher *kq.Pusher) *MainHandler {
	return &MainHandler{
		store:     store,
		retryMax:  retryMax,
		pusher:    pusher,
		dlqPusher: dlqPusher,
	}
}

// Consume 是主 topic 的消费入口。
// 这里按 Attempt/FailTimes 人为制造失败，方便演示错误处理链路。
// 这个方法实现了ConsumeHandler接口

func (h *MainHandler) Consume(ctx context.Context, key, value string) error {
	var evt common.KafkaEvent
	if err := json.Unmarshal([]byte(value), &evt); err != nil {
		return err
	}

	//设置正在消费
	if err := h.store.MarkKafkaConsuming(evt); err != nil {
		logc.Errorf(ctx, "mark kafka consuming failed: %v", err)
	}

	// 通过 FailTimes 人为制造前 N 次失败，方便教学演示重试与 DLQ。
	//这是为了触发重试机制。
	//在 go-queue 框架中，Consume 方法返回非 nil 的 error 会被视为消费失败。框架捕获该错误后，会调用 OnError 回调：
	//若重试次数未达上限 (Attempt < retryMax)，消息会被重新投递回主 Topic（Attempt +1），实现自动重试。
	//若达到上限，消息则被转入死信队列 (DLQ)。
	//此处代码故意根据 FailTimes 字段返回错误，是为了模拟业务失败场景，从而演示和验证整个重试与死信处理链路是否正常工作。
	if evt.Attempt < evt.FailTimes {
		//直接返回一个error
		return fmt.Errorf("simulated kafka consume failure, attempt=%d failTimes=%d", evt.Attempt, evt.FailTimes)
	}

	//设置消费成功
	if err := h.store.MarkKafkaConsumed(evt); err != nil {
		logc.Errorf(ctx, "mark kafka consumed failed: %v", err)
	}

	logc.Infof(ctx, "spec11 kafka message consumed: eventId=%s attempt=%d", evt.EventID, evt.Attempt)
	return nil
}

// OnError 是 go-queue 的错误回调：发生异常时，会调用此方法，所以上面抛出error的时候，就到这儿了
// - 未到上限：回发主 topic（Attempt +1）
// - 达到上限：投递到 DLQ topic
func (h *MainHandler) OnError(ctx context.Context, msg kafka.Message, err error) {
	var evt common.KafkaEvent
	// 反序列化消息体，获取事件详情以便后续处理
	if uerr := json.Unmarshal(msg.Value, &evt); uerr != nil {
		logc.Errorf(ctx, "decode kafka message failed in error handler: %v", uerr)
		return
	}

	// 分支 1：重试逻辑 - 若当前尝试次数未达到上限，则重新投递回主 Topic
	if evt.Attempt < h.retryMax {
		next := evt
		next.Attempt++ // 递增尝试次数

		body, merr := json.Marshal(next)
		if merr != nil {
			logc.Errorf(ctx, "marshal retry kafka event failed: %v", merr)
			return
		}

		// 将更新后的事件重新发布到主 Topic，触发下一次消费尝试
		if perr := h.pusher.PushWithKey(ctx, next.EventID, string(body)); perr != nil {
			logc.Errorf(ctx, "republish retry kafka event failed: %v", perr)
			return
		}

		// 记录重试状态到存储
		if serr := h.store.MarkKafkaRetry(evt, next.Attempt, err.Error()); serr != nil {
			logc.Errorf(ctx, "mark kafka retry failed: %v", serr)
		}
		return
	}

	// 分支 2：死信队列 (DLQ) 逻辑 - 若已达到最大重试次数，则转入死信队列
	// 将原始消息投递到 DLQ Topic，避免无限重试阻塞队列
	if perr := h.dlqPusher.PushWithKey(ctx, evt.EventID, string(msg.Value)); perr != nil {
		logc.Errorf(ctx, "publish kafka dlq failed: %v", perr)
		return
	}

	// 记录死信状态到存储
	if serr := h.store.MarkKafkaDlq(evt, err.Error()); serr != nil {
		logc.Errorf(ctx, "mark kafka dlq failed: %v", serr)
	}
}

// DlqHandler 负责消费 DLQ topic，仅做状态标记与日志展示。
type DlqHandler struct {
	store *common.Store
}

// NewDlqHandler 创建 DLQ handler。
func NewDlqHandler(store *common.Store) *DlqHandler {
	return &DlqHandler{store: store}
}

// Consume 是 DLQ topic 的消费入口。
func (h *DlqHandler) Consume(ctx context.Context, key, value string) error {
	var evt common.KafkaEvent
	if err := json.Unmarshal([]byte(value), &evt); err != nil {
		return err
	}

	if err := h.store.MarkKafkaDlqReceived(evt); err != nil {
		logc.Errorf(ctx, "mark kafka dlq received failed: %v", err)
	}

	logx.Infof("spec11 kafka dlq message observed: eventId=%s", evt.EventID)
	return nil
}
