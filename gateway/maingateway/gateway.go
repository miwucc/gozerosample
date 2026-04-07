package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"gozerosample/gateway/maingateway/internal/config"
	"gozerosample/gateway/maingateway/internal/configsource"
	"gozerosample/gateway/maingateway/internal/processor"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	gatewaypkg "github.com/zeromicro/go-zero/gateway"
)

var configFile = flag.String("f", "etc/main-gateway.yaml", "the config file")
var bootstrapFile = flag.String("bootstrap", "", "bootstrap file for config center")

func main() {
	flag.Parse()

	// 1) 统一加载配置：不传 -bootstrap 走本地文件；传了走配置中心(etcd/nacos)。
	loadResult := mustLoadConfig(*configFile, *bootstrapFile)
	c := loadResult.Config
	applyEnvOverrides(&c)

	// 2) 兼容相对路径 ProtoSets：按“配置来源目录”归一化，避免不同工作目录启动失败。
	resolveProtoSetPaths(&c, loadResult.BaseDir)

	// 3) 用原子变量保存动态 secret，供每个请求读取，避免并发读写竞态。
	secretHolder := &atomic.Value{}
	secretHolder.Store(c.Auth.AccessSecret)

	// 4) 仅在配置中心模式注册监听器：
	//    - Auth.AccessSecret 支持动态更新
	//    - 路由/端口等结构性配置变化仅提示“需重启”
	if loadResult.Configurator != nil {
		applyConfig := func(source string) {
			latest, err := loadResult.Configurator.GetConfig()
			if err != nil {
				logx.Errorf("reload config from config center failed (%s): %v", source, err)
				return
			}

			oldSecret, _ := secretHolder.Load().(string)
			// Debug log for spec10 learning: print old/new secret values to verify runtime updates.
			logx.Infof("config center secret compare (%s): old=%q new=%q", source, oldSecret, latest.Auth.AccessSecret)
			if latest.Auth.AccessSecret != oldSecret {
				secretHolder.Store(latest.Auth.AccessSecret)
				logx.Infof("gateway auth access secret updated from config center (%s): %q -> %q",
					source, oldSecret, latest.Auth.AccessSecret)
			}

			// Current go-zero gateway server does not support hot reload for routes/upstreams.
			// This listener keeps dynamic secrets in sync and notifies other config changes.
			if latest.Host != c.Host || latest.Port != c.Port || len(latest.Upstreams) != len(c.Upstreams) {
				logx.Infof("gateway route/listen config changed in config center, restart required to apply")
			}
		}

		// 监听驱动：配置中心主动通知。
		loadResult.Configurator.AddListener(func() {
			logx.Infof("config center change callback triggered")
			applyConfig("listener")
		})

	}

	// 5) 构建 go-zero gateway server。
	server := gatewaypkg.MustNewServer(
		c.GatewayConf,
		// 每次请求动态读取 secret，保证配置中心变更后 JWT 衍生逻辑可即时感知。
		gatewaypkg.WithHeaderProcessor(processor.BuildMetadataProcessorWithSecretProvider(func() string {
			v, _ := secretHolder.Load().(string)
			return v
		})),
		gatewaypkg.WithMiddleware(processor.PathRewriteMiddleware()),
	)
	defer server.Stop()

	fmt.Printf("Starting main gateway at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func applyEnvOverrides(c *config.Config) {
	// K8s 发布时通过 Secret 注入 gateway 鉴权密钥。
	if v := strings.TrimSpace(os.Getenv("ACCESS_SECRET")); v != "" {
		c.Auth.AccessSecret = v
	}
}

func resolveProtoSetPaths(c *config.Config, baseDir string) {
	// 将 protoset 相对路径统一解析为绝对路径，避免通过不同目录启动时找不到文件。
	for i := range c.Upstreams {
		for j := range c.Upstreams[i].ProtoSets {
			path := c.Upstreams[i].ProtoSets[j]
			if filepath.IsAbs(path) {
				continue
			}

			c.Upstreams[i].ProtoSets[j] = filepath.Clean(filepath.Join(baseDir, path))
		}
	}
}

func mustLoadConfig(configFile, bootstrapFile string) *configsource.LoadResult {
	// 兼容旧模式：没有 bootstrap 就按 -f 直接加载本地配置。
	if bootstrapFile == "" {
		var c config.Config
		conf.MustLoad(configFile, &c)
		return &configsource.LoadResult{
			Config:  c,
			BaseDir: filepath.Dir(configFile),
		}
	}

	// 新模式：从 bootstrap 指定的配置中心加载。
	result, err := configsource.LoadFromBootstrap(bootstrapFile)
	logx.Must(err)
	return result
}
