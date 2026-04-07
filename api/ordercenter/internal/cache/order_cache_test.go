package cache

import (
	"testing"
)

// TestOrderCacheKeyFormat 测试订单缓存 key 格式
func TestOrderCacheKeyFormat(t *testing.T) {
	expectedStatKey := "biz:order:count:stat"
	if statCacheKey != expectedStatKey {
		t.Errorf("statCacheKey = %v, want %v", statCacheKey, expectedStatKey)
	}
	t.Logf("✓ statCacheKey: %s", statCacheKey)

	userId := int64(123)
	expectedListKey := "biz:order:list:user:123"
	gotListKey := orderListKey(userId)
	if gotListKey != expectedListKey {
		t.Errorf("orderListKey(%d) = %v, want %v", userId, gotListKey, expectedListKey)
	}
	t.Logf("✓ orderListKey(%d): %s", userId, gotListKey)
}

// TestOrderCacheCreation 测试 OrderCache 创建
func TestOrderCacheCreation(t *testing.T) {
	cache := NewOrderCache(nil, nil)
	if cache == nil {
		t.Error("NewOrderCache should return non-nil instance")
	}
	t.Log("✓ OrderCache created successfully")
}
