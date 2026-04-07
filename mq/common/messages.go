package common

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

// 本文件定义 spec11 示例里“跨 producer/consumer 复用”的消息模型与常量。
// 放在 mq/common 的目的是避免 API 服务与多个消费者重复维护同一份结构。
const (
	// EventTypeOrderCreated 表示订单创建事件（Kafka 主链路事件）。
	EventTypeOrderCreated = "order.created"

	// TaskTypeDelayCheck 表示延时任务示例（Beanstalkd delay tube）。
	TaskTypeDelayCheck = "delay.check"
)

var idCounter atomic.Uint64

// KafkaEvent 是 Kafka 消息体结构。
// Attempt/FailTimes 用于教学演示“失败重试 -> DLQ”的过程。
type KafkaEvent struct {
	EventID      string `json:"eventId"`
	EventType    string `json:"eventType"`
	BizID        string `json:"bizId"`
	UserID       int64  `json:"userId"`
	OrderCode    string `json:"orderCode"`
	Attempt      int64  `json:"attempt"`
	FailTimes    int64  `json:"failTimes"`
	ProducedAtMs int64  `json:"producedAtMs"`
}

// QueueTask 是 Beanstalkd 延时任务结构。
// ScheduledAtMs 用于记录预计执行时间。
type QueueTask struct {
	TaskID        string `json:"taskId"`
	TaskType      string `json:"taskType"`
	TaskName      string `json:"taskName"`
	Payload       string `json:"payload"`
	Attempt       int64  `json:"attempt"`
	FailTimes     int64  `json:"failTimes"`
	ScheduledAtMs int64  `json:"scheduledAtMs"`
	ProducedAtMs  int64  `json:"producedAtMs"`
}

// KafkaStatus 是对外查询用的 Kafka 状态快照（从 Redis 状态键组装）。
type KafkaStatus struct {
	EventID     string
	EventType   string
	BizID       string
	Status      string
	LastAttempt int64
	RetryCount  int64
	InDlq       bool
	LastError   string
	UpdatedAt   string
	History     []string
}

// TaskStatus 是对外查询用的任务状态快照（从 Redis 状态键组装）。
type TaskStatus struct {
	TaskID      string
	TaskType    string
	Status      string
	LastAttempt int64
	LastError   string
	ScheduledAt string
	UpdatedAt   string
	History     []string
}

// NewMessageID 生成示例消息/任务唯一 ID。
// 这里用于教学演示，生产环境建议接入统一 ID 服务。
func NewMessageID(prefix string) string {
	seq := idCounter.Add(1)
	now := time.Now().UnixNano()
	return fmt.Sprintf("%s-%d-%d-%d", prefix, now, seq, rand.Int63n(1000))
}

// FormatMillis 把毫秒时间戳格式化成可读时间字符串，便于状态查询接口展示。
func FormatMillis(ms int64) string {
	if ms <= 0 {
		return ""
	}

	return time.UnixMilli(ms).Format(time.DateTime)
}
