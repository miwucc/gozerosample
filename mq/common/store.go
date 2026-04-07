package common

import (
	"fmt"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Redis 状态键默认保留 24 小时，便于教学时回看消息处理轨迹。
const stateTTLSeconds = 24 * 3600

// Store 封装 spec11 的消息/任务状态持久化逻辑。
// 目标是把“状态记录”从业务 handler 中抽离，保持消费逻辑聚焦在流程控制上。
type Store struct {
	red *redis.Redis
}

// NewStore 创建状态存储对象。
func NewStore(red *redis.Redis) *Store {
	return &Store{red: red}
}

// InitKafkaEvent 在 producer 成功发送后初始化事件状态。
// 状态键 + 历史键都会被创建，后续重试和 DLQ 都在此基础上更新。
func (s *Store) InitKafkaEvent(evt KafkaEvent) error {
	fields := map[string]string{
		"eventId":     evt.EventID,
		"eventType":   evt.EventType,
		"bizId":       evt.BizID,
		"status":      "published",
		"lastAttempt": strconv.FormatInt(evt.Attempt, 10),
		"retryCount":  "0",
		"inDlq":       "0",
		"lastError":   "",
		"updatedAt":   nowText(),
	}
	//Hmset是存的一个hash，所以一个消息存了一个hash+一个历史队列list
	if err := s.red.Hmset(kafkaStateKey(evt.EventID), fields); err != nil {
		return err
	}
	if err := s.red.Expire(kafkaStateKey(evt.EventID), stateTTLSeconds); err != nil {
		return err
	}
	//插入到EVENTID的history list队列中
	if err := s.appendHistory(kafkaHistoryKey(evt.EventID), "published to kafka topic"); err != nil {
		return err
	}
	return nil
}

// MarkKafkaConsuming 记录消费者开始处理消息。
func (s *Store) MarkKafkaConsuming(evt KafkaEvent) error {
	return s.updateKafka(evt.EventID, map[string]string{
		"status":      "consuming",
		"lastAttempt": strconv.FormatInt(evt.Attempt, 10),
		"updatedAt":   nowText(),
	}, fmt.Sprintf("consumer received message, attempt=%d", evt.Attempt))
}

// MarkKafkaConsumed 记录消息处理成功。
func (s *Store) MarkKafkaConsumed(evt KafkaEvent) error {
	return s.updateKafka(evt.EventID, map[string]string{
		"status":      "consumed",
		"lastAttempt": strconv.FormatInt(evt.Attempt, 10),
		"retryCount":  strconv.FormatInt(evt.Attempt, 10),
		"updatedAt":   nowText(),
	}, fmt.Sprintf("message consumed successfully, attempt=%d", evt.Attempt))
}

// MarkKafkaRetry 记录消息失败并进入重试分支。
func (s *Store) MarkKafkaRetry(evt KafkaEvent, nextAttempt int64, reason string) error {
	return s.updateKafka(evt.EventID, map[string]string{
		"status":      "retrying",
		"lastAttempt": strconv.FormatInt(evt.Attempt, 10),
		"retryCount":  strconv.FormatInt(nextAttempt, 10),
		"lastError":   reason,
		"updatedAt":   nowText(),
	}, fmt.Sprintf("consume failed, republish retry attempt=%d, reason=%s", nextAttempt, reason))
}

// MarkKafkaDlq 记录消息重试上限后进入 DLQ。
func (s *Store) MarkKafkaDlq(evt KafkaEvent, reason string) error {
	return s.updateKafka(evt.EventID, map[string]string{
		"status":      "dlq",
		"lastAttempt": strconv.FormatInt(evt.Attempt, 10),
		"retryCount":  strconv.FormatInt(evt.Attempt, 10),
		"inDlq":       "1",
		"lastError":   reason,
		"updatedAt":   nowText(),
	}, fmt.Sprintf("message sent to dlq, reason=%s", reason))
}

// MarkKafkaDlqReceived 记录 DLQ 消费者已观察到该消息。
func (s *Store) MarkKafkaDlqReceived(evt KafkaEvent) error {
	return s.updateKafka(evt.EventID, map[string]string{
		"status":    "dlq_consumed",
		"inDlq":     "1",
		"updatedAt": nowText(),
	}, "dlq consumer received message")
}

// GetKafkaStatus 读取事件状态与最近历史，供查询接口展示。
// 这段代码正在从 Redis 中读取指定 Kafka 事件的完整状态和最近的历史记录：
// Hgetall: 获取该事件的所有状态字段（如状态、重试次数、错误信息等）。
// Lrange: 获取该事件最近的 20 条处理历史记录。
// 获取到的数据随后被组装成 KafkaStatus 结构体返回，通常用于后台查询接口展示消息轨迹。
func (s *Store) GetKafkaStatus(eventID string) (KafkaStatus, error) {
	kv, err := s.red.Hgetall(kafkaStateKey(eventID))
	if err != nil {
		return KafkaStatus{}, err
	}
	history, err := s.red.Lrange(kafkaHistoryKey(eventID), 0, 19)
	if err != nil {
		return KafkaStatus{}, err
	}

	return KafkaStatus{
		EventID:     kv["eventId"],
		EventType:   kv["eventType"],
		BizID:       kv["bizId"],
		Status:      kv["status"],
		LastAttempt: parseInt(kv["lastAttempt"]),
		RetryCount:  parseInt(kv["retryCount"]),
		InDlq:       kv["inDlq"] == "1",
		LastError:   kv["lastError"],
		UpdatedAt:   kv["updatedAt"],
		History:     history,
	}, nil
}

// InitTask 初始化 Beanstalkd 任务状态。
func (s *Store) InitTask(task QueueTask, initialStatus string) error {
	fields := map[string]string{
		"taskId":      task.TaskID,
		"taskType":    task.TaskType,
		"status":      initialStatus,
		"lastAttempt": strconv.FormatInt(task.Attempt, 10),
		"lastError":   "",
		"scheduledAt": FormatMillis(task.ScheduledAtMs),
		"updatedAt":   nowText(),
	}
	if err := s.red.Hmset(taskStateKey(task.TaskID), fields); err != nil {
		return err
	}
	if err := s.red.Expire(taskStateKey(task.TaskID), stateTTLSeconds); err != nil {
		return err
	}
	if err := s.appendHistory(taskHistoryKey(task.TaskID), fmt.Sprintf("task queued, type=%s", task.TaskType)); err != nil {
		return err
	}
	return nil
}

// MarkTaskRunning 记录任务开始执行。
func (s *Store) MarkTaskRunning(task QueueTask) error {
	return s.updateTask(task.TaskID, map[string]string{
		"status":      "running",
		"lastAttempt": strconv.FormatInt(task.Attempt, 10),
		"updatedAt":   nowText(),
	}, fmt.Sprintf("task started, attempt=%d", task.Attempt))
}

// MarkTaskConsumed 记录任务执行成功。
func (s *Store) MarkTaskConsumed(task QueueTask) error {
	return s.updateTask(task.TaskID, map[string]string{
		"status":      "consumed",
		"lastAttempt": strconv.FormatInt(task.Attempt, 10),
		"updatedAt":   nowText(),
	}, fmt.Sprintf("task finished, attempt=%d", task.Attempt))
}

// MarkTaskRetry 记录任务失败并重投（含延时时长）。
func (s *Store) MarkTaskRetry(task QueueTask, nextAttempt int64, reason string, delay time.Duration) error {
	return s.updateTask(task.TaskID, map[string]string{
		"status":      "retrying",
		"lastAttempt": strconv.FormatInt(task.Attempt, 10),
		"lastError":   reason,
		"updatedAt":   nowText(),
	}, fmt.Sprintf("task failed, republish retry attempt=%d delay=%s reason=%s", nextAttempt, delay.String(), reason))
}

// MarkTaskScheduled 记录延时任务的“已调度”状态。
func (s *Store) MarkTaskScheduled(task QueueTask, mode string) error {
	return s.updateTask(task.TaskID, map[string]string{
		"status":      "scheduled",
		"scheduledAt": FormatMillis(task.ScheduledAtMs),
		"updatedAt":   nowText(),
	}, fmt.Sprintf("delay task scheduled by %s", mode))
}

// MarkTaskFailed 记录任务永久失败。
func (s *Store) MarkTaskFailed(task QueueTask, reason string) error {
	return s.updateTask(task.TaskID, map[string]string{
		"status":      "failed",
		"lastAttempt": strconv.FormatInt(task.Attempt, 10),
		"lastError":   reason,
		"updatedAt":   nowText(),
	}, fmt.Sprintf("task failed permanently, reason=%s", reason))
}

// GetTaskStatus 读取任务状态与最近历史，供查询接口展示。
func (s *Store) GetTaskStatus(taskID string) (TaskStatus, error) {
	kv, err := s.red.Hgetall(taskStateKey(taskID))
	if err != nil {
		return TaskStatus{}, err
	}
	history, err := s.red.Lrange(taskHistoryKey(taskID), 0, 19)
	if err != nil {
		return TaskStatus{}, err
	}

	return TaskStatus{
		TaskID:      kv["taskId"],
		TaskType:    kv["taskType"],
		Status:      kv["status"],
		LastAttempt: parseInt(kv["lastAttempt"]),
		LastError:   kv["lastError"],
		ScheduledAt: kv["scheduledAt"],
		UpdatedAt:   kv["updatedAt"],
		History:     history,
	}, nil
}

// updateKafka 统一更新 Kafka hash kv，并追加一条历史记录。
func (s *Store) updateKafka(eventID string, fields map[string]string, history string) error {
	if err := s.red.Hmset(kafkaStateKey(eventID), fields); err != nil {
		return err
	}
	if err := s.red.Expire(kafkaStateKey(eventID), stateTTLSeconds); err != nil {
		return err
	}
	return s.appendHistory(kafkaHistoryKey(eventID), history)
}

// updateTask 统一更新任务状态键，并追加一条历史记录。
func (s *Store) updateTask(taskID string, fields map[string]string, history string) error {
	if err := s.red.Hmset(taskStateKey(taskID), fields); err != nil {
		return err
	}
	if err := s.red.Expire(taskStateKey(taskID), stateTTLSeconds); err != nil {
		return err
	}
	return s.appendHistory(taskHistoryKey(taskID), history)
}

// appendHistory 追加一条带时间戳的历史文本。
func (s *Store) appendHistory(key, line string) error {
	if _, err := s.red.Lpush(key, fmt.Sprintf("%s | %s", nowText(), line)); err != nil {
		return err
	}
	return s.red.Expire(key, stateTTLSeconds)
}

// kafkaStateKey 返回 Kafka 事件状态键。
func kafkaStateKey(eventID string) string {
	return "spec11:kafka:event:" + eventID
}

// kafkaHistoryKey 返回 Kafka 事件历史列表键。
func kafkaHistoryKey(eventID string) string {
	return "spec11:kafka:event:" + eventID + ":history"
}

// taskStateKey 返回任务状态键。
func taskStateKey(taskID string) string {
	return "spec11:dq:task:" + taskID
}

// taskHistoryKey 返回任务历史列表键。
func taskHistoryKey(taskID string) string {
	return "spec11:dq:task:" + taskID + ":history"
}

// parseInt 容错解析字符串整数，解析失败返回 0。
func parseInt(val string) int64 {
	n, _ := strconv.ParseInt(val, 10, 64)
	return n
}

// nowText 返回统一格式的当前时间字符串。
func nowText() string {
	return time.Now().Format(time.DateTime)
}
