package cache

import "time"

// Options 缓存配置选项
type Options struct {
	// Prefix 缓存键前缀（用于命名空间隔离）
	Prefix string

	// DefaultTTL 默认过期时间
	DefaultTTL time.Duration

	// EmptyTTL 空值缓存过期时间（防止缓存穿透）
	EmptyTTL time.Duration

	// EnableRandomTTL 是否启用随机 TTL（防止缓存雪崩）
	// 启用后，实际 TTL = DefaultTTL ± 10%
	EnableRandomTTL bool

	// EnableMetrics 是否启用监控指标（内存模式）
	EnableMetrics bool

	// EnablePrometheus 是否启用 Prometheus 指标导出
	EnablePrometheus bool

	// EnableNullCache 是否启用空值缓存（防止缓存穿透）
	EnableNullCache bool

	// MetricsNamespace Prometheus 指标命名空间
	MetricsNamespace string

	// MetricsSubsystem Prometheus 指标子系统名
	MetricsSubsystem string
}

// Option 配置函数类型
type Option func(*Options)

// DefaultOptions 返回默认配置
func DefaultOptions() *Options {
	return &Options{
		Prefix:            "",
		DefaultTTL:        3600 * time.Second, // 1小时
		EmptyTTL:          60 * time.Second,   // 1分钟
		EnableRandomTTL:   true,
		EnableMetrics:     true,  // 默认启用内存指标
		EnablePrometheus:  false, // 默认不启用 Prometheus
		EnableNullCache:   true,
		MetricsNamespace:  "gozerosample",
		MetricsSubsystem:  "cache",
	}
}

// WithPrefix 设置缓存键前缀
func WithPrefix(prefix string) Option {
	return func(o *Options) {
		o.Prefix = prefix
	}
}

// WithDefaultTTL 设置默认过期时间
func WithDefaultTTL(ttl time.Duration) Option {
	return func(o *Options) {
		o.DefaultTTL = ttl
	}
}

// WithEmptyTTL 设置空值缓存过期时间
func WithEmptyTTL(ttl time.Duration) Option {
	return func(o *Options) {
		o.EmptyTTL = ttl
	}
}

// WithRandomTTL 启用/禁用随机 TTL
func WithRandomTTL(enable bool) Option {
	return func(o *Options) {
		o.EnableRandomTTL = enable
	}
}

// WithMetrics 启用/禁用监控指标
func WithMetrics(enable bool) Option {
	return func(o *Options) {
		o.EnableMetrics = enable
	}
}

// WithPrometheus 启用/禁用 Prometheus 指标导出
func WithPrometheus(enable bool) Option {
	return func(o *Options) {
		o.EnablePrometheus = enable
	}
}

// WithNullCache 启用/禁用空值缓存
func WithNullCache(enable bool) Option {
	return func(o *Options) {
		o.EnableNullCache = enable
	}
}

// WithMetricsNamespace 设置 Prometheus 指标命名空间
func WithMetricsNamespace(ns string) Option {
	return func(o *Options) {
		o.MetricsNamespace = ns
	}
}

// WithMetricsSubsystem 设置 Prometheus 指标子系统名
func WithMetricsSubsystem(subsystem string) Option {
	return func(o *Options) {
		o.MetricsSubsystem = subsystem
	}
}
