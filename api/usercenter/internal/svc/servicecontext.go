// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"gozerosample/api/usercenter/internal/config"
	"gozerosample/api/usercenter/internal/idgen"
	"gozerosample/api/usercenter/internal/middleware"
	"gozerosample/model"
	"gozerosample/rpc/ordercenter/ordercenterclient"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config           config.Config
	DBConn           sqlx.SqlConn
	UserModel        model.UserModel
	OrderCenterRpc   ordercenterclient.OrderCenter
	Spec5TokenLimit  rest.Middleware
	Spec5PeriodLimit rest.Middleware
	Snowflake        *idgen.EtcdSnowflake
	SnowflakeErr     error
}

func NewServiceContext(c config.Config) *ServiceContext {
	dbConn := sqlx.MustNewConn(c.DB)
	rateLimitRedis := redis.MustNewRedis(c.Spec5.RateLimit.Redis)
	var snowflake *idgen.EtcdSnowflake
	var snowflakeErr error
	if c.IdGen.Etcd.Enabled {
		snowflake, snowflakeErr = idgen.NewEtcdSnowflake(idgen.Config{
			Enabled:       c.IdGen.Etcd.Enabled,
			Endpoints:     c.IdGen.Etcd.Endpoints,
			DialTimeoutMs: c.IdGen.Etcd.DialTimeoutMs,
			LeaseTTL:      c.IdGen.Etcd.LeaseTTL,
			Prefix:        c.IdGen.Etcd.Prefix,
			WorkerIDBits:  c.IdGen.Etcd.WorkerIDBits,
			SequenceBits:  c.IdGen.Etcd.SequenceBits,
			EpochMs:       c.IdGen.Etcd.EpochMs,
		})
		if snowflakeErr != nil {
			logx.Errorf("init etcd snowflake failed: %v", snowflakeErr)
		}
	}
	tokenLimitMw := middleware.NewSpec5TokenLimitMiddleware(
		c.Spec5.RateLimit.Enabled,
		c.Spec5.RateLimit.Debug,
		c.Spec5.RateLimit.Token.Rate,
		c.Spec5.RateLimit.Token.Burst,
		rateLimitRedis,
		c.Spec5.RateLimit.Token.KeyPrefix,
	)
	periodLimitMw := middleware.NewSpec5PeriodLimitMiddleware(
		c.Spec5.RateLimit.Enabled,
		c.Spec5.RateLimit.Debug,
		c.Spec5.RateLimit.Period.PeriodSeconds,
		c.Spec5.RateLimit.Period.Quota,
		rateLimitRedis,
		c.Spec5.RateLimit.Period.KeyPrefix,
	)
	return &ServiceContext{
		Config:    c,
		DBConn:    dbConn,
		UserModel: model.NewUserModel(dbConn),
		// 自动创建并注册客户端 metadata/log 拦截器。
		// 默认元数据为空，按请求通过 WithCallMeta 动态注入。
		OrderCenterRpc: ordercenterclient.MustNew(
			c.OrderCenterRpc,
			ordercenterclient.Meta{},
		),
		Spec5TokenLimit:  tokenLimitMw.Handle,
		Spec5PeriodLimit: periodLimitMw.Handle,
		Snowflake:    snowflake,
		SnowflakeErr: snowflakeErr,
	}
}
