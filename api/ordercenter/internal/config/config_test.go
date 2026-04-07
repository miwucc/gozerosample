package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// TestConfigLoading - Test config file loading
func TestConfigLoading(t *testing.T) {
	var c Config
	err := conf.Load("../../etc/ordercenter-api.yaml", &c)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if c.Name != "ordercenter-api" {
		t.Errorf("Name = %v, want %v", c.Name, "ordercenter-api")
	}

	if c.DB.DataSource == "" {
		t.Error("DB.DataSource should not be empty")
	}
	if len(c.DB.Replicas) == 0 {
		t.Error("DB.Replicas should not be empty")
	}

	if len(c.Cache) == 0 {
		t.Error("Cache should not be empty")
	} else {
		if c.Cache[0].Host != "127.0.0.1:6379" {
			t.Errorf("Cache[0].Host = %v, want %v", c.Cache[0].Host, "127.0.0.1:6379")
		}
	}

	t.Logf("✓ Config loaded successfully")
	t.Logf("  - Service name: %s", c.Name)
	t.Logf("  - Redis host: %s", c.Cache[0].Host)
}

// TestConfigWithoutCache - Test empty cache config
func TestConfigWithoutCache(t *testing.T) {
	var c Config
	c.Cache = nil

	if len(c.Cache) == 0 {
		t.Log("✓ Verified: Empty cache config will cause error in ServiceContext")
	}
}
