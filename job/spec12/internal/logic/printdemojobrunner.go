package logic

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/job/spec12/internal/config"
)

// PrintDemoJobRunner 封装一次打印型 job 执行过程。
// 这里不接业务数据库，只做可观察的打印演示。
type PrintDemoJobRunner struct {
	logger logx.Logger
	cfg    config.JobConf
}

// NewPrintDemoJobRunner 创建打印任务执行器。
func NewPrintDemoJobRunner(ctx context.Context, cfg config.JobConf) *PrintDemoJobRunner {
	return &PrintDemoJobRunner{
		logger: logx.WithContext(ctx),
		cfg:    cfg,
	}
}

// RunPrintDemoJob 执行打印任务：
// 1) 打印基础上下文（时间/分片/Pod）
// 2) 模拟处理若干条记录
// 3) 可选模拟失败，便于观察 Job/CronJob 失败行为
func (r *PrintDemoJobRunner) RunPrintDemoJob() error {
	start := time.Now()

	podName := os.Getenv("POD_NAME")
	if podName == "" {
		podName = os.Getenv("HOSTNAME")
	}
	if podName == "" {
		podName = "local-run"
	}

	r.logger.Infof(
		"spec12 job start: name=%s shard=%d/%d pod=%s sleepSeconds=%d simulateError=%v",
		r.cfg.Name,
		r.cfg.ShardIndex,
		r.cfg.ShardTotal,
		podName,
		r.cfg.SleepSeconds,
		r.cfg.SimulateError,
	)

	if err := validateShard(r.cfg.ShardTotal, r.cfg.ShardIndex); err != nil {
		return err
	}

	// 用 3 条模拟记录演示“每个分片正在处理自己的任务”。
	for i := 1; i <= 3; i++ {
		msg := fmt.Sprintf("spec12 processing shard task: shard=%d/%d step=%d", r.cfg.ShardIndex, r.cfg.ShardTotal, i)
		if r.cfg.Verbose {
			r.logger.Info(msg)
		}
		time.Sleep(time.Duration(r.cfg.SleepSeconds) * time.Second)
	}

	if r.cfg.SimulateError {
		r.logger.Error("spec12 simulated error triggered")
		return fmt.Errorf("spec12 simulated error, shard=%d", r.cfg.ShardIndex)
	}

	r.logger.Infof("spec12 job done: name=%s shard=%d/%d elapsed=%s", r.cfg.Name, r.cfg.ShardIndex, r.cfg.ShardTotal, time.Since(start))
	return nil
}

func validateShard(total, index int) error {
	if total <= 0 {
		return fmt.Errorf("invalid shardTotal=%d, must > 0", total)
	}
	if index < 0 || index >= total {
		return fmt.Errorf("invalid shardIndex=%d, must be in [0,%d)", index, total)
	}
	return nil
}
