// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/api/ordercenter/internal/cache"
	"gozerosample/api/ordercenter/internal/config"
	"gozerosample/model"
	commonCache "gozerosample/common/cache"
)

// ServiceContext 服务上下文，管理所有依赖资源
type ServiceContext struct {
	Config     config.Config
	OrderModel model.OrderModel
	// Redis 客户端（原始）
	Redis *redis.Redis
	// OrderCache 订单缓存层（业务封装）
	OrderCache *cache.OrderCache
}

func NewServiceContext(c config.Config) *ServiceContext {

	// ✅ 主动测试数据库连接
	db := sqlx.NewMysql(c.DataSource)
	//执行select 1测试连通性
	if err := testDBConnection(db); err != nil {
		logx.Errorf("数据库连接失败: %v", err)
		panic("failed to connect database") // 或 os.Exit(1)
	}

	// 创建 OrderModel
	orderModel := model.NewOrderModel(sqlx.NewMysql(c.DataSource))

	// 创建 Redis 客户端
	rds := redis.MustNewRedis(c.Redis)

	// 测试 Redis 连接
	if err := testRedisConnection(rds); err != nil {
		logx.Errorf("Redis 连接失败: %v", err)
		panic("failed to connect redis")
	}

	// 👇 检查订单业务域缓存前缀配置（必须配置，不配置则报错）
	orderPrefix := c.Cache.Order.KeyPrefix
	if orderPrefix == "" {
		logx.Errorf("缓存配置错误: Cache.Order.KeyPrefix 未配置，必须在配置文件中设置业务域缓存前缀")
		panic("Cache.Order.KeyPrefix is required, please configure it in etc/ordercenter-api.yaml")
	}

	// 创建通用缓存实例（不带前缀，由业务层各自控制）
	baseCache := commonCache.NewRedisCache(
		rds,
		commonCache.WithDefaultTTL(3600),                     // 默认 1 小时
		commonCache.WithEmptyTTL(60),                         // 空值缓存 1 分钟
		commonCache.WithRandomTTL(true),                      // 启用随机 TTL 防雪崩
		commonCache.WithNullCache(true),                      // 启用空值缓存防穿透
		commonCache.WithMetrics(true),                        // 启用内存指标
		commonCache.WithPrometheus(true),                     // 启用 Prometheus 指标导出
		commonCache.WithMetricsNamespace("gozerosample"),     // 指标命名空间
		commonCache.WithMetricsSubsystem("ordercenter_cache"), // 指标子系统
	)

	// 创建订单缓存层（业务封装）
	orderCache := cache.NewOrderCache(baseCache, orderModel, orderPrefix)

	return &ServiceContext{
		Config:     c,
		OrderModel: orderModel,
		Redis:      rds,
		OrderCache: orderCache,
	}
}

// testDBConnection 测试数据库连接
// 在启动时主动测试，避免懒加载导致的延迟发现问题
func testDBConnection(db sqlx.SqlConn) error {
	var count int64
	// 使用最轻量的查询（避免依赖具体表）
	err := db.QueryRowPartial(&count, "SELECT 1")
	return err
}

// testRedisConnection 测试 Redis 连接
// 在启动时主动测试，确保 Redis 可用
func testRedisConnection(rds *redis.Redis) error {
	// 执行 PING 命令测试连通性
	ok := rds.Ping()
	if !ok {
		return fmt.Errorf("redis ping failed")
	}
	return nil
}
