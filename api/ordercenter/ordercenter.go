// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"gozerosample/api/ordercenter/internal/config"
	"gozerosample/api/ordercenter/internal/handler"
	"gozerosample/api/ordercenter/internal/svc"
)

var configFile = flag.String("f", "etc/ordercenter-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	applyEnvOverrides(&c)

	// config.go文件中的 rest.RestConf中引用了logx.conf,所以可以直接读取log的相关配置
	// 设置日志配置，增加console打印，这样yaml配置里面配置文件打印，代码同时配置console打印
	logx.MustSetup(c.RestConf.Log)
	logx.AddWriter(logx.NewWriter(os.Stdout))
	logx.AddGlobalFields(
		logx.Field("service", c.Name),
		logx.Field("listenOn", fmt.Sprintf("%s:%d", c.Host, c.Port)),
	)

	// 创建 REST 服务器实例，使用配置文件中定义的 REST 配置
	server := rest.MustNewServer(c.RestConf)
	// 确保在函数退出时停止服务器，释放相关资源
	defer server.Stop()

	// 创建服务上下文，包含配置信息，供处理器使用
	ctx := svc.NewServiceContext(c)
	// 注册所有路由处理器到服务器
	handler.RegisterHandlers(server, ctx)

	//启动日志测试线程
	go startLogTest()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()

}

// 日志测试函数
func startLogTest() {
	// 等待服务器启动
	time.Sleep(2 * time.Second)

	fmt.Println("开始日志测试...")

	// 测试把所有日志都增加一个键值对
	ctx := logx.ContextWithFields(context.Background(), logx.Field("path", "/user/info"))

	// 测试 logc 打印
	// logc 需要带上 context，会将 ctx 中的 traceID 等信息也打印出来，主要用于分布式的情况，方便追踪
	logc.Info(ctx, "hello world，this is the log-c printf", logc.Field("key", "value"))
	logc.Info(ctx, "logc 测试INFO消息 1")
	logc.Error(ctx, "logc 错误ERROR消息", logc.Field("error_code", "500"))

	// 测试 logx 打印
	logx.Info("hello world，this is the log-x printf")
	logx.Info("logx 测试INFO消息 1")
	logx.Error("logx 错误ERROR消息")

	// 无限打印测试，每秒打印一次当前时间，建一个定时器，每隔10秒触发一次。，
	ticker := time.NewTicker(10 * time.Second)
	//延迟在函数结束时确保释放定时器
	defer ticker.Stop()

	//无限循环监听定时器触发打印日志
	for i := 1; ; i++ {
		select {
		//ticker.C 是 Go 语言中 time.Ticker 结构体的一个字段，它是一个只读的 channel，用于接收定时器触发的信号。每当定时器到达指定的时间间隔时，这个 channel 就会接收到一个值。
		//定时器触发
		case <-ticker.C:
			// 使用不同的 context 进行测试，context.Background()是创建一个新的context

			testCtx := logx.ContextWithFields(context.Background(),
				logx.Field("test_trace_id", i),
				logx.Field("timestamp", time.Now().Unix()),
			)

			// 交替使用 logc 和 logx
			if i%2 == 0 {
				//logc要传入context,会发现上面设置的test_trace_id和timestamp会一只带上
				logc.Info(testCtx, "定时 logc 消息",
					logc.Field("count", i),
					logc.Field("type", "even"),
				)
			} else {
				//logx不用传入context，会发现上面设置的test_trace_id和timestamp会一只带上就没有，不会打印context中的附带key信息
				logx.Info("定时 logx 消息",
					logx.Field("count", i),
					logx.Field("type", "odd"),
				)
			}

			// 每10次打印一次总结
			if i%10 == 0 {
				logx.Info(fmt.Sprintf("已打印 %d 条测试日志", i))
			}
		}
	}
}

func applyEnvOverrides(c *config.Config) {
	// K8s 发布时通过 Secret 注入 JWT 共享密钥，避免出现在 ConfigMap 明文中。
	if v := strings.TrimSpace(os.Getenv("ACCESS_SECRET")); v != "" {
		c.Auth.AccessSecret = v
	}
}
