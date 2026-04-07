package internal

import (
	"time"

	"github.com/zeromicro/go-queue/dq"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"gozerosample/mq/common"
)

// RunDelayConsumer 创建 Beanstalkd delay consumer 并启动消费者：
// 1) 加载配置
// 2) 创建状态存储与任务处理器
// 3) 创建 delay tube 消费者并启动
func RunDelayConsumer(configFile string) {
	var c Config
	conf.MustLoad(configFile, &c)

	store := common.NewStore(redis.MustNewRedis(c.Delay.Redis))
	handler := NewTaskHandler(
		store,
		dq.NewProducerNode(c.Delay.Beanstalks[0].Endpoint, c.Delay.Beanstalks[0].Tube),
		time.Duration(c.RetryDelaySeconds)*time.Second,
	)

	delayConsumer := dq.NewConsumer(c.Delay)

	// service.NewServiceGroup() 用于统一托管 consumer 生命周期。
	group := service.NewServiceGroup()
	// delay tube：延时任务消费。
	group.Add(service.WithStart(func() {
		delayConsumer.Consume(handler.ConsumeTaskMessage)
	}))

	logx.Infof("starting spec11 dq delay consumer, delayTube=%s", c.Delay.Beanstalks[0].Tube)
	group.Start()
}
