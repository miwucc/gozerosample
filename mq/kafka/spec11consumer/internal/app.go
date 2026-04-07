package internal

import (
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"gozerosample/mq/common"
)

// RunKafkaConsumer 启动 Kafka consumer 进程：
// 1) 加载配置
// 2) 创建主 topic 与 DLQ topic 的 pusher
// 3) 注册主消费 handler 与 DLQ handler
// 4) 通过 ServiceGroup 托管生命周期
func RunKafkaConsumer(configFile string) {
	var c Config
	conf.MustLoad(configFile, &c)

	store := common.NewStore(redis.MustNewRedis(c.State))
	mainPusher := kq.NewPusher(c.Main.Brokers, c.Main.Topic, kq.WithSyncPush(), kq.WithAllowAutoTopicCreation())
	dlqPusher := kq.NewPusher(c.Dlq.Brokers, c.Dlq.Topic, kq.WithSyncPush(), kq.WithAllowAutoTopicCreation())

	//这段 defer 代码会在 RunKafkaConsumer 函数返回时执行（无论函数是正常结束还是因 panic 退出）。
	//具体场景包括：
	//group.Start() 阻塞结束（例如接收到停止信号）。
	//函数内部发生未捕获的 panic。
	//它的作用是确保在消费者进程退出前，关闭主队列和死信队列的 Pusher 连接，释放资源。
	defer func() {
		//_ = 表示显式忽略返回值
		_ = mainPusher.Close()
		_ = dlqPusher.Close()
	}()

	//Main Consumer handler消费者处理器
	mainHandler := NewMainHandler(store, c.Retry.MaxRetry, mainPusher, dlqPusher)
	//Dead litter Queue Consumer handler消费者处理器
	dlqHandler := NewDlqHandler(store)

	// 主消费链路发生错误时，交给 OnError 统一处理重试与 DLQ。
	//创建主消费者和死信队列消费者
	//ustNewQueue 的参数设计遵循了 Go 语言中常见的依赖注入和函数式选项模式（Functional Options Pattern）：
	//第二个参数 handler ConsumeHandler (接口)：
	//目的：这是核心的业务逻辑依赖。使用接口是为了解耦，允许用户传入任何实现了 Consume 方法的结构体。这便于测试（可以传入 Mock 对象）和扩展不同的消费逻辑。它是队列运行所必需的核心组件。
	//第三个参数 opts ...QueueOption (函数类型)：
	//目的：这是用于配置可选参数的（如超时时间、队列容量、指标收集等）。
	//为什么不用接口：
	//灵活性：...QueueOption 是变长参数，允许用户传入 0 个、1 个或多个配置项，调用非常简洁（例如 NewQueue(c, h) 或 NewQueue(c, h, WithMaxWait(t), WithCapacity(n))）。
	//默认值处理：内部通过遍历这些函数来修改配置结构体 queueOptions，未传入的选项会自动保持默认值。
	//对比接口：如果第三个参数是接口（例如 Configurator），用户必须实现一个具体的结构体来承载所有配置，即使只想修改一个参数也要实例化整个结构体，代码会变得冗长且不够灵活。
	//总结：第二个参数是核心依赖（用接口实现多态），第三个参数是可选配置（用函数类型实现灵活的链式调用和默认值管理）。两者职责不同，不能互换。
	mainQueue := kq.MustNewQueue(c.Main, mainHandler, kq.WithErrorHandler(mainHandler.OnError))
	dlqQueue := kq.MustNewQueue(c.Dlq, dlqHandler)

	group := service.NewServiceGroup()
	group.Add(mainQueue)
	group.Add(dlqQueue)

	logx.Infof("starting spec11 kafka consumer, topic=%s dlq=%s", c.Main.Topic, c.Dlq.Topic)
	group.Start()
}
