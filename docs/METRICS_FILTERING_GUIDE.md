# Prometheus 指标过滤指南

## 概述

Prometheus 采用**单一端点暴露所有指标**的设计，这是业界标准做法。本文档说明如何高效地查看和过滤特定指标。

## Prometheus 的设计理念

### 为什么是单一端点？

1. **简单性**：Prometheus 服务器只需配置一个抓取目标
2. **原子性**：所有指标在同一时刻采集，保证时间一致性
3. **标准化**：所有 Prometheus 生态工具都遵循这个约定
4. **高效性**：一次 HTTP 请求获取所有指标，减少网络开销

### 指标命名规范

```
<namespace>_<subsystem>_<metric_name>_<unit>

示例：
gozerosample_ordercenter_cache_hits_total
│           │            │     │     │
namespace   subsystem    name  type  unit
```

## 查看特定指标的方法

### 方法 1：命令行过滤（开发/调试）

#### 基本过滤

```bash
# 查看所有指标
curl http://localhost:9091/metrics

# 只看缓存指标（不含注释）
curl -s http://localhost:9091/metrics | grep '^gozerosample_ordercenter_cache'

# 只看缓存指标（含注释说明）
curl -s http://localhost:9091/metrics | grep -E '(^#.*cache|^gozerosample_ordercenter_cache)'
```

#### 按类型过滤

```bash
# 只看命中率相关
curl -s http://localhost:9091/metrics | grep 'cache_hits\|cache_misses'

# 只看延迟指标
curl -s http://localhost:9091/metrics | grep 'cache_latency'

# 只看错误指标
curl -s http://localhost:9091/metrics | grep 'cache_errors'
```

#### 格式化输出

```bash
# 表格形式（更易读）
curl -s http://localhost:9091/metrics | grep '^gozerosample_ordercenter_cache' | column -t

# 只显示指标名和值
curl -s http://localhost:9091/metrics | grep '^gozerosample_ordercenter_cache' | awk '{print $1, $2}'
```

#### 实时监控

```bash
# 每2秒刷新一次
watch -n 2 'curl -s http://localhost:9091/metrics | grep "^gozerosample_ordercenter_cache"'

# 高亮变化
watch -d -n 2 'curl -s http://localhost:9091/metrics | grep "^gozerosample_ordercenter_cache"'
```

### 方法 2：Prometheus 查询（生产环境）

#### 在 Prometheus UI 中查询

访问 `http://prometheus-server:9090/graph`，使用 PromQL：

```promql
# 查询所有缓存指标
{__name__=~"gozerosample_ordercenter_cache.*"}

# 查询特定指标
gozerosample_ordercenter_cache_hits_total

# 计算命中率（5分钟平均）
rate(gozerosample_ordercenter_cache_hits_total[5m]) /
(rate(gozerosample_ordercenter_cache_hits_total[5m]) +
 rate(gozerosample_ordercenter_cache_misses_total[5m]))

# 计算平均延迟
rate(gozerosample_ordercenter_cache_latency_seconds_sum[5m]) /
rate(gozerosample_ordercenter_cache_latency_seconds_count[5m])
```

#### 常用 PromQL 查询

```promql
# 1. 缓存命中率（百分比）
100 * rate(gozerosample_ordercenter_cache_hits_total[5m]) /
(rate(gozerosample_ordercenter_cache_hits_total[5m]) +
 rate(gozerosample_ordercenter_cache_misses_total[5m]))

# 2. 错误率
rate(gozerosample_ordercenter_cache_errors_total[5m]) /
(rate(gozerosample_ordercenter_cache_hits_total[5m]) +
 rate(gozerosample_ordercenter_cache_misses_total[5m]))

# 3. P95 延迟
histogram_quantile(0.95,
  rate(gozerosample_ordercenter_cache_latency_seconds_bucket[5m]))

# 4. P99 延迟
histogram_quantile(0.99,
  rate(gozerosample_ordercenter_cache_latency_seconds_bucket[5m]))

# 5. QPS（每秒请求数）
rate(gozerosample_ordercenter_cache_hits_total[5m]) +
rate(gozerosample_ordercenter_cache_misses_total[5m])
```

### 方法 3：Grafana 仪表板（可视化）

#### 创建缓存监控面板

1. **命中率面板**
   ```promql
   100 * rate(gozerosample_ordercenter_cache_hits_total[5m]) /
   (rate(gozerosample_ordercenter_cache_hits_total[5m]) +
    rate(gozerosample_ordercenter_cache_misses_total[5m]))
   ```

2. **延迟分布面板**
   ```promql
   # P50
   histogram_quantile(0.50, rate(gozerosample_ordercenter_cache_latency_seconds_bucket[5m]))
   # P95
   histogram_quantile(0.95, rate(gozerosample_ordercenter_cache_latency_seconds_bucket[5m]))
   # P99
   histogram_quantile(0.99, rate(gozerosample_ordercenter_cache_latency_seconds_bucket[5m]))
   ```

3. **QPS 面板**
   ```promql
   rate(gozerosample_ordercenter_cache_hits_total[5m]) +
   rate(gozerosample_ordercenter_cache_misses_total[5m])
   ```

### 方法 4：HTTP API 查询

Prometheus 提供 HTTP API 用于程序化查询：

```bash
# 查询即时值
curl 'http://prometheus-server:9090/api/v1/query?query=gozerosample_ordercenter_cache_hits_total'

# 查询时间范围
curl 'http://prometheus-server:9090/api/v1/query_range?query=rate(gozerosample_ordercenter_cache_hits_total[5m])&start=2024-01-01T00:00:00Z&end=2024-01-01T01:00:00Z&step=15s'

# 查询所有缓存指标
curl 'http://prometheus-server:9090/api/v1/label/__name__/values' | jq '.data[] | select(startswith("gozerosample_ordercenter_cache"))'
```

## 高级用法

### 创建自定义过滤脚本

```bash
#!/bin/bash
# cache_metrics.sh - 查看缓存指标的便捷脚本

METRICS_URL="http://localhost:9091/metrics"

case "$1" in
  all)
    curl -s $METRICS_URL | grep '^gozerosample_ordercenter_cache'
    ;;
  hits)
    curl -s $METRICS_URL | grep 'cache_hits_total'
    ;;
  misses)
    curl -s $METRICS_URL | grep 'cache_misses_total'
    ;;
  errors)
    curl -s $METRICS_URL | grep 'cache_errors_total'
    ;;
  latency)
    curl -s $METRICS_URL | grep 'cache_latency'
    ;;
  rate)
    hits=$(curl -s $METRICS_URL | grep '^gozerosample_ordercenter_cache_hits_total' | awk '{print $2}')
    misses=$(curl -s $METRICS_URL | grep '^gozerosample_ordercenter_cache_misses_total' | awk '{print $2}')
    total=$((hits + misses))
    if [ $total -gt 0 ]; then
      rate=$(echo "scale=2; $hits * 100 / $total" | bc)
      echo "命中率: ${rate}%"
    else
      echo "暂无数据"
    fi
    ;;
  *)
    echo "用法: $0 {all|hits|misses|errors|latency|rate}"
    exit 1
    ;;
esac
```

使用方式：
```bash
chmod +x cache_metrics.sh
./cache_metrics.sh all      # 查看所有缓存指标
./cache_metrics.sh rate     # 查看命中率
./cache_metrics.sh latency  # 查看延迟指标
```

## 如果真的需要分离端点？

虽然不推荐，但如果确实需要，可以创建自定义端点：

```go
// 在 main.go 中添加自定义端点
http.HandleFunc("/metrics/cache", func(w http.ResponseWriter, r *http.Request) {
    // 获取所有指标
    metrics := promhttp.Handler()

    // 创建响应记录器
    recorder := httptest.NewRecorder()
    metrics.ServeHTTP(recorder, r)

    // 过滤只返回缓存指标
    lines := strings.Split(recorder.Body.String(), "\n")
    for _, line := range lines {
        if strings.Contains(line, "gozerosample_ordercenter_cache") ||
           strings.HasPrefix(line, "#") {
            fmt.Fprintln(w, line)
        }
    }
})
```

**注意：** 这种做法不符合 Prometheus 标准，会导致：
- Prometheus 服务器需要配置多个抓取目标
- 无法保证指标采集的时间一致性
- 增加维护复杂度

## 最佳实践建议

### 开发环境

使用 `curl + grep` 快速查看：
```bash
curl -s http://localhost:9091/metrics | grep '^gozerosample_ordercenter_cache'
```

### 测试环境

使用 Prometheus UI 进行查询和验证：
```
http://prometheus-server:9090/graph
```

### 生产环境

使用 Grafana 仪表板进行可视化监控：
- 创建专门的缓存监控仪表板
- 配置告警规则
- 设置通知渠道

## 总结

| 场景 | 推荐方法 | 工具 |
|-----|---------|------|
| 快速查看 | curl + grep | 命令行 |
| 开发调试 | curl + grep | 命令行 |
| 临时查询 | PromQL | Prometheus UI |
| 生产监控 | 仪表板 | Grafana |
| 程序化访问 | HTTP API | curl/SDK |
| 告警配置 | PromQL | Prometheus |

**核心原则：** 使用命名空间和标签来组织指标，而不是 URL 路径。这是 Prometheus 的设计哲学，也是业界最佳实践。

---

**参考资料：**
- [Prometheus 最佳实践](https://prometheus.io/docs/practices/naming/)
- [Prometheus 指标类型](https://prometheus.io/docs/concepts/metric_types/)
- [PromQL 查询语言](https://prometheus.io/docs/prometheus/latest/querying/basics/)
