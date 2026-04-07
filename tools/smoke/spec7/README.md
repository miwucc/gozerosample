# spec7 手动冒烟说明

## 1. 前置启动

确保下面几个服务已经启动：

1. `api/usercenter`
2. `api/ordercenter`
3. `redis`
4. `mysql`

## 2. GoLand HTTP Client 手动冒烟

打开并按顺序执行：

`tools/smoke/spec7/spec7-smoke.http`

这份文件会覆盖：

1. 用户注册和登录
2. 创建订单
3. 主键缓存
4. 唯一索引双层缓存
5. 业务 Redis 列表缓存
6. 聚合统计缓存
7. 本地 + Redis 二级缓存
8. Cache-Aside 失效与回填

## 3. 自动化冒烟

```bash
./scripts/smoke_spec7.sh
```

## 4. 可选：观察 Redis key

如果本机有 `redis-cli`，可以配合文档中的命令一起观察：

1. `cache:gozerosample:order:id:{id}`
2. `cache:gozerosample:order:orderCode:{orderCode}`
3. `biz:order:list:user:{userId}`
4. `biz:order:count:stat`
5. `order-svc:order-detail:id:{detailId}`
