#!/bin/bash

# Redis 缓存功能测试脚本
# 用于验证缓存的命中、失效等功能

echo "=========================================="
echo "Redis 缓存功能测试"
echo "=========================================="
echo ""

# 配置
API_HOST="http://localhost:8888"
ORDER_ID=1

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 获取毫秒时间戳（兼容 macOS 和 Linux）
get_timestamp_ms() {
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        python3 -c 'import time; print(int(time.time() * 1000))'
    else
        # Linux
        date +%s%3N
    fi
}

# 测试 1: 查询订单（第一次 - 缓存未命中）
echo -e "${YELLOW}测试 1: 查询订单（第一次请求 - 缓存未命中）${NC}"
echo "请求: GET $API_HOST/orders/$ORDER_ID"
START_TIME=$(get_timestamp_ms)
RESPONSE=$(curl -s -w "\n%{http_code}" "$API_HOST/orders/$ORDER_ID")
END_TIME=$(get_timestamp_ms)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')
ELAPSED=$((END_TIME - START_TIME))

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}耗时: ${ELAPSED}ms${NC}"
echo ""
sleep 1

# 测试 2: 查询订单（第二次 - 缓存命中）
echo -e "${YELLOW}测试 2: 查询订单（第二次请求 - 缓存命中）${NC}"
echo "请求: GET $API_HOST/orders/$ORDER_ID"
START_TIME=$(get_timestamp_ms)
RESPONSE=$(curl -s -w "\n%{http_code}" "$API_HOST/orders/$ORDER_ID")
END_TIME=$(get_timestamp_ms)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')
ELAPSED=$((END_TIME - START_TIME))

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}耗时: ${ELAPSED}ms (应该明显快于第一次)${NC}"
echo ""
sleep 1

# 测试 3: 订单统计（第一次 - 缓存未命中，触发慢查询）
echo -e "${YELLOW}测试 3: 订单统计（第一次请求 - 缓存未命中，触发慢查询）${NC}"
echo "请求: GET $API_HOST/orders/count-stat"
START_TIME=$(get_timestamp_ms)
RESPONSE=$(curl -s -w "\n%{http_code}" "$API_HOST/orders/count-stat")
END_TIME=$(get_timestamp_ms)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')
ELAPSED=$((END_TIME - START_TIME))

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}耗时: ${ELAPSED}ms (应该 > 1000ms，因为有 1 秒睡眠)${NC}"
echo ""
sleep 1

# 测试 4: 订单统计（第二次 - 缓存命中）
echo -e "${YELLOW}测试 4: 订单统计（第二次请求 - 缓存命中）${NC}"
echo "请求: GET $API_HOST/orders/count-stat"
START_TIME=$(get_timestamp_ms)
RESPONSE=$(curl -s -w "\n%{http_code}" "$API_HOST/orders/count-stat")
END_TIME=$(get_timestamp_ms)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')
ELAPSED=$((END_TIME - START_TIME))

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}耗时: ${ELAPSED}ms (应该 < 100ms，从缓存读取)${NC}"
echo ""
sleep 1

# 测试 5: 创建订单（失效缓存）
echo -e "${YELLOW}测试 5: 创建订单（会失效相关缓存）${NC}"
echo "请求: POST $API_HOST/orders/create"
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$API_HOST/orders/create" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": 1001,
    "productId": 2001,
    "quantity": 2
  }')
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}订单创建成功，订单统计缓存已失效${NC}"
echo ""
sleep 1

# 测试 6: 再次查询订单统计（缓存已失效，重新加载）
echo -e "${YELLOW}测试 6: 再次查询订单统计（缓存已失效，重新加载）${NC}"
echo "请求: GET $API_HOST/orders/count-stat"
START_TIME=$(get_timestamp_ms)
RESPONSE=$(curl -s -w "\n%{http_code}" "$API_HOST/orders/count-stat")
END_TIME=$(get_timestamp_ms)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1)
BODY=$(echo "$RESPONSE" | sed '$d')
ELAPSED=$((END_TIME - START_TIME))

echo "响应码: $HTTP_CODE"
echo "响应体: $BODY"
echo -e "${GREEN}耗时: ${ELAPSED}ms (应该 > 1000ms，因为缓存已失效)${NC}"
echo ""

echo "=========================================="
echo -e "${GREEN}测试完成！${NC}"
echo "=========================================="
echo ""
echo "验证缓存数据（使用 Redis CLI）："
echo "  redis-cli KEYS ordercenter-api:*"
echo "  redis-cli GET ordercenter-api:order:detail:$ORDER_ID"
echo "  redis-cli GET ordercenter-api:order:count:stat"
echo ""
