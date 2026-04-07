package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"gozerosample/rpc/ordercenter/internal/config"
	"gozerosample/rpc/ordercenter/internal/interceptor"
	"gozerosample/rpc/ordercenter/internal/server"
	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/ordercenter.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	//把配置文件信息读取到config.Config的变量c中
	conf.MustLoad(*configFile, &c)
	applyEnvOverrides(&c)
	//创建一个ServiceContext
	ctx := svc.NewServiceContext(c)

	// 创建一个新的 gRPC 服务器实例
	// zrpc.MustNewServer 会根据配置创建一个 RPC 服务器
	// 并通过匿名函数注册服务到 gRPC 服务器
	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		// 将订单中心服务注册到 gRPC 服务器
		// RegisterOrderCenterServer 是由 Protobuf 生成的代码，用于注册服务
		// server.NewOrderCenterServer 创建订单中心服务的实现
		ordercenter.RegisterOrderCenterServer(grpcServer, server.NewOrderCenterServer(ctx))

		// 在开发模式或测试模式下启用反射服务
		// 反射服务允许使用 gRPC 客户端工具(如 grpc_cli)检查和调用服务
		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})

	// Custom interceptor chain for spec4:
	// auth first, then structured logging.
	//一元拦截器链注册
	s.AddUnaryInterceptors(
		interceptor.UnaryAuthInterceptor(c.RpcAuth),
		interceptor.UnaryLogInterceptor,
	)
	//流式拦截器链注册
	s.AddStreamInterceptors(
		interceptor.StreamAuthInterceptor(c.RpcAuth),
		interceptor.StreamLogInterceptor,
	)
	// 确保在函数退出时停止服务器
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}

func applyEnvOverrides(c *config.Config) {
	// K8s 发布时通过 Secret 注入 RPC 认证密钥，避免写死在配置文件。
	if v := strings.TrimSpace(os.Getenv("ACCESS_SECRET")); v != "" {
		c.RpcAuth.AccessSecret = v
	}
}
