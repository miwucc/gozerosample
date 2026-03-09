# Redis 缓存功能测试指南

## 前置条件

1. **MySQL 已启动**（端口 3306）
2. **Redis 已启动**（端口 6379）
3. **数据库中有测试数据**

## 快速测试步骤

### 1. 修改配置文件

编辑 `api/ordercenter/etc/ordercenter-api.yaml`，修改数据库和 Redis 连接信息：

```yaml
DataSource: root:你的密码@tcp(localhost:3306)/gozerosample?charset=utf8&parseTime=true

Redis:
  Host: 127.0.0.1:6379
  Pass: ""  # 如果有密码，填写密码
  Type: node
```

### 2. 启动服务

```bash
cd api/ordercenter
go run ordercenter.go -f etc/ordercenter-api.yaml
```

**预期输出：**
- 数据库连接成功
- Redis 连接成功
- 服务监听在 `0.0.0.0:8888`

### 3. 运行自动化测试脚本

在项目根目录执行：

```bash
./test_cache.sh
```

**测试内容：**
1. 查询订单（第一次 - 缓存未命中）
2. 查询订单（第二次 - 缓存命中，响应时间显著缩短）
3. 订单统计（第一次 - 触发慢查询，耗时 > 1 秒）
4. 订单统计（第二次 - 缓存命中，耗时 < 100ms）
5. 创建订单（失效相关缓存）
6. 再次查询订单统计（缓存已失效，重新加载）

### 4. 手动测试（可选）

#### 测试 1: 查询订单

```bash
# 第一次请求（缓存未命中）
curl http://localhost:8888/orders/1

# 第二次请求（缓存命中，速度更快）
curl http://localhost:8888/orders/1
```

#### 测试 2: 订单统计

```bash
# 第一次请求（触发慢查询，耗时 > 1 秒）
time curl http://localhost:8888/orders/count-stat

# 第二次请求（从缓存读取，耗时 < 100ms）
time curl http://localhost:8888/orders/count-stat
```

#### 测试 3: 创建订单

```bash
curl -X POST http://localhost:8888/orders/create \
  -H "Content-Type: application/json" \
  -d '{
    "userId": 1001,
    "productId": 2001,
    "quantity": 2
  }'
```

### 5. 验证 Redis 缓存数据

```bash
# 连接 Redis
redis-cli

# 查看所有缓存 Key
KEYS ordercenter-api:*

# 输出示例：
# 1) "ordercenter-api:order:detail:1"
# 2) "ordercenter-api:order:count:stat"

# 查看订单详情缓存
GET ordercenter-api:order:detail:1

# 查看订单统计缓存
GET ordercenter-api:order:count:stat

# 查看 Key 的剩余过期时间（秒）
TTL ordercenter-api:order:detail:1

# 手动删除缓存（测试缓存失效）
DEL ordercenter-api:order:detail:1
```

### 6. 观察日志

查看服务日志，确认缓存逻辑执行：

```bash
# 查看控制台输出
# 或查看日志文件
tail -f logs/ordercenter-api/access.log
tail -f logs/ordercenter-api/slow.log
```

**关键日志：**
- 第一次请求：会看到数据库查询日志
- 第二次请求：直接从缓存返回，无数据库查询
- 慢查询：第一次统计查询会记录到 `slow.log`

## 性能对比

| 操作 | 第一次（无缓存） | 第二次（有缓存） | 性能提升 |
|------|------------------|------------------|----------|
| 查询订单 | ~50ms | ~2ms | **25x** |
| 订单统计 | ~1000ms | ~2ms | **500x** |

## 常见问题

### Q1: 服务启动失败，提示 "failed to connect redis"

**解决方案：**
```bash
# 检查 Redis 是否启动
redis-cli ping
# 应该返回 PONG

# 如果未启动，启动 Redis
redis-server
```

### Q2: 缓存未生效，每次都查询数据库

**解决方案：**
```bash
# 检查 Redis 中是否有缓存数据
redis-cli KEYS ordercenter-api:*

# 如果没有数据，检查配置文件中的 Redis 地址是否正确
cat api/ordercenter/etc/ordercenter-api.yaml | grep -A 3 "Redis:"
```

### Q3: 测试脚本执行失败

**解决方案：**
```bash
# 确保脚本有执行权限
chmod +x test_cache.sh

# 确保服务已启动
curl http://localhost:8888/orders/1
```

## 下一步

缓存功能测试通过后，可以：

1. **性能测试**：使用 Apache Bench 或 wrk 进行压力测试
2. **监控集成**：接入 Prometheus 监控缓存命中率
3. **扩展功能**：实现 Phase 2/3 的高级特性（多级缓存、监控指标等）

---

## 7. 缓存监控指标测试

### 7.1 快速测试（推荐）

使用自动化测试脚本验证所有指标功能：

```bash
# 在项目根目录执行
./test_metrics.sh
```

**测试内容：**
1. ✓ 检查 Redis 连接
2. ✓ 运行指标单元测试（metrics包）
3. ✓ 运行缓存集成测试（redis_cache + metrics）
4. ✓ 运行并发安全测试

### 7.2 单元测试

缓存监控指标模块提供了完整的单元测试，验证指标记录的准确性。

```bash
# 运行指标单元测试，下面命令的意思是以详细模式运行该目录下所有测试文件
cd common/cache/metrics
go test -v .
```

**预期输出：**
```
=== RUN   TestCacheMetrics_RecordHit
--- PASS: TestCacheMetrics_RecordHit (0.00s)
=== RUN   TestCacheMetrics_RecordMiss
--- PASS: TestCacheMetrics_RecordMiss (0.00s)
=== RUN   TestCacheMetrics_RecordError
--- PASS: TestCacheMetrics_RecordError (0.00s)
=== RUN   TestCacheMetrics_RecordLatency
--- PASS: TestCacheMetrics_RecordLatency (0.00s)
=== RUN   TestCacheMetrics_HitRate
--- PASS: TestCacheMetrics_HitRate (0.00s)
=== RUN   TestCacheMetrics_Stats
--- PASS: TestCacheMetrics_Stats (0.00s)
=== RUN   TestCacheMetrics_Reset
--- PASS: TestCacheMetrics_Reset (0.00s)
=== RUN   TestCacheMetrics_ConcurrentAccess
--- PASS: TestCacheMetrics_ConcurrentAccess (0.00s)
PASS
```

### 7.3 集成测试

测试缓存操作是否正确记录指标（需要 Redis 运行）：

```bash
# 运行缓存层集成测试 运行指定测试函数
cd common/cache
go test -v -run TestRedisCache_Metrics .
```

**预期输出：**
```
=== RUN   TestRedisCache_Metrics
=== RUN   TestRedisCache_Metrics/测试_Set_操作指标
=== RUN   TestRedisCache_Metrics/测试_Get_命中指标
=== RUN   TestRedisCache_Metrics/测试_Get_未命中指标
=== RUN   TestRedisCache_Metrics/测试_Del_操作指标
=== RUN   TestRedisCache_Metrics/测试_Exists_操作指标
=== RUN   TestRedisCache_Metrics/测试指标重置
--- PASS: TestRedisCache_Metrics (0.03s)
    --- PASS: TestRedisCache_Metrics/测试_Set_操作指标 (0.00s)
    --- PASS: TestRedisCache_Metrics/测试_Get_命中指标 (0.00s)
    --- PASS: TestRedisCache_Metrics/测试_Get_未命中指标 (0.00s)
    ...
PASS
```

### 7.4 在代码中获取监控指标

**方式1：通过 Cache 接口获取**

```go
// 获取缓存指标
metrics := cache.GetMetrics()
stats := metrics.Stats()

// 输出指标信息
fmt.Printf("命中次数: %d\n", stats.Hits)
fmt.Printf("未命中次数: %d\n", stats.Misses)
fmt.Printf("错误次数: %d\n", stats.Errors)
fmt.Printf("总请求数: %d\n", stats.Total)
fmt.Printf("命中率: %.2f%%\n", stats.HitRate*100)
fmt.Printf("平均延迟: %.2f ms\n", stats.AvgLatency)
```

**方式2：在业务代码中使用**

```go
// 在 Logic 层获取指标
func (l *QueryOrderLogic) QueryOrder(req *types.QueryOrderReq) (*types.QueryOrderResp, error) {
    // 业务逻辑...
    order, err := l.svcCtx.OrderCache.GetOrder(l.ctx, req.OrderId)

    // 获取缓存指标（用于监控或日志）
    metrics := l.svcCtx.BaseCache.GetMetrics()
    stats := metrics.Stats()

    logx.Infof("缓存命中率: %.2f%%, 平均延迟: %.2fms",
        stats.HitRate*100, stats.AvgLatency)

    return &types.QueryOrderResp{Order: order}, nil
}
```

### 7.5 指标 API 说明

| 方法 | 说明 | 返回值 |
|-----|------|--------|
| `RecordHit()` | 记录一次缓存命中 | - |
| `RecordMiss()` | 记录一次缓存未命中 | - |
| `RecordError()` | 记录一次缓存错误 | - |
| `RecordLatency(d)` | 记录操作延迟 | - |
| `GetHitCount()` | 获取命中次数 | uint64 |
| `GetMissCount()` | 获取未命中次数 | uint64 |
| `GetErrorCount()` | 获取错误次数 | uint64 |
| `GetHitRate()` | 获取命中率 | float64 (0-1) |
| `GetAvgLatencyMs()` | 获取平均延迟 | float64 (毫秒) |
| `Stats()` | 获取完整统计信息 | Stats 结构体 |
| `Reset()` | 重置所有指标 | - |

**Stats 结构体：**
```go
type Stats struct {
    Hits       uint64  // 命中次数
    Misses     uint64  // 未命中次数
    Errors     uint64  // 错误次数
    Total      uint64  // 总请求数 (Hits + Misses)
    HitRate    float64 // 命中率 (0-1)
    AvgLatency float64 // 平均延迟（毫秒）
}
```

### 7.6 Prometheus 集成

#### 7.6.1 配置说明

go-zero 框架内置了 Prometheus 支持，无需单独编写代码暴露 /metrics 端点。

**步骤1：在配置文件中启用 Prometheus**

编辑 `api/ordercenter/etc/ordercenter-api.yaml`：

```yaml
# Prometheus 监控配置（可选）
# 启用后，go-zero 会自动暴露 /metrics 端点
Prometheus:
  Host: 0.0.0.0
  Port: 9091
  Path: /metrics
```

**步骤2：在代码中启用缓存 Prometheus 指标**

在 `api/ordercenter/internal/svc/servicecontext.go` 中：

```go
baseCache := commonCache.NewRedisCache(
    rds,
    commonCache.WithMetrics(true),                        // 启用内存指标
    commonCache.WithPrometheus(true),                     // 启用 Prometheus 导出
    commonCache.WithMetricsNamespace("gozerosample"),     // 命名空间
    commonCache.WithMetricsSubsystem("ordercenter_cache"), // 子系统名
)
```

**重要说明：**
- go-zero 使用全局的 `prometheus.DefaultRegisterer`
- 我们的缓存指标也注册到默认 Registry
- 因此缓存指标会自动通过 go-zero 的 /metrics 端点暴露
- **无需单独编写代码暴露端点**

#### 7.6.2 启动服务并验证

```bash
# 1. 启动服务
cd api/ordercenter
go run ordercenter.go -f etc/ordercenter-api.yaml

# 2. 发送一些请求触发缓存操作
for i in {1..10}; do
    curl http://localhost:8888/orders/1
done

# 3. 访问 Prometheus 指标端点
curl http://localhost:9091/metrics
```

#### 7.6.3 暴露的指标

**go-zero 框架指标：**
```
# HTTP 请求相关
http_server_requests_duration_ms_bucket
http_server_requests_duration_ms_sum
http_server_requests_duration_ms_count
http_server_requests_code_total
```

**缓存指标（我们的自定义指标）：**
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

#### 7.6.4 Prometheus 服务器配置

在 Prometheus 配置文件中添加抓取任务：

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'gozerosample-ordercenter'
    static_configs:
      - targets: ['localhost:9091']
    scrape_interval: 15s
```

#### 7.6.5 Grafana 可视化

可以使用以下 PromQL 查询缓存指标：

```promql
# 缓存命中率
rate(gozerosample_ordercenter_cache_hits_total[5m]) /
(rate(gozerosample_ordercenter_cache_hits_total[5m]) +
 rate(gozerosample_ordercenter_cache_misses_total[5m]))

# 平均延迟
rate(gozerosample_ordercenter_cache_latency_seconds_sum[5m]) /
rate(gozerosample_ordercenter_cache_latency_seconds_count[5m])

# 错误率
rate(gozerosample_ordercenter_cache_errors_total[5m]) /
(rate(gozerosample_ordercenter_cache_hits_total[5m]) +
 rate(gozerosample_ordercenter_cache_misses_total[5m]))
```

### 7.7 重要注意事项

1. **Prometheus 注册问题**
   - 使用 `prometheus.Register()` 而不是 `MustRegister()`，避免重复注册 panic
   - 如果创建多个缓存实例，使用不同的 namespace/subsystem

2. **Reset() 方法限制**
   - `Reset()` 只重置内存指标，不会重置 Prometheus 指标
   - Prometheus 的 Counter 是单调递增的，不应该被重置

3. **平均延迟计算**
   - 平均延迟基于所有操作（Get、Set、Del、Exists）
   - 使用总操作数计算，而不仅仅是 hits + misses

4. **并发安全**
   - 所有指标操作使用 atomic 原子操作，保证并发安全
   - 可以在高并发场景下安全使用

### 7.8 性能影响

指标统计对性能的影响极小：
- 内存指标：每次操作增加 ~10ns（原子操作）
- Prometheus 指标：每次操作增加 ~50ns（包含 histogram 记录）
- 总体性能影响 < 0.1%

### 7.9 故障排查

**问题1：指标始终为 0**
```bash
# 检查是否启用了指标
# 确认 WithMetrics(true) 已配置
```

**问题2：Prometheus 指标无法访问**
```bash
# 检查 metrics 端口是否启动
netstat -an | grep 9090

# 检查是否启用了 Prometheus
# 确认 WithPrometheus(true) 已配置
```

**问题3：重复注册 panic**
```bash
# 错误信息：duplicate metrics collector registration attempted
# 解决方案：使用不同的 namespace/subsystem，或只创建一个缓存实例
```

## 参考文档

详细架构说明请查看 `README.md` 第 5 节：Redis 缓存连接
