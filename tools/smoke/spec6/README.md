# spec6 手动冒烟说明

## 1. 前置启动

确保 `api/usercenter` 已启动，并且使用的是本项目当前的日志配置：

1. `Log.Mode: file`
2. 代码里同时 `AddWriter(os.Stdout)`，因此会同时输出到文件和 console
3. 日志目录默认是 `logs/usercenter-api`

## 2. GoLand HTTP Client 手动冒烟

打开并按顺序执行：

`tools/smoke/spec6/spec6-smoke.http`

建议重点观察以下日志文件：

1. `logs/usercenter-api/access.log`
2. `logs/usercenter-api/error.log`
3. `logs/usercenter-api/slow.log`

## 3. 自动化冒烟

```bash
./scripts/smoke_spec6.sh
```

## 4. 这次演示覆盖了什么

1. `logx` 的普通日志与结构化日志
2. `logc` 的上下文日志
3. `Sensitive` 脱敏机制
4. `NewLessLogger` 限频日志
5. `Slowf` 慢日志
6. 文件输出与 console 双输出

## 5. 验证重点

1. 响应体里的 `maskedPhone` 和 `maskedEmail` 必须是脱敏后的值
2. `access.log` 中要能看到全局字段 `service=usercenter-api`
3. `error.log` 中 `LessLogger` 的样例消息只能出现 1 次
4. `slow.log` 中要能看到 `spec6 logx slow path` 和 `spec6 logc slow path`
