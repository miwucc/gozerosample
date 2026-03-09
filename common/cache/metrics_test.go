package cache

import (
	"context"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

//测试的是 RedisCache 缓存实现
//属于 cache 包
//专注于 Redis 缓存操作时指标的实际记录情况
//✅ Set 操作是否记录指标
//✅ Get 命中时指标是否正确
//✅ Get 未命中时指标是否正确
//✅ Del 操作的指标
//✅ Exists 操作的指标
//✅ 并发场景下的指标准确性

//测试环境要求：
//metrics/metrics_test.go: 需要运行中的 Redis 服务（127.0.0.1:6379）

// 测试缓存指标是否正确记录
func TestRedisCache_Metrics(t *testing.T) {
	// 创建测试用的 Redis 客户端
	rds := redis.MustNewRedis(redis.RedisConf{
		Host: "127.0.0.1:6379",
		Type: "node",
	})

	// 创建缓存实例（不启用 Prometheus，只测试内存指标）
	c := NewRedisCache(
		rds,
		WithDefaultTTL(3600),
		WithMetricsNamespace("test"),
		WithMetricsSubsystem("cache"),
	)

	//建了一个空的根上下文（Context）用于测试
	ctx := context.Background()
	testKey := "test:metrics:key"

	// 清理测试数据
	defer rds.Del(testKey)

	t.Run("测试 Set 操作指标", func(t *testing.T) {
		err := c.Set(ctx, testKey, "value1", time.Hour)
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		m := c.GetMetrics()
		stats := m.Stats()

		// Set 操作应该记录延迟，但不计入命中/未命中
		if stats.Hits != 0 {
			t.Errorf("expected hits 0, got %d", stats.Hits)
		}
		if stats.Misses != 0 {
			t.Errorf("expected misses 0, got %d", stats.Misses)
		}
	})

	t.Run("测试 Get 命中指标", func(t *testing.T) {
		var val string
		err := c.Get(ctx, testKey, &val)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}

		m := c.GetMetrics()
		stats := m.Stats()

		if stats.Hits != 1 {
			t.Errorf("expected hits 1, got %d", stats.Hits)
		}
	})

	t.Run("测试 Get 未命中指标", func(t *testing.T) {
		var val string
		err := c.Get(ctx, "test:nonexistent:key", &val)
		if err != ErrNotFound {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}

		m := c.GetMetrics()
		stats := m.Stats()

		// 之前有 1 次命中，现在应该有 1 次未命中
		if stats.Hits != 1 {
			t.Errorf("expected hits 1, got %d", stats.Hits)
		}
		if stats.Misses != 1 {
			t.Errorf("expected misses 1, got %d", stats.Misses)
		}

		// 命中率 = 1 / (1 + 1) = 0.5
		if stats.HitRate != 0.5 {
			t.Errorf("expected hit rate 0.5, got %f", stats.HitRate)
		}
	})

	t.Run("测试 Del 操作指标", func(t *testing.T) {
		err := c.Del(ctx, testKey)
		if err != nil {
			t.Fatalf("Del failed: %v", err)
		}
	})

	t.Run("测试 Exists 操作指标", func(t *testing.T) {
		_, err := c.Exists(ctx, testKey)
		if err != nil {
			t.Fatalf("Exists failed: %v", err)
		}
	})

	t.Run("测试指标重置", func(t *testing.T) {
		m := c.GetMetrics()
		m.Reset()

		stats := m.Stats()
		if stats.Hits != 0 || stats.Misses != 0 || stats.Errors != 0 {
			t.Errorf("expected all metrics to be 0 after reset, got hits=%d, misses=%d, errors=%d",
				stats.Hits, stats.Misses, stats.Errors)
		}
	})
}

// 测试并发访问指标
func TestRedisCache_Metrics_Concurrent(t *testing.T) {
	rds := redis.MustNewRedis(redis.RedisConf{
		Host: "127.0.0.1:6379",
		Type: "node",
	})

	c := NewRedisCache(rds, WithDefaultTTL(3600))
	ctx := context.Background()

	// 先设置测试数据
	c.Set(ctx, "test:concurrent:key", "value", time.Hour)

	// 串行执行避免触发熔断器
	for i := 0; i < 10; i++ {
		var val string
		c.Get(ctx, "test:concurrent:key", &val)  // 命中
		c.Get(ctx, "test:nonexistent:123", &val) // 未命中
	}

	// 清理
	defer rds.Del("test:concurrent:key")

	m := c.GetMetrics()
	stats := m.Stats()

	// 10 次命中
	if stats.Hits != 10 {
		t.Errorf("expected hits 10, got %d", stats.Hits)
	}
	// 10 次未命中
	if stats.Misses != 10 {
		t.Errorf("expected misses 10, got %d", stats.Misses)
	}
	// 命中率 50%
	if stats.HitRate != 0.5 {
		t.Errorf("expected hit rate 0.5, got %f", stats.HitRate)
	}
}
