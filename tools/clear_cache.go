package main

import (
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func main() {
	// 连接 Redis
	rds := redis.MustNewRedis(redis.RedisConf{
		Host: "127.0.0.1:6379",
		Type: "node",
	})

	// 查找所有 ordercenter-api 相关的键
	keys, err := rds.Keys("ordercenter-api:*")
	if err != nil {
		fmt.Printf("查询键失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 个缓存键:\n", len(keys))
	for _, key := range keys {
		fmt.Printf("  - %s\n", key)
	}

	// 删除所有键
	if len(keys) > 0 {
		deleted, err := rds.Del(keys...)
		if err != nil {
			fmt.Printf("删除键失败: %v\n", err)
			return
		}
		fmt.Printf("\n成功删除 %d 个缓存键\n", deleted)
	} else {
		fmt.Println("\n没有找到需要删除的缓存键")
	}

	// 同时清理旧的 order: 前缀的键
	oldKeys, err := rds.Keys("order:*")
	if err == nil && len(oldKeys) > 0 {
		fmt.Printf("\n找到 %d 个旧格式缓存键:\n", len(oldKeys))
		for _, key := range oldKeys {
			fmt.Printf("  - %s\n", key)
		}
		deleted, err := rds.Del(oldKeys...)
		if err != nil {
			fmt.Printf("删除旧键失败: %v\n", err)
		} else {
			fmt.Printf("成功删除 %d 个旧缓存键\n", deleted)
		}
	}

	fmt.Println("\n缓存清理完成！")
}
