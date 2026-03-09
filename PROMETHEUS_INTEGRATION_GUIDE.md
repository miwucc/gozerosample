# 缓存指标 Prometheus 集成验证指南

## 📋 概述

本指南说明如何验证缓存指标已正确集成到 go-zero 的 Prometheus 端点。

## ✅ 前提条件

1. Redis 已启动（端口 6379）
2. MySQL 已启动（端口 3306）
3. 已完成代码改进（启用 Prometheus）

## 🔧 配置检查

### 1. 检查配置文件

确认 `api/ordercenter/etc/ordercenter-api.yaml` 中已添加：

```yaml
Prometheus:
  Host: 0.0.0.0
  Port: 9091
  Path: /metrics
```

### 2. 检查代码配置

确认 `api/ordercenter/internal/svc/servicecontext.go` 中：

```go
baseCache := commonCache.NewRedisCache(
    rds,
    commonCache.WithMetrics(true),                        // ✓ 启用内存指标
    commonCache.WithPrometheus(true),                     // ✓ 启用 Prometheus
    commonCache.WithMetricsNamespace("gozerosample"),
    commonCache.WithMetricsSubsystem("ordercenter_cache"),
)
```

## 🧪 验证步骤

### 步骤 1：启动服务

```bash
cd api/ordercenter
go run ordercenter.go -f etc/ordercenter-api.yaml
```

**预期输出：**
```
Starting server at 0.0.0.0:8888...
Starting prometheus at 0.0.0.0:9091
```

### 步骤 2：检查 Prometheus 端点

```bash
# 访问 Prometheus 端点
curl http://localhost:9091/metrics
```

**预期输出：** 应该看到 go-zero 框架指标和缓存指标

```
# go-zero 框架指标
http_server_requests_duration_ms_bucket{...}
http_server_requests_code_total{...}

# 缓存指标（初始值为 0）
# HELP gozerosample_ordercenter_cache_hits_total Total number of cache hits
# TYPE gozerosample_ordercenter_cache_hits_total counter
gozerosample_ordercenter_cache_hits_total 0

# HELP gozerosample_ordercenter_cache_misses_total Total number of cache misses
# TYPE gozerosample_ordercenter_cache_misses_total counter
gozerosample_ordercenter_cache_misses_total 0

# HELP gozerosample_ordercenter_cache_errors_total Total number of cache errors
# TYPE gozerosample_ordercenter_cache_errors_total counter
gozerosample_ordercenter_cache_errors_total 0

# HELP gozerosample_ordercenter_cache_latency_seconds Cache operation latency in seconds
# TYPE gozerosample_ordercenter_cache_latency_seconds histogram
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.001"} 0
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.005"} 0
...
```

### 步骤 3：触发缓存操作

```bash
# 发送多个请求触发缓存
for i in {1..10}; do
    curl http://localhost:8888/orders/1
    sleep 0.1
done
```

### 步骤 4：再次检查指标

```bash
curl http://localhost:9091/metrics | grep gozerosample_ordercenter_cache
```

**预期输出：** 指标值应该增加

```
gozerosample_ordercenter_cache_hits_total 9
gozerosample_ordercenter_cache_misses_total 1
gozerosample_ordercenter_cache_errors_total 0
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.001"} 8
gozerosample_ordercenter_cache_latency_seconds_bucket{le="0.005"} 10
gozerosample_ordercenter_cache_latency_seconds_sum 0.045
gozerosample_ordercenter_cache_latency_seconds_count 10
```

### 步骤 5：计算缓存命中率

```bash
# 使用 PromQL 计算命中率
# 命中率 = hits / (hits + misses)
# 9 / (9 + 1) = 0.9 = 90%
```

## 📊 验证清单

- [ ] Prometheus 端点可访问（http://localhost:9091/metrics）
- [ ] 可以看到 go-zero 框架指标
- [ ] 可以看到缓存指标（hits、misses、errors、latency）
- [ ] 发送请求后，指标值会增加
- [ ] 命中率计算正确（第一次未命中，后续命中）

## 🔍 故障排查

### 问题 1：Prometheus 端点无法访问

```bash
# 检查端口是否被占用
lsof -i :9091

# 检查配置文件是否正确
cat api/ordercenter/etc/ordercenter-api.yaml | grep -A 3 "Prometheus"
```

### 问题 2：看不到缓存指标

**可能原因：**
1. 没有启用 `WithPrometheus(true)`
2. 没有触发任何缓存操作

**解决方案：**
```bash
# 检查代码配置
grep -A 5 "WithPrometheus" api/ordercenter/internal/svc/servicecontext.go

# 发送请求触发缓存
curl http://localhost:8888/orders/1
```

### 问题 3：指标值不增加

**可能原因：**
1. 缓存操作失败
2. Redis 连接问题

**解决方案：**
```bash
# 检查 Redis 连接
redis-cli ping

# 查看服务日志
tail -f logs/ordercenter-api/error.log
```

## 🎯 成功标准

验证成功的标准：

1. ✅ Prometheus 端点可访问
2. ✅ 可以看到缓存指标
3. ✅ 指标值随请求增加
4. ✅ 命中率符合预期（第一次未命中，后续命中）
5. ✅ 延迟指标正常（< 10ms）

## 📝 下一步

验证成功后，可以：

1. **配置 Prometheus 服务器**
   ```yaml
   # prometheus.yml
   scrape_configs:
     - job_name: 'gozerosample'
       static_configs:
         - targets: ['localhost:9091']
   ```

2. **配置 Grafana 仪表板**
   - 导入 go-zero 仪表板模板
   - 添加缓存指标面板

3. **设置告警规则**
   - 命中率低于 80%
   - 错误率高于 5%
   - 延迟超过 100ms

---

**最后更新：** 2026-03-09
**验证状态：** 待验证
