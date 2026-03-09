#!/bin/bash

# 缓存指标监控功能测试脚本
# 用于验证缓存指标统计的准确性

set -e

echo "========================================="
echo "缓存指标监控功能测试"
echo "========================================="
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查 Redis 是否运行
echo "1. 检查 Redis 连接..."
if redis-cli ping > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Redis 连接正常${NC}"
else
    echo -e "${RED}✗ Redis 未运行，请先启动 Redis${NC}"
    exit 1
fi

# 运行单元测试
echo ""
echo "2. 运行指标单元测试..."
cd common/cache/metrics
if go test -v .; then
    echo -e "${GREEN}✓ 指标单元测试通过${NC}"
else
    echo -e "${RED}✗ 指标单元测试失败${NC}"
    exit 1
fi

# 运行集成测试
echo ""
echo "3. 运行缓存集成测试..."
cd ../
if go test -v -run TestRedisCache_Metrics .; then
    echo -e "${GREEN}✓ 缓存集成测试通过${NC}"
else
    echo -e "${RED}✗ 缓存集成测试失败${NC}"
    exit 1
fi

# 运行并发测试
echo ""
echo "4. 运行并发测试..."
if go test -v -run TestRedisCache_Metrics_Concurrent .; then
    echo -e "${GREEN}✓ 并发测试通过${NC}"
else
    echo -e "${RED}✗ 并发测试失败${NC}"
    exit 1
fi

echo ""
echo "========================================="
echo -e "${GREEN}所有测试通过！${NC}"
echo "========================================="
echo ""
echo "下一步："
echo "1. 启动 API 服务: cd api/ordercenter && go run ordercenter.go"
echo "2. 发送测试请求验证指标统计"
echo "3. 查看指标: 在代码中调用 cache.GetMetrics().Stats()"
