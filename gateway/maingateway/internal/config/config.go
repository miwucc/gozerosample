package config

import "github.com/zeromicro/go-zero/gateway"

type AuthConf struct {
	AccessSecret string
}

// Config is the unified gateway config.
type Config struct {
	gateway.GatewayConf
	Auth AuthConf
}

// BootstrapConfig describes how gateway loads runtime configuration.
// Keep it separate from Config to avoid breaking the existing "-f main-gateway.*.yaml" flow.
type BootstrapConfig struct {
	// Source 决定“从哪里拿运行时配置”。
	// file: 本地文件；etcd/nacos: 配置中心。
	Source       string            `json:",default=file,options=[file,etcd,nacos]"`
	File         FileSourceConf    `json:",optional"`
	Etcd         EtcdSourceConf    `json:",optional"`
	Nacos        NacosSourceConf   `json:",optional"`
	ConfigCenter ConfigCenterFlags `json:",optional"`
}

type FileSourceConf struct {
	Path string `json:",optional"`
}

type EtcdSourceConf struct {
	Hosts []string `json:",optional"`
	Key   string   `json:",optional"`
}

type NacosSourceConf struct {
	Endpoint            string `json:",optional"`
	Namespace           string `json:",optional"`
	Group               string `json:",default=DEFAULT_GROUP"`
	DataID              string `json:",optional"`
	Username            string `json:",default=nacos"`
	Password            string `json:",default=nacos"`
	PollIntervalSeconds int    `json:",default=5"`
	TimeoutMs           int    `json:",default=3000"`
}

type ConfigCenterFlags struct {
	// Type 是配置内容格式（gateway-config.yaml 用的是 yaml）。
	Type string `json:",default=yaml,options=[yaml,json,toml]"`
	// Log 控制 ConfigCenter 是否打印加载与变更日志。
	Log bool `json:",default=true"`
}
