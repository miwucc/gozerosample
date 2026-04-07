package configsource

import (
	"fmt"
	"path/filepath"
	"strings"

	"gozerosample/gateway/maingateway/internal/config"

	"github.com/zeromicro/go-zero/core/conf"
	configurator "github.com/zeromicro/go-zero/core/configcenter"
	"github.com/zeromicro/go-zero/core/configcenter/subscriber"
)

type LoadResult struct {
	Config       config.Config
	Configurator configurator.Configurator[config.Config]
	BaseDir      string
}

func LoadFromBootstrap(bootstrapFile string) (*LoadResult, error) {
	// 读取 bootstrap：它不是最终网关配置，只是“配置来源路由表”。
	var bc config.BootstrapConfig
	conf.MustLoad(bootstrapFile, &bc)

	baseDir := filepath.Dir(bootstrapFile)
	// 按 source 分流到不同加载器，最终都返回同一个 Config 结构。
	switch strings.ToLower(strings.TrimSpace(bc.Source)) {
	case "", "file":
		return loadFromFile(baseDir, bc)
	case "etcd":
		return loadFromEtcd(baseDir, bc)
	case "nacos":
		return loadFromNacos(baseDir, bc)
	default:
		return nil, fmt.Errorf("unsupported bootstrap source: %s", bc.Source)
	}
}

func loadFromFile(baseDir string, bc config.BootstrapConfig) (*LoadResult, error) {
	// file 模式：直接读取本地 YAML，适合开发和兜底。
	path := strings.TrimSpace(bc.File.Path)
	if path == "" {
		return nil, fmt.Errorf("file.path is required for source=file")
	}

	if !filepath.IsAbs(path) {
		path = filepath.Clean(filepath.Join(baseDir, path))
	}

	var c config.Config
	conf.MustLoad(path, &c)
	return &LoadResult{
		Config:  c,
		BaseDir: filepath.Dir(path),
	}, nil
}

func loadFromEtcd(baseDir string, bc config.BootstrapConfig) (*LoadResult, error) {
	// etcd 模式：复用 go-zero 官方内置 etcd subscriber。
	if len(bc.Etcd.Hosts) == 0 || strings.TrimSpace(bc.Etcd.Key) == "" {
		return nil, fmt.Errorf("etcd.hosts and etcd.key are required for source=etcd")
	}

	sub, err := subscriber.NewEtcdSubscriber(subscriber.EtcdConf{
		Hosts: bc.Etcd.Hosts,
		Key:   bc.Etcd.Key,
	})
	if err != nil {
		return nil, err
	}

	// ConfigCenter 负责把字符串 value 反序列化为结构体 Config，并提供变更监听。
	center, err := configurator.NewConfigCenter[config.Config](configurator.Config{
		Type: bc.ConfigCenter.Type,
		Log:  bc.ConfigCenter.Log,
	}, sub)
	if err != nil {
		return nil, err
	}

	c, err := center.GetConfig()
	if err != nil {
		return nil, err
	}

	return &LoadResult{
		Config:       c,
		Configurator: center,
		BaseDir:      baseDir,
	}, nil
}

func loadFromNacos(baseDir string, bc config.BootstrapConfig) (*LoadResult, error) {
	// nacos 模式：使用本工程自定义 subscriber，再接入 go-zero ConfigCenter 统一解析。
	sub, err := NewNacosSubscriber(NacosConfig{
		Endpoint:            bc.Nacos.Endpoint,
		Namespace:           bc.Nacos.Namespace,
		Group:               bc.Nacos.Group,
		DataID:              bc.Nacos.DataID,
		Username:            bc.Nacos.Username,
		Password:            bc.Nacos.Password,
		PollIntervalSeconds: bc.Nacos.PollIntervalSeconds,
		TimeoutMs:           bc.Nacos.TimeoutMs,
	})
	if err != nil {
		return nil, err
	}

	center, err := configurator.NewConfigCenter[config.Config](configurator.Config{
		Type: bc.ConfigCenter.Type,
		Log:  bc.ConfigCenter.Log,
	}, sub)
	if err != nil {
		return nil, err
	}

	c, err := center.GetConfig()
	if err != nil {
		return nil, err
	}

	return &LoadResult{
		Config:       c,
		Configurator: center,
		BaseDir:      baseDir,
	}, nil
}
