package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/job/spec12/internal/config"
	"gozerosample/job/spec12/internal/logic"
)

//这段代码定义了一个基于 cobra 的命令行根命令 spec12-job，用于启动 spec12 项目的定时任务演示。
//核心逻辑：
//根命令定义：创建了名为 spec12-job 的根命令，简短描述为 "spec12 go-zero cron job demo"。
//初始化 (init)：
//绑定全局配置文件路径标志 -f/--config，默认指向 job/spec12/etc/spec12-job.yaml。
//注册子命令 print-demo。
//执行入口：ExecuteSpec12JobCommand 负责执行根命令，若出错则退出进程。
//子命令 print-demo：
//配置加载：优先从 YAML 文件加载配置。
//参数覆盖：允许通过命令行参数（如 --job-name, --shard-total 等）覆盖 YAML 中的对应字段，实现灵活配置。
//任务执行：实例化 PrintDemoJobRunner 并运行任务逻辑。

var cfgFile string

// 注册主命令, 编译后执行 go run ./job/spec12 -f job/spec12/etc/spec12-job.yaml --help 会显示usage
var spec12JobRootCommand = &cobra.Command{
	Use:   "spec12-job",
	Short: "spec12 go-zero cron job demo",
}

// init() 函数在 Go 中是包初始化时自动执行的，无需手动调用。这个要保证程序执行前被调用。所以要不放到init方法中
// 要不放在main方法中
// 写在 init() 里（自动执行，推荐）
// 包加载时自动注册，main() 只需调用执行
// 代码更清晰，职责分离
// 为什么推荐用 init()？
// 自动化：不用担心忘记注册命令
// 解耦：main() 只负责启动，不关心命令如何注册
// 约定俗成：Cobra 项目的标准写法
func init() {
	//这行代码为 spec12-job 根命令注册了一个全局持久化标志（Persistent Flag）：
	//标志名称：长名为 --config，短名为 -f。
	//绑定变量：将用户输入的值存储到全局变量 cfgFile 中。
	//默认值：job/spec12/etc/spec12-job.yaml。
	//描述：config file path（配置文件路径）。
	//作用：允许用户在运行任何子命令时，通过 -f 或 --config 参数指定自定义的 YAML 配置文件路径，若不指定则使用默认路径。
	spec12JobRootCommand.PersistentFlags().StringVarP(&cfgFile, "config", "f", "job/spec12/etc/spec12-job.yaml", "config file path")
	//将 print-demo 子命令注册到 spec12-job 根命令中，使其成为可用的子命令。
	spec12JobRootCommand.AddCommand(newPrintDemoJobCommand())
}

// ExecuteSpec12JobCommand 启动 spec12 job 的 cobra 命令入口。
func ExecuteSpec12JobCommand() {
	if err := spec12JobRootCommand.Execute(); err != nil {
		os.Exit(1)
	}
}

/*
*
这段代码创建 print-demo 子命令，功能是：
加载 YAML 配置
用命令行参数（分片、休眠等）覆盖默认配置
执行任务逻辑
实现"配置优先，命令行可选覆盖"的灵活参数机制。
*/
func newPrintDemoJobCommand() *cobra.Command {
	var (
		jobName       string
		shardTotal    int
		shardIndex    int
		sleepSeconds  int
		simulateError bool
		verbose       bool
	)

	cmd := &cobra.Command{
		Use:   "print-demo",
		Short: "run spec12 print demo job",
		//该代码段（RunE 函数）的主要作用是执行 print-demo 子命令的核心业务逻辑，具体流程如下：
		//加载配置：从 YAML 文件加载基础配置并初始化日志。
		//参数覆盖：检测命令行标志是否被显式设置，若是，则用命令行参数覆盖 YAML 中的对应配置项（如任务名称、分片信息、休眠时间等），实现“配置文件为主，命令行为辅”的灵活配置机制。
		//执行任务：使用最终确定的配置实例化 PrintDemoJobRunner 并运行任务
		//返回error，如果没报错则返回nil
		RunE: func(cmd *cobra.Command, args []string) error {
			var c config.Config
			conf.MustLoad(cfgFile, &c)

			// 启动日志配置，便于在本地和 K8s 中统一观察输出。
			logx.MustSetup(c.Log)

			finalJobCfg := c.Job
			// 只有当命令行参数显式传入时才覆盖 yaml，保证默认行为稳定可预测。
			if cmd.Flags().Changed("job-name") {
				finalJobCfg.Name = jobName
			}
			if cmd.Flags().Changed("shard-total") {
				finalJobCfg.ShardTotal = shardTotal
			}
			if cmd.Flags().Changed("shard-index") {
				finalJobCfg.ShardIndex = shardIndex
			}
			if cmd.Flags().Changed("sleep-seconds") {
				finalJobCfg.SleepSeconds = sleepSeconds
			}
			if cmd.Flags().Changed("simulate-error") {
				finalJobCfg.SimulateError = simulateError
			}
			if cmd.Flags().Changed("verbose") {
				finalJobCfg.Verbose = verbose
			}

			printDemoJobRunner := logic.NewPrintDemoJobRunner(context.Background(), finalJobCfg)
			return printDemoJobRunner.RunPrintDemoJob()
		},
	}

	cmd.Flags().StringVar(&jobName, "job-name", "", "job name")
	cmd.Flags().IntVar(&shardTotal, "shard-total", 0, "total shard count")
	cmd.Flags().IntVar(&shardIndex, "shard-index", 0, "current shard index")
	cmd.Flags().IntVar(&sleepSeconds, "sleep-seconds", 0, "seconds to sleep between simulated steps")
	cmd.Flags().BoolVar(&simulateError, "simulate-error", false, "simulate error and exit non-zero")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "enable verbose logs")
	return cmd
}
