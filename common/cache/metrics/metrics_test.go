package metrics

import (
	"testing"
	"time"
)

//测试的是 CacheMetrics 结构体本身
//属于 metrics 包
//专注于指标收集和统计逻辑的单元测试
//✅ RecordHit() - 记录命中
//✅ RecordMiss() - 记录未命中
//✅ RecordError() - 记录错误
//✅ RecordLatency() - 记录延迟
//✅ GetHitRate() - 命中率计算
//✅ GetAvgLatencyMs() - 平均延迟计算
//✅ Stats() - 获取统计信息
//✅ Reset() - 重置指标
//✅ ConcurrentAccess - 并发访问测试

//4. 测试环境要求
//metrics_test.go: 无需任何外部服务，纯内存测试

func TestCacheMetrics_RecordHit(t *testing.T) {
	m := NewCacheMetrics()

	// 记录 3 次命中
	m.RecordHit()
	m.RecordHit()
	m.RecordHit()

	if m.GetHitCount() != 3 {
		t.Errorf("expected hit count 3, got %d", m.GetHitCount())
	}
}

func TestCacheMetrics_RecordMiss(t *testing.T) {
	m := NewCacheMetrics()

	// 记录 2 次未命中
	m.RecordMiss()
	m.RecordMiss()

	if m.GetMissCount() != 2 {
		t.Errorf("expected miss count 2, got %d", m.GetMissCount())
	}
}

func TestCacheMetrics_RecordError(t *testing.T) {
	m := NewCacheMetrics()

	// 记录 1 次错误
	m.RecordError()

	if m.GetErrorCount() != 1 {
		t.Errorf("expected error count 1, got %d", m.GetErrorCount())
	}
}

func TestCacheMetrics_RecordLatency(t *testing.T) {
	m := NewCacheMetrics()

	// 记录延迟
	m.RecordLatency(10 * time.Millisecond)
	m.RecordLatency(20 * time.Millisecond)
	m.RecordLatency(30 * time.Millisecond)

	// 总延迟 = 60ms
	if m.GetLatencyMs() != 60 {
		t.Errorf("expected latency 60ms, got %dms", m.GetLatencyMs())
	}
}

func TestCacheMetrics_HitRate(t *testing.T) {
	m := NewCacheMetrics()

	// 3 次命中，1 次未命中
	m.RecordHit()
	m.RecordHit()
	m.RecordHit()
	m.RecordMiss()

	// 命中率 = 3/4 = 0.75
	expectedRate := 0.75
	if m.GetHitRate() != expectedRate {
		t.Errorf("expected hit rate %f, got %f", expectedRate, m.GetHitRate())
	}
}

func TestCacheMetrics_HitRateNoRequests(t *testing.T) {
	m := NewCacheMetrics()

	// 没有请求时，命中率为 0
	if m.GetHitRate() != 0 {
		t.Errorf("expected hit rate 0, got %f", m.GetHitRate())
	}
}

func TestCacheMetrics_AvgLatency(t *testing.T) {
	m := NewCacheMetrics()

	// 记录延迟和命中
	m.RecordLatency(10 * time.Millisecond)
	m.RecordHit()
	m.RecordLatency(20 * time.Millisecond)
	m.RecordHit()

	// 平均延迟 = 30ms / 2 = 15ms
	avgLatency := m.GetAvgLatencyMs()
	if avgLatency != 15 {
		t.Errorf("expected avg latency 15ms, got %fms", avgLatency)
	}
}

func TestCacheMetrics_Stats(t *testing.T) {
	m := NewCacheMetrics()

	// 模拟一些操作
	m.RecordHit()
	m.RecordHit()
	m.RecordHit()
	m.RecordMiss()
	m.RecordMiss()
	m.RecordError()
	m.RecordLatency(10 * time.Millisecond)

	stats := m.Stats()

	if stats.Hits != 3 {
		t.Errorf("expected hits 3, got %d", stats.Hits)
	}
	if stats.Misses != 2 {
		t.Errorf("expected misses 2, got %d", stats.Misses)
	}
	if stats.Errors != 1 {
		t.Errorf("expected errors 1, got %d", stats.Errors)
	}
	if stats.Total != 5 {
		t.Errorf("expected total 5, got %d", stats.Total)
	}
	expectedRate := float64(3) / float64(5)
	if stats.HitRate != expectedRate {
		t.Errorf("expected hit rate %f, got %f", expectedRate, stats.HitRate)
	}
}

func TestCacheMetrics_Reset(t *testing.T) {
	m := NewCacheMetrics()

	// 记录一些数据
	m.RecordHit()
	m.RecordMiss()
	m.RecordError()
	m.RecordLatency(10 * time.Millisecond)

	// 重置
	m.Reset()

	if m.GetHitCount() != 0 {
		t.Errorf("expected hit count 0 after reset, got %d", m.GetHitCount())
	}
	if m.GetMissCount() != 0 {
		t.Errorf("expected miss count 0 after reset, got %d", m.GetMissCount())
	}
	if m.GetErrorCount() != 0 {
		t.Errorf("expected error count 0 after reset, got %d", m.GetErrorCount())
	}
	if m.GetLatencyMs() != 0 {
		t.Errorf("expected latency 0 after reset, got %d", m.GetLatencyMs())
	}
}

func TestCacheMetrics_ConcurrentAccess(t *testing.T) {
	m := NewCacheMetrics()

	// 并发测试
	done := make(chan bool)

	// 启动多个 goroutine 并发记录
	for i := 0; i < 100; i++ {
		go func() {
			m.RecordHit()
			m.RecordMiss()
			m.RecordLatency(time.Millisecond)
			done <- true
		}()
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 100; i++ {
		<-done
	}

	// 验证结果
	if m.GetHitCount() != 100 {
		t.Errorf("expected hit count 100, got %d", m.GetHitCount())
	}
	if m.GetMissCount() != 100 {
		t.Errorf("expected miss count 100, got %d", m.GetMissCount())
	}
}
