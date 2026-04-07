package internal

import "github.com/zeromicro/go-queue/dq"

// Config 是 Beanstalkd delay consumer 的运行配置。
type Config struct {
	Delay dq.DqConf
	// RetryDelaySeconds 控制失败后重投的延迟时间。
	RetryDelaySeconds int64 `json:",default=3"`
}
