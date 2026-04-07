// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"gozerosample/api/usercenter/internal/config"
	"gozerosample/api/usercenter/internal/handler"
	"gozerosample/api/usercenter/internal/svc"
)

var configFile = flag.String("f", "etc/usercenter-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	applyEnvOverrides(&c)

	// 生产/学习都统一走文件 + console 双输出，便于本地观察和后续归档。
	//配置里面是配置的文件日志打印
	logx.MustSetup(c.RestConf.Log)
	//这行代码向 go-zero 的全局日志系统添加了一个标准输出（控制台）写入器，这样就可以console和file双输出了
	logx.AddWriter(logx.NewWriter(os.Stdout))
	/**
	这段代码的作用是向 go-zero 的全局日志系统添加固定的上下文字段（Global Fields）。
	具体来说：
	logx.Field("service", c.Name)：在所有后续日志中自动附带服务名称。
	logx.Field("listenOn", ...)：在所有后续日志中自动附带服务监听的地址和端口。
	这样做的目的是无需在每次打印日志时手动传递这些通用信息，便于日志归档、检索和问题排查。
	*/
	logx.AddGlobalFields(
		logx.Field("service", c.Name),
		logx.Field("listenOn", fmt.Sprintf("%s:%d", c.Host, c.Port)),
	)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func applyEnvOverrides(c *config.Config) {
	// K8s 发布时可通过 Secret/Env 覆盖密钥，避免把敏感值硬编码到 ConfigMap。
	if v := strings.TrimSpace(os.Getenv("ACCESS_SECRET")); v != "" {
		c.Auth.AccessSecret = v
	}
	if v := strings.TrimSpace(os.Getenv("REFRESH_SECRET")); v != "" {
		c.Auth.RefreshSecret = v
	}
}
