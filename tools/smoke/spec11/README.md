# spec11 Smoke

本目录用于验证 `spec11` 的 Kafka 与 Beanstalkd 教学示例。

## 文件说明

1. `docker-compose.kafka.yml`
用于本地启动 Kafka、Kafka UI
镜像版本：
`redpanda:v25.3.10`、`kafka-ui:v0.7.2`
架构：
`linux/arm64/v8`（适配 Apple Silicon）

2. `docker-compose.beanstalkd.yml`
用于本地启动 Beanstalkd
镜像版本：
`beanstalkd:1.13-alpine-3.23.2`
架构：
`linux/arm64/v8`（适配 Apple Silicon）

3. `spec11-smoke.http`
用于 Goland HTTP Client 手动触发 Producer 接口并查询状态

4. `scripts/smoke/spec11/start_spec11_stack.sh`
仅启动 spec11 的 Go 进程（不再自动拉镜像/启动基础设施）

5. `scripts/smoke/spec11/stop_spec11_stack.sh`
仅停止 spec11 的 Go 进程（不停止基础设施）

6. `scripts/smoke_spec11.sh`
自动化串行冒烟脚本

7. `scripts/smoke/spec11/start_spec11_infra.sh`
一次性拉取并启动基础设施容器

## 启动步骤

1. 一次性安装并启动基础设施（手动执行）

```bash
./scripts/smoke/spec11/start_spec11_infra.sh
```

2. 确保本机 Redis 已启动（使用你现有的 Redis）

```bash
lsof -iTCP:6379 -sTCP:LISTEN -n -P
```

3. 启动 spec11 Go 进程

```bash
./scripts/smoke/spec11/start_spec11_stack.sh
```

4. 访问 Kafka UI

```text
http://127.0.0.1:8086
```

5. 如需停止

```bash
./scripts/smoke/spec11/stop_spec11_stack.sh
```

说明：
该脚本不会停止 Kafka / Redis / Beanstalkd 基础设施容器。

## 自动冒烟

```bash
./scripts/smoke_spec11.sh
```

说明：
该脚本不会自动启动或停止 Kafka / Redis / Beanstalkd，只会先检查端口是否就绪，不就绪会提示你先手动启动。
请在仓库根目录 `gozerosample` 下执行该命令。

自动冒烟覆盖：

1. Kafka 成功消费
2. Kafka 重试后进入 DLQ，并被 DLQ Consumer 观察到
3. Beanstalkd 延时任务成功执行
4. Beanstalkd 延时任务重试后成功
5. Beanstalkd `At` 调度任务按时执行

## 手动冒烟

打开：

[`spec11-smoke.http`](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec11/spec11-smoke.http)

按顺序执行即可。

重点观察：

1. Kafka 成功消息的状态会变成 `consumed`
2. Kafka 失败消息最终会变成 `dlq_consumed`
3. Beanstalkd 延时任务会先是 `scheduled`，到时间后再变成 `consumed`
4. 延时重试任务的 `History` 中会看到 retry 记录
5. `At` 调度任务会按指定执行时间落到 `consumed`

## 常用观察方式

1. 查看 ordercenter-api 日志

```bash
tail -f /tmp/spec11-smoke/ordercenter-api.log
```

2. 查看 Kafka Consumer 日志

```bash
tail -f /tmp/spec11-smoke/spec11-kafka-consumer.log
```

3. 查看 Delay Consumer 日志

```bash
tail -f /tmp/spec11-smoke/spec11-delay-consumer.log
```

4. 查看 Kafka Topic

使用 Kafka UI：

```text
http://127.0.0.1:8086
```

5. 查看 Beanstalkd Tube 简单统计

```bash
printf 'stats-tube spec11.delay.check\r\nquit\r\n' | nc 127.0.0.1 11300
```

6. 查看 Redis 中的状态 key

```bash
redis-cli KEYS 'spec11:*'
redis-cli HGETALL "spec11:kafka:event:<eventId>"
redis-cli HGETALL "spec11:dq:task:<taskId>"
```
