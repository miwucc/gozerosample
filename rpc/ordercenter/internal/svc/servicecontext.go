package svc

import (
	"os"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/model"
	"gozerosample/rpc/ordercenter/internal/config"
)

type ServiceContext struct {
	Config     config.Config
	OrderModel model.OrderModel
	Instance   string
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DataSource)
	instance := c.InstanceName
	// 生产环境优先使用环境变量注入，兼容 k8s / docker / 本地直接运行：
	// 1) INSTANCE_NAME: 显式指定（推荐）
	// 2) POD_NAME: k8s Downward API 注入
	// 3) HOSTNAME: docker/主机默认
	// 4) ListenOn: 最终兜底
	if instance == "" {
		instance = strings.TrimSpace(os.Getenv("INSTANCE_NAME"))
	}
	if instance == "" {
		instance = strings.TrimSpace(os.Getenv("POD_NAME"))
	}
	if instance == "" {
		instance = strings.TrimSpace(os.Getenv("HOSTNAME"))
	}
	if instance == "" {
		instance = c.ListenOn
	}
	return &ServiceContext{
		Config:     c,
		OrderModel: model.NewOrderModel(conn, c.Cache),
		Instance:   instance,
	}
}
