package metrics

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// CacheMetrics 缓存监控指标
// 使用原子操作保证并发安全
type CacheMetrics struct {
	// 命中次数
	hits uint64

	// 未命中次数
	misses uint64

	// 错误次数
	errors uint64

	// 总延迟（毫秒）
	latencyMs uint64

	// 操作计数（用于准确计算平均延迟）
	operationCount uint64

	// Prometheus 指标（可选，如果启用）
	promHitCounter    prometheus.Counter
	promMissCounter   prometheus.Counter
	promErrorCounter  prometheus.Counter
	promLatencyHist   prometheus.Histogram
	promEnabled       bool
	promMu            sync.RWMutex
}

// MetricsOption 配置选项
type MetricsOption func(*CacheMetrics)

// WithPrometheusMetrics 启用 Prometheus 指标
func WithPrometheusMetrics(namespace, subsystem string) MetricsOption {
	return func(m *CacheMetrics) {
		m.promEnabled = true
		m.promHitCounter = prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "cache_hits_total",
				Help:      "Total number of cache hits",
			},
		)
		m.promMissCounter = prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "cache_misses_total",
				Help:      "Total number of cache misses",
			},
		)
		m.promErrorCounter = prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "cache_errors_total",
				Help:      "Total number of cache errors",
			},
		)
		m.promLatencyHist = prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "cache_latency_seconds",
				Help:      "Cache operation latency in seconds",
				Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1},
			},
		)

		// 注册指标（使用 Register 而不是 MustRegister，避免重复注册 panic）
		// 如果已经注册过，会返回错误但不会 panic
		_ = prometheus.Register(m.promHitCounter)
		_ = prometheus.Register(m.promMissCounter)
		_ = prometheus.Register(m.promErrorCounter)
		_ = prometheus.Register(m.promLatencyHist)
	}
}

// NewCacheMetrics 创建缓存指标实例
func NewCacheMetrics(opts ...MetricsOption) *CacheMetrics {
	m := &CacheMetrics{}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// RecordHit 记录缓存命中
func (m *CacheMetrics) RecordHit() {
	atomic.AddUint64(&m.hits, 1)
	if m.promEnabled {
		m.promHitCounter.Inc()
	}
}

// RecordMiss 记录缓存未命中
func (m *CacheMetrics) RecordMiss() {
	atomic.AddUint64(&m.misses, 1)
	if m.promEnabled {
		m.promMissCounter.Inc()
	}
}

// RecordError 记录缓存错误
func (m *CacheMetrics) RecordError() {
	atomic.AddUint64(&m.errors, 1)
	if m.promEnabled {
		m.promErrorCounter.Inc()
	}
}

// RecordLatency 记录缓存操作延迟
func (m *CacheMetrics) RecordLatency(d time.Duration) {
	atomic.AddUint64(&m.latencyMs, uint64(d.Milliseconds()))
	atomic.AddUint64(&m.operationCount, 1)
	if m.promEnabled {
		m.promLatencyHist.Observe(d.Seconds())
	}
}

// GetHitCount 获取命中次数
func (m *CacheMetrics) GetHitCount() uint64 {
	return atomic.LoadUint64(&m.hits)
}

// GetMissCount 获取未命中次数
func (m *CacheMetrics) GetMissCount() uint64 {
	return atomic.LoadUint64(&m.misses)
}

// GetErrorCount 获取错误次数
func (m *CacheMetrics) GetErrorCount() uint64 {
	return atomic.LoadUint64(&m.errors)
}

// GetLatencyMs 获取总延迟（毫秒）
func (m *CacheMetrics) GetLatencyMs() uint64 {
	return atomic.LoadUint64(&m.latencyMs)
}

// GetHitRate 获取缓存命中率
func (m *CacheMetrics) GetHitRate() float64 {
	total := m.GetHitCount() + m.GetMissCount()
	if total == 0 {
		return 0
	}
	return float64(m.GetHitCount()) / float64(total)
}

// GetAvgLatencyMs 获取平均延迟（毫秒）
// 使用总操作数而不是 hits+misses，更准确地反映所有操作的平均延迟
func (m *CacheMetrics) GetAvgLatencyMs() float64 {
	total := atomic.LoadUint64(&m.operationCount)
	if total == 0 {
		return 0
	}
	return float64(m.GetLatencyMs()) / float64(total)
}

// Stats 返回当前统计信息
func (m *CacheMetrics) Stats() Stats {
	return Stats{
		Hits:        m.GetHitCount(),
		Misses:      m.GetMissCount(),
		Errors:      m.GetErrorCount(),
		Total:       m.GetHitCount() + m.GetMissCount(),
		HitRate:     m.GetHitRate(),
		AvgLatency:  m.GetAvgLatencyMs(),
	}
}

// Reset 重置所有指标
// 注意：此方法只重置内存指标，不会重置 Prometheus 指标
// Prometheus 的 Counter 是单调递增的，不应该被重置
func (m *CacheMetrics) Reset() {
	atomic.StoreUint64(&m.hits, 0)
	atomic.StoreUint64(&m.misses, 0)
	atomic.StoreUint64(&m.errors, 0)
	atomic.StoreUint64(&m.latencyMs, 0)
	atomic.StoreUint64(&m.operationCount, 0)
}

// Stats 统计信息结构
type Stats struct {
	Hits       uint64  // 命中次数
	Misses     uint64  // 未命中次数
	Errors     uint64  // 错误次数
	Total      uint64  // 总请求数
	HitRate    float64 // 命中率 (0-1)
	AvgLatency float64 // 平均延迟（毫秒）
}