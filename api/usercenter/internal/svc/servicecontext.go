// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"gozerosample/api/usercenter/internal/config"
	"gozerosample/rpc/ordercenter/ordercenterclient"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config         config.Config
	OrderCenterRpc ordercenterclient.OrderCenter
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:         c,
		OrderCenterRpc: ordercenterclient.NewOrderCenter(zrpc.MustNewClient(c.OrderCenterRpc)),
	}
}
