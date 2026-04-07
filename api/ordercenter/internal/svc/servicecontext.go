// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"time"

	"github.com/zeromicro/go-queue/dq"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/collection"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/core/syncx"
	orderCache "gozerosample/api/ordercenter/internal/cache"
	"gozerosample/api/ordercenter/internal/config"
	"gozerosample/model"
)

// ServiceContext 服务上下文，管理所有依赖资源
type ServiceContext struct {
	Config config.Config

	DBConn sqlx.SqlConn

	OrderModel       model.OrderModel
	OrderDetailModel model.OrderDetailModel

	OrderCache       *orderCache.OrderCache
	OrderDetailCache *orderCache.OrderDetailCache
	LocalCache       *collection.Cache

	Spec11StateRedis  *redis.Redis
	Spec11KafkaPusher *kq.Pusher
	Spec11DelayPusher dq.Producer
}

func NewServiceContext(c config.Config) *ServiceContext {
	//如果不是读写分离，简单的一库配置则是这种
	//conn := sqlx.NewMysql(c.DataSource)

	// 官方读写分离写法：单 Conn 注入，读写由 ctx 上的策略决定。
	// 默认走主库；显式 sqlx.WithReadReplica(ctx) 才会走从库。
	conn := sqlx.MustNewConn(c.DB)

	orderModel := model.NewOrderModel(conn, c.Cache)
	orderDetailModel := model.NewOrderDetailModel(conn)

	bizCache := cache.NewNode(
		redis.MustNewRedis(c.Cache[0].RedisConf),
		syncx.NewSingleFlight(),
		cache.NewStat("ordercenter-biz"),
		model.ErrNotFound,
		cache.WithExpiry(time.Hour),
		cache.WithNotFoundExpiry(time.Minute),
	)

	localCache, err := collection.NewCache(
		5*time.Minute,
		collection.WithLimit(1000),
		collection.WithName("ordercenter-local"),
	)
	if err != nil {
		panic("failed to create local cache: " + err.Error())
	}

	oc := orderCache.NewOrderCache(bizCache, orderModel)
	odc := orderCache.NewOrderDetailCache(bizCache, localCache, orderDetailModel)

	stateRedis := redis.MustNewRedis(c.Spec11.State.Redis)
	//创建kafka生产者
	kafkaPusher := kq.NewPusher(
		c.Spec11.Kafka.Brokers,
		c.Spec11.Kafka.Topic,
		kq.WithSyncPush(),
		kq.WithAllowAutoTopicCreation(),
	)
	//创建 beanstalkd 延时任务生产者
	delayPusher := dq.NewProducerNode(c.Spec11.Dq.Endpoint, c.Spec11.Dq.DelayTube)

	return &ServiceContext{
		Config: c,

		DBConn: conn,

		OrderModel:       orderModel,
		OrderDetailModel: orderDetailModel,

		OrderCache:       oc,
		OrderDetailCache: odc,
		LocalCache:       localCache,

		//用于mq的组件
		Spec11StateRedis:  stateRedis,
		Spec11KafkaPusher: kafkaPusher,
		Spec11DelayPusher: delayPusher,
	}
}
