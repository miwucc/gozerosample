package config

import "github.com/zeromicro/go-zero/core/logx"

// Config 是 spec12 定时任务的运行配置。
// 这份配置既能用于本地手动执行，也能用于 K8s Job/CronJob。
type Config struct {
	Log logx.LogConf
	Job JobConf
}

// JobConf 只保留教学演示需要的最小字段。
type JobConf struct {
	Name          string `json:",default=spec12-print-demo"`
	ShardTotal    int    `json:",default=4"`
	ShardIndex    int    `json:",default=0"`
	SleepSeconds  int    `json:",default=2"`
	SimulateError bool   `json:",default=false"`
	Verbose       bool   `json:",default=true"`
}
