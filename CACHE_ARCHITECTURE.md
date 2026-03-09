# Redis 缓存层架构说明

## 整体架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                         HTTP 请求                                │
│                  GET /orders/1                                   │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│                    Handler 层（路由层）                           │
│              queryorderhandler.go                                │
│              - 接收 HTTP 请求                                     │
│              - 参数解析和验证                                      │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│                    Logic 层（业务逻辑层）                          │
│              queryorderlogic.go                                  │
│              - 调用 OrderCache.GetOrder()                        │
│              - 不关心缓存实现细节                                  │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│              业务缓存层（Business Cache Layer）                   │
│              api/ordercenter/internal/cache/order_cache.go       │
│                                                                   │
│  OrderCache {                                                    │
│    - GetOrder(orderId) → *Order                                 │
│    - InvalidateOrder(orderId)                                    │
│    - GetOrderCountStat() → []*OrderCountStat                    │
│  }                                                               │
│                                                                   │
│  功能：                                                           │
│  ✓ 封装业务级缓存方法                                             │
│  ✓ 管理缓存 Key 命名（order:detail:123）                          │
│  ✓ 设置业务级 TTL（订单 1h，统计 5min）                           │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│              缓存策略层（Cache Strategy Layer）                   │
│              common/cache/strategy/cache_aside.go                │
│                                                                   │
│  CacheAsideStrategy {                                            │
│    - Get(key, loader) → 先查缓存，未命中则调用 loader             │
│    - Delete(key) → 删除缓存                                       │
│  }                                                               │
│                                                                   │
│  Cache-Aside 策略流程：                                           │
│  读：缓存 → 未命中 → 数据库 → 回填缓存                             │
│  写：数据库 → 删除缓存                                             │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│              通用缓存层（Generic Cache Layer）                    │
│              common/cache/redis_cache.go                         │
│                                                                   │
│  RedisCache {                                                    │
│    - Get(key, val)                                              │
│    - Set(key, val, ttl)                                         │
│    - GetWithLoader(key, val, loader, ttl)                       │
│    - Del(keys...)                                               │
│  }                                                               │
│                                                                   │
│  核心功能：                                                        │
│  ✓ 自动序列化/反序列化（JSON）                                     │
│  ✓ 防缓存穿透（空值缓存）                                          │
│  ✓ 防缓存击穿（singleflight）                                     │
│  ✓ 防缓存雪崩（随机 TTL）                                          │
│  ✓ KeyBuilder（统一 Key 生成）                                    │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│              Redis 客户端（go-zero Redis Client）                 │
│              github.com/zeromicro/go-zero/core/stores/redis      │
│                                                                   │
│  功能：                                                           │
│  - 连接池管理                                                     │
│  - 命令执行（GET、SET、DEL 等）                                   │
│  - 错误处理                                                       │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│                      Redis 服务器                                 │
│                   127.0.0.1:6379                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 数据流示例

### 场景 1: 查询订单（缓存命中）

```
1. HTTP 请求: GET /orders/1
   ↓
2. Handler: queryorderhandler.QueryOrder()
   ↓
3. Logic: queryorderlogic.QueryOrder()
   ↓
4. OrderCache: GetOrder(1)
   ↓
5. CacheAsideStrategy: Get("ordercenter-api:order:detail:1", loader)
   ↓
6. RedisCache: Get("ordercenter-api:order:detail:1", &order)
   ↓
7. Redis Client: GET ordercenter-api:order:detail:1
   ↓
8. Redis: 返回 JSON 数据
   ↓
9. RedisCache: 反序列化 JSON → Order 对象
   ↓
10. 返回 Order 对象 → Logic → Handler → HTTP 响应

总耗时: ~2ms
```

### 场景 2: 查询订单（缓存未命中）

```
1. HTTP 请求: GET /orders/1
   ↓
2. Handler → Logic → OrderCache → CacheAsideStrategy
   ↓
3. RedisCache: Get("ordercenter-api:order:detail:1", &order)
   ↓
4. Redis: 返回 Nil（缓存未命中）
   ↓
5. CacheAsideStrategy: 调用 loader 函数
   ↓
6. loader: orderModel.FindOne(ctx, 1)
   ↓
7. MySQL: SELECT * FROM order WHERE id = 1
   ↓
8. 返回 Order 对象
   ↓
9. RedisCache: Set("ordercenter-api:order:detail:1", order, 3600s)
   ↓
10. Redis: SETEX ordercenter-api:order:detail:1 3600 "{...}"
   ↓
11. 返回 Order 对象 → Logic → Handler → HTTP 响应

总耗时: ~50ms（包含数据库查询）
```

### 场景 3: 创建订单（失效缓存）

```
1. HTTP 请求: POST /orders/create
   ↓
2. Handler → Logic: createorderlogic.CreateOrder()
   ↓
3. OrderModel: Insert(order)
   ↓
4. MySQL: INSERT INTO order VALUES (...)
   ↓
5. OrderCache: InvalidateOrderList(userId)
   ↓
6. CacheAsideStrategy: Delete("ordercenter-api:order:list:1001")
   ↓
7. RedisCache: Del("ordercenter-api:order:list:1001")
   ↓
8. Redis: DEL ordercenter-api:order:list:1001
   ↓
9. OrderCache: InvalidateOrderCountStat()
   ↓
10. Redis: DEL ordercenter-api:order:count:stat
   ↓
11. 返回成功响应

总耗时: ~30ms
```

## 防缓存问题机制

### 1. 防缓存穿透（Cache Penetration）

**问题：** 查询不存在的数据，每次都打到数据库

**解决方案：** 空值缓存

```go
// 数据库查询返回 nil
if data == nil && rc.opts.EnableNullCache {
    // 缓存空值（短 TTL）
    rc.Set(ctx, key, nil, rc.opts.EmptyTTL) // 60 秒
    return ErrNotFound
}
```

### 2. 防缓存击穿（Cache Breakdown）

**问题：** 热点数据过期，大量请求同时打到数据库

**解决方案：** singleflight 机制

```go
// 同一个 key 同时只有一个请求执行 loader
v, err, _ := rc.sf.Do(key, func() (interface{}, error) {
    // 只有一个请求会执行这里
    return loader(ctx)
})
```

### 3. 防缓存雪崩（Cache Avalanche）

**问题：** 大量缓存同时过期，数据库压力激增

**解决方案：** 随机 TTL

```go
// TTL = 3600s ± 10%
if rc.opts.EnableRandomTTL {
    offset := float64(ttl) * 0.1
    randomOffset := time.Duration(rand.Float64()*offset*2 - offset)
    ttl += randomOffset
}
```

## 缓存 Key 设计

### Key 命名规范

```
{服务名}:{业务模块}:{类型}:{ID}
```

### 示例

| 业务场景 | 缓存 Key | TTL |
|---------|----------|-----|
| 订单详情 | `ordercenter-api:order:detail:123` | 1 小时 |
| 订单列表 | `ordercenter-api:order:list:1001` | 1 小时 |
| 订单统计 | `ordercenter-api:order:count:stat` | 5 分钟 |
| 用户信息 | `ordercenter-api:user:profile:1001` | 1 小时 |

### Key 生成代码

```go
keyBuilder := cache.NewKeyBuilder("ordercenter-api")

// 订单详情
key := keyBuilder.Build("order", "detail", 123)
// 输出: ordercenter-api:order:detail:123

// 订单列表
key := keyBuilder.Build("order", "list", 1001)
// 输出: ordercenter-api:order:list:1001
```

## 配置选项

```go
baseCache := cache.NewRedisCache(
    redisClient,
    cache.WithPrefix("ordercenter-api"),  // 键前缀
    cache.WithDefaultTTL(3600),           // 默认 1 小时
    cache.WithEmptyTTL(60),               // 空值缓存 1 分钟
    cache.WithRandomTTL(true),            // 启用随机 TTL
    cache.WithNullCache(true),            // 启用空值缓存
    cache.WithMetrics(true),              // 启用内存指标（默认启用）
    cache.WithPrometheus(false),          // 启用 Prometheus 导出（默认禁用）
)
```

**配置说明：**
- `EnableMetrics`：控制是否启用内存指标统计（默认 true）
- `EnablePrometheus`：控制是否导出 Prometheus 指标（默认 false）
- 如果只需要内存指标，使用 `WithMetrics(true)`
- 如果需要 Prometheus 集成，使用 `WithPrometheus(true)`


## 扩展点

### 1. 自定义序列化器

```go
type MsgpackSerializer struct{}

func (s *MsgpackSerializer) Marshal(v interface{}) ([]byte, error) {
    return msgpack.Marshal(v)
}

func (s *MsgpackSerializer) Unmarshal(data []byte, v interface{}) error {
    return msgpack.Unmarshal(data, v)
}
```

### 2. 多级缓存

```
L1: 本地内存缓存（ristretto）
  ↓ 未命中
L2: Redis 缓存
  ↓ 未命中
L3: 数据库
```

---

## 监控指标框架

### 架构位置

```
┌─────────────────────────────────────────────────────────────────┐
│              通用缓存层（Generic Cache Layer）                    │
│              common/cache/redis_cache.go                         │
│                                                                   │
│  RedisCache {                                                    │
│    - metrics *CacheMetrics  ← 监控指标集成                        │
│    - Get(key, val)                                              │
│    - Set(key, val, ttl)                                         │
│  }                                                               │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│              监控指标层（Metrics Layer）                          │
│              common/cache/metrics/metrics.go                     │
│                                                                   │
│  CacheMetrics {                                                  │
│    - RecordHit()      // 记录命中                                │
│    - RecordMiss()     // 记录未命中                              │
│    - RecordError()    // 记录错误                                │
│    - RecordLatency()  // 记录延迟                                │
│    - Stats()          // 获取统计信息                            │
│  }                                                               │
│                                                                   │
│  支持两种模式：                                                    │
│  1. 内存模式：仅内存统计（默认启用）                               │
│  2. Prometheus 模式：导出 Prometheus 指标                        │
└─────────────────────────────────────────────────────────────────┘
```

### 指标类型

| 指标 | 类型 | 说明 | 用途 |
|-----|------|------|------|
| `hits` | Counter | 命中次数 | 计算命中率 |
| `misses` | Counter | 未命中次数 | 计算命中率 |
| `errors` | Counter | 错误次数 | 监控异常 |
| `latencyMs` | Gauge | 总延迟 | 计算平均延迟 |

### 核心方法

```go
// metrics/metrics.go

type CacheMetrics struct {
    hits      uint64  // 命中次数
    misses    uint64  // 未命中次数
    errors    uint64  // 错误次数
    latencyMs uint64  // 总延迟（毫秒）
}

// 记录操作
func (m *CacheMetrics) RecordHit()
func (m *CacheMetrics) RecordMiss()
func (m *CacheMetrics) RecordError()
func (m *CacheMetrics) RecordLatency(d time.Duration)

// 获取统计
func (m *CacheMetrics) GetHitCount() uint64
func (m *CacheMetrics) GetMissCount() uint64
func (m *CacheMetrics) GetErrorCount() uint64
func (m *CacheMetrics) GetHitRate() float64
func (m *CacheMetrics) Stats() Stats

// 重置
func (m *CacheMetrics) Reset()
```

### Stats 结构体

```go
type Stats struct {
    Hits       uint64  // 命中次数
    Misses     uint64  // 未命中次数
    Errors     uint64  // 错误次数
    Total      uint64  // 总请求数
    HitRate    float64 // 命中率 (0-1)
    AvgLatency float64 // 平均延迟（毫秒）
}
```

### 使用示例

**1. 内存模式（默认）**

```go
// 创建缓存实例（默认启用内存指标）
cache := cache.NewRedisCache(rds)

// 获取指标
stats := cache.GetMetrics().Stats()
fmt.Printf("命中率: %.2f%%\n", stats.HitRate*100)
fmt.Printf("平均延迟: %.2f ms\n", stats.AvgLatency)
```

**2. Prometheus 模式**

```go
// 创建缓存实例（启用 Prometheus 指标）
cache := cache.NewRedisCache(
    rds,
    cache.WithMetrics(true),                          // 启用内存指标
    cache.WithPrometheus(true),                       // 启用 Prometheus 导出
    cache.WithMetricsNamespace("gozerosample"),
    cache.WithMetricsSubsystem("ordercenter_cache"),
)
```

**配置 go-zero 的 Prometheus 端点：**

在 `api/ordercenter/etc/ordercenter-api.yaml` 中添加：

```yaml
Prometheus:
  Host: 0.0.0.0
  Port: 9091
  Path: /metrics
```

**重要说明：**
- go-zero 框架内置了 Prometheus 支持，会自动暴露 /metrics 端点
- 我们的缓存指标注册到 `prometheus.DefaultRegisterer`
- 因此缓存指标会自动通过 go-zero 的端点暴露
- **无需单独编写代码暴露端点**
- Prometheus 指标使用 `prometheus.Register()` 注册，避免重复注册 panic
- 如果创建多个缓存实例，建议使用不同的 namespace/subsystem
- Prometheus 的 Counter 是单调递增的，Reset() 方法不会重置 Prometheus 指标

### Prometheus 指标

启用 Prometheus 模式后，自动暴露以下指标：

```
# HELP gozerosample_ordercenter_cache_hits_total Total number of cache hits
# TYPE gozerosample_ordercenter_cache_hits_total counter
gozerosample_ordercenter_cache_hits_total 150

# HELP gozerosample_ordercenter_cache_misses_total Total number of cache misses
# TYPE gozerosample_ordercenter_cache_misses_total counter
gozerosample_ordercenter_cache_misses_total 50

# HELP gozerosample_ordercenter_cache_errors_total Total number of cache errors
# TYPE gozerosample_ordercenter_cache_errors_total counter
gozerosample_ordercenter_cache_errors_total 2

# HELP gozerosample_ordercenter_cache_latency_seconds Cache operation latency in seconds
# TYPE gozerosample_ordercenter_cache_latency_seconds histogram
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.001"} 100
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.005"} 150
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.01"} 180
...
```

### 埋点位置

在 `redis_cache.go` 中，各方法自动埋点：

```go
func (rc *RedisCache) Get(ctx context.Context, key string, val interface{}) error {
    start := time.Now()
    defer func() {
        rc.metrics.RecordLatency(time.Since(start))  // 记录延迟
    }()

    data, err := rc.client.Get(key)
    if err != nil {
        if err == redis.Nil {
            rc.metrics.RecordMiss()   // 记录未命中
            return ErrNotFound
        }
        rc.metrics.RecordError()      // 记录错误
        return err
    }

    rc.metrics.RecordHit()            // 记录命中
    return nil
}
```

### 监控告警建议

基于指标可配置以下告警规则：

```yaml
# Prometheus 告警规则示例
groups:
  - name: cache_alerts
    rules:
      # 命中率低于 80%
      - alert: CacheHitRateLow
        expr: |
          rate(gozerosample_ordercenter_cache_hits_total[5m]) /
          (rate(gozerosample_ordercenter_cache_hits_total[5m]) + rate(gozerosample_ordercenter_cache_misses_total[5m]))
          < 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "缓存命中率过低"

      # 错误率过高
      - alert: CacheErrorRateHigh
        expr: |
          rate(gozerosample_ordercenter_cache_errors_total[5m]) /
          (rate(gozerosample_ordercenter_cache_hits_total[5m]) + rate(gozerosample_ordercenter_cache_misses_total[5m]))
          > 0.05
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "缓存错误率过高"

      # 平均延迟过高
      - alert: CacheLatencyHigh
        expr: |
          rate(gozerosample_ordercenter_cache_latency_seconds_sum[5m]) /
          rate(gozerosample_ordercenter_cache_latency_seconds_count[5m])
          > 0.1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "缓存平均延迟超过 100ms"
```

---

## 总结

这套缓存架构的优势：

1. ✅ **分层清晰**：业务层、策略层、通用层职责明确
2. ✅ **易于扩展**：支持多种缓存策略和序列化方式
3. ✅ **生产级特性**：防穿透、防击穿、防雪崩
4. ✅ **监控完善**：内置指标统计，支持 Prometheus 集成
5. ✅ **符合 go-zero 哲学**：显式、可控、高性能
6. ✅ **可复用**：通用层可在多个服务间共享
