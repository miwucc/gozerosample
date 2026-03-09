#!/bin/bash

# 缓存指标查看工具
# 用于快速查看和过滤缓存相关的 Prometheus 指标

METRICS_URL="${METRICS_URL:-http://localhost:9091/metrics}"
CACHE_PREFIX="gozerosample_ordercenter_cache"

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 显示帮助信息
show_help() {
    echo "缓存指标查看工具"
    echo ""
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  all       - 查看所有缓存指标"
    echo "  hits      - 查看命中次数"
    echo "  misses    - 查看未命中次数"
    echo "  errors    - 查看错误次数"
    echo "  latency   - 查看延迟指标"
    echo "  rate      - 计算命中率"
    echo "  summary   - 显示汇总信息"
    echo "  watch     - 实时监控（每2秒刷新）"
    echo ""
    echo "环境变量:"
    echo "  METRICS_URL - Prometheus 指标端点（默认: http://localhost:9091/metrics）"
    echo ""
    echo "示例:"
    echo "  $0 all              # 查看所有缓存指标"
    echo "  $0 rate             # 查看命中率"
    echo "  $0 watch            # 实时监控"
    echo "  METRICS_URL=http://prod:9091/metrics $0 summary"
}

# 获取指标值
get_metric_value() {
    local metric_name=$1
    curl -s $METRICS_URL | grep "^${CACHE_PREFIX}_${metric_name}" | awk '{print $2}'
}

# 查看所有缓存指标
show_all() {
    echo -e "${BLUE}=== 所有缓存指标 ===${NC}"
    curl -s $METRICS_URL | grep "^${CACHE_PREFIX}"
}

# 查看命中次数
show_hits() {
    echo -e "${BLUE}=== 缓存命中次数 ===${NC}"
    curl -s $METRICS_URL | grep "${CACHE_PREFIX}_hits_total"
}

# 查看未命中次数
show_misses() {
    echo -e "${BLUE}=== 缓存未命中次数 ===${NC}"
    curl -s $METRICS_URL | grep "${CACHE_PREFIX}_misses_total"
}

# 查看错误次数
show_errors() {
    echo -e "${BLUE}=== 缓存错误次数 ===${NC}"
    curl -s $METRICS_URL | grep "${CACHE_PREFIX}_errors_total"
}

# 查看延迟指标
show_latency() {
    echo -e "${BLUE}=== 缓存延迟指标 ===${NC}"
    curl -s $METRICS_URL | grep "${CACHE_PREFIX}_latency"
}

# 计算命中率
show_rate() {
    hits=$(get_metric_value "hits_total")
    misses=$(get_metric_value "misses_total")
    errors=$(get_metric_value "errors_total")

    if [ -z "$hits" ] || [ -z "$misses" ]; then
        echo -e "${YELLOW}暂无数据${NC}"
        return
    fi

    total=$((hits + misses))

    if [ $total -eq 0 ]; then
        echo -e "${YELLOW}暂无请求${NC}"
        return
    fi

    rate=$(echo "scale=2; $hits * 100 / $total" | bc)

    echo -e "${BLUE}=== 缓存统计 ===${NC}"
    echo -e "命中次数:   ${GREEN}${hits}${NC}"
    echo -e "未命中次数: ${YELLOW}${misses}${NC}"
    echo -e "错误次数:   ${errors:-0}"
    echo -e "总请求数:   ${total}"
    echo -e "命中率:     ${GREEN}${rate}%${NC}"
}

# 显示汇总信息
show_summary() {
    hits=$(get_metric_value "hits_total")
    misses=$(get_metric_value "misses_total")
    errors=$(get_metric_value "errors_total")

    # 获取延迟信息
    latency_sum=$(curl -s $METRICS_URL | grep "${CACHE_PREFIX}_latency_seconds_sum" | awk '{print $2}')
    latency_count=$(curl -s $METRICS_URL | grep "${CACHE_PREFIX}_latency_seconds_count" | awk '{print $2}')

    echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
    echo -e "${BLUE}║        缓存指标汇总                    ║${NC}"
    echo -e "${BLUE}╚════════════════════════════════════════╝${NC}"
    echo ""

    if [ -z "$hits" ] || [ -z "$misses" ]; then
        echo -e "${YELLOW}暂无数据${NC}"
        return
    fi

    total=$((hits + misses))

    if [ $total -gt 0 ]; then
        rate=$(echo "scale=2; $hits * 100 / $total" | bc)
    else
        rate="0.00"
    fi

    if [ ! -z "$latency_count" ] && [ "$latency_count" != "0" ]; then
        avg_latency=$(echo "scale=2; $latency_sum * 1000 / $latency_count" | bc)
    else
        avg_latency="0.00"
    fi

    echo -e "📊 ${BLUE}请求统计${NC}"
    echo -e "   命中次数:     ${GREEN}${hits}${NC}"
    echo -e "   未命中次数:   ${YELLOW}${misses}${NC}"
    echo -e "   错误次数:     ${errors:-0}"
    echo -e "   总请求数:     ${total}"
    echo ""
    echo -e "🎯 ${BLUE}性能指标${NC}"
    echo -e "   命中率:       ${GREEN}${rate}%${NC}"
    echo -e "   平均延迟:     ${avg_latency} ms"
    echo ""
}

# 实时监控
watch_metrics() {
    echo "实时监控缓存指标（每2秒刷新，按 Ctrl+C 退出）"
    echo ""
    watch -n 2 -c "bash $0 summary"
}

# 主逻辑
case "${1:-summary}" in
    all)
        show_all
        ;;
    hits)
        show_hits
        ;;
    misses)
        show_misses
        ;;
    errors)
        show_errors
        ;;
    latency)
        show_latency
        ;;
    rate)
        show_rate
        ;;
    summary)
        show_summary
        ;;
    watch)
        watch_metrics
        ;;
    -h|--help|help)
        show_help
        ;;
    *)
        echo "未知选项: $1"
        echo ""
        show_help
        exit 1
        ;;
esac
