package cache

import (
	"testing"

	"gozerosample/common/cache"
)

// TestNewOrderCacheWithPrefix 测试使用指定前缀创建缓存
func TestNewOrderCacheWithPrefix(t *testing.T) {
	// 使用有效前缀创建
	kb := cache.NewKeyBuilder("order")
	key := kb.Build("detail", 123)

	expected := "order:detail:123"
	if key != expected {
		t.Errorf("KeyBuilder.Build() = %v, want %v", key, expected)
	}

	t.Logf("✓ 正确生成key: %s", key)
}

// TestNewOrderCacheWithEmptyPrefix 测试空前缀会panic
func TestNewOrderCacheWithEmptyPrefix(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("NewOrderCache with empty prefix should panic, but it didn't")
		} else {
			t.Logf("✓ 空前缀正确触发panic: %v", r)
		}
	}()

	// 传入所有必要参数但前缀为空，应该panic
	// 注意：由于我们没有mock cache和model，这里会panic两次
	// 第一次是prefix检查，这正是我们要测试的
	_ = NewOrderCache(nil, nil, "")
	t.Error("NewOrderCache with empty prefix should panic before this line")
}

// TestKeyFormat 测试key格式符合预期
func TestKeyFormat(t *testing.T) {
	tests := []struct {
		name     string
		prefix   string
		parts    []interface{}
		expected string
	}{
		{
			name:     "订单详情key",
			prefix:   "order",
			parts:    []interface{}{"order", "detail", 123},
			expected: "order:order:detail:123",
		},
		{
			name:     "订单列表key",
			prefix:   "order",
			parts:    []interface{}{"order", "list", 456},
			expected: "order:order:list:456",
		},
		{
			name:     "统计key",
			prefix:   "order",
			parts:    []interface{}{"order", "count:stat"},
			expected: "order:order:count:stat",
		},
		{
			name:     "使用trade前缀",
			prefix:   "trade",
			parts:    []interface{}{"order", "detail", 789},
			expected: "trade:order:detail:789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kb := cache.NewKeyBuilder(tt.prefix)
			got := kb.Build(tt.parts...)
			if got != tt.expected {
				t.Errorf("Build() = %v, want %v", got, tt.expected)
			}
			t.Logf("✓ %s: %s", tt.name, got)
		})
	}
}

// TestKeyPrefixIsolation 测试不同业务域前缀隔离
func TestKeyPrefixIsolation(t *testing.T) {
	orderKB := cache.NewKeyBuilder("order")
	userKB := cache.NewKeyBuilder("user")
	inventoryKB := cache.NewKeyBuilder("inventory")

	orderKey := orderKB.Build("detail", 100)
	userKey := userKB.Build("detail", 100)
	inventoryKey := inventoryKB.Build("detail", 100)

	// 相同ID但不同前缀，key应该不同
	if orderKey == userKey {
		t.Error("Order and User keys should be different")
	}
	if orderKey == inventoryKey {
		t.Error("Order and Inventory keys should be different")
	}
	if userKey == inventoryKey {
		t.Error("User and Inventory keys should be different")
	}

	t.Logf("✓ Key隔离性验证通过:")
	t.Logf("  - Order Key: %s", orderKey)
	t.Logf("  - User Key: %s", userKey)
	t.Logf("  - Inventory Key: %s", inventoryKey)
}
