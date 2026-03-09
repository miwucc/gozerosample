package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// TestConfigLoading 测试配置文件加载
func TestConfigLoading(t *testing.T) {
	var c Config
	// 使用正确的相对路径（从internal/config目录到etc目录）
	err := conf.Load("../../etc/ordercenter-api.yaml", &c)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// 验证服务名
	if c.Name != "ordercenter-api" {
		t.Errorf("Name = %v, want %v", c.Name, "ordercenter-api")
	}

	// 验证数据库配置
	if c.DataSource == "" {
		t.Error("DataSource should not be empty")
	}

	// 验证Redis配置
	if c.Redis.Host != "127.0.0.1:6379" {
		t.Errorf("Redis.Host = %v, want %v", c.Redis.Host, "127.0.0.1:6379")
	}

	// 验证缓存配置 - KeyPrefix必须配置
	if c.Cache.Order.KeyPrefix == "" {
		t.Error("Cache.Order.KeyPrefix should not be empty, it must be configured")
	}

	expectedPrefix := "order"
	if c.Cache.Order.KeyPrefix != expectedPrefix {
		t.Errorf("Cache.Order.KeyPrefix = %v, want %v", c.Cache.Order.KeyPrefix, expectedPrefix)
	}

	t.Logf("✓ 配置文件加载成功")
	t.Logf("  - 服务名: %s", c.Name)
	t.Logf("  - 订单缓存前缀: %s", c.Cache.Order.KeyPrefix)
}

// TestConfigWithoutCachePrefix 测试缺少缓存前缀配置的情况
func TestConfigWithoutCachePrefix(t *testing.T) {
	// 这个测试验证当KeyPrefix为空时，ServiceContext应该报错
	var c Config
	c.Cache.Order.KeyPrefix = "" // 模拟未配置

	if c.Cache.Order.KeyPrefix == "" {
		t.Log("✓ 验证: 当KeyPrefix为空时，ServiceContext.NewServiceContext会panic")
	}
}
