# spec10 smoke（配置中心教学版）

## 1. 本目录是干什么的

这组脚本和 HTTP 文件用于演示：

1. `gateway/maingateway` 从 `etcd` 读取配置并启动
2. `gateway/maingateway` 从 `Nacos` 读取配置并启动
3. 两种模式下网关 HTTP -> HTTP、HTTP -> gRPC 链路都可用

对应章节文档：

- [10-配置中心.md](/Users/miwucc/GolandProjects/gozerosample/docs/10-配置中心.md)

## 2. 文件说明

1. 配置模板  
   [gateway-config.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/gateway-config.yaml)  
   这是“真正发布到配置中心”的网关配置内容。
2. 发布到 etcd  
   [publish_etcd_config.sh](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/publish_etcd_config.sh)
3. 发布到 Nacos  
   [publish_nacos_config.sh](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/publish_nacos_config.sh)
4. 自动冒烟  
   [smoke_spec10.sh](/Users/miwucc/GolandProjects/gozerosample/scripts/smoke_spec10.sh)
5. 手动冒烟（GoLand HTTP Client）  
   [spec10-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/spec10-smoke.http)

## 3. 前置服务

请先启动：

1. `api/usercenter`（`127.0.0.1:8889`）
2. `api/ordercenter`（`127.0.0.1:8888`）
3. `rpc/ordercenter`（`127.0.0.1:8080`）
4. `etcd`（`127.0.0.1:2379`）
5. `nacos`（`http://127.0.0.1:8848/nacos`，`nacos/nacos`）

## 4. 一键自动冒烟（推荐先跑）

```bash
chmod +x tools/smoke/spec10/publish_etcd_config.sh
chmod +x tools/smoke/spec10/publish_nacos_config.sh
chmod +x scripts/smoke_spec10.sh

./scripts/smoke_spec10.sh
```

可以用下面命令来查询etcd中的key和value：
```bash
etcdctl --endpoints=127.0.0.1:2379 get "" --prefix --keys-only
etcdctl --endpoints=127.0.0.1:2379 get /gozerosample/config/gateway/maingateway/local
```

脚本流程：

1. 把 `gateway-config.yaml` 发布到 etcd
2. 用 `-bootstrap ...bootstrap.etcd.yaml` 启动网关并验证
3. 停掉网关
4. 把 `gateway-config.yaml` 发布到 Nacos
5. 用 `-bootstrap ...bootstrap.nacos.yaml` 启动网关并验证
6. 再次停掉网关

验证点：

1. 网关健康检查 `http://127.0.0.1:9095/healthz`
2. 网关登录接口 `POST /api/usercenter/auth/login`
3. 网关 gRPC 映射接口 `POST /api/rpc/ordercenter/ping`

额外演示点（已内置在脚本）：

1. 在 etcd 模式下修改 `Auth.AccessSecret`，重启网关后验证请求会从成功变失败，再恢复成功
2. 在 Nacos 模式下重复同样演示（同样使用重启网关做确定性验证）

这一步就是“正在使用配置中心配置”的直接证据。

## 5. 手动教学流程（etcd）

### 5.1 发布配置

```bash
./tools/smoke/spec10/publish_etcd_config.sh
```

默认 key：

1. `/gozerosample/config/gateway/maingateway/local`

查看发布结果：

```bash
etcdctl --endpoints=127.0.0.1:2379 get /gozerosample/config/gateway/maingateway/local
```

### 5.2 启动网关

```bash
go run gateway/maingateway/gateway.go -bootstrap gateway/maingateway/etc/main-gateway.bootstrap.etcd.yaml
```

### 5.3 手动验证（按顺序）

1. 在 GoLand 打开 [spec10-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/spec10-smoke.http)
2. 执行 A 段第 1、2、3 步（基础链路）
3. 预期：登录成功，gRPC ping 成功，健康检查成功
4. 执行 B 段第 4 步（先确认当前 200）
5. 在终端把 `gateway-config.yaml` 的 `Auth.AccessSecret` 改成错误值并重新发布（etcd）  
   命令：`./tools/smoke/spec10/publish_etcd_config.sh`
6. 重启网关（仍用 etcd bootstrap 启动）
7. 回到 GoLand 执行 B 段第 5、6 步
8. 预期：B 段第 6 步返回非 200（证明配置中心变更已影响网关行为）
9. 把 `Auth.AccessSecret` 改回原值并再次发布（etcd）
10. 再次重启网关（仍用 etcd bootstrap）
11. 执行 B 段第 7、8 步
12. 预期：B 段第 8 步恢复 200

## 6. 手动教学流程（Nacos）

### 6.1 发布配置

```bash
./tools/smoke/spec10/publish_nacos_config.sh
```

默认发布目标：

1. Endpoint: `http://127.0.0.1:8848`
2. Namespace: `public`（空字符串）
3. Group: `DEFAULT_GROUP`
4. DataID: `gozerosample.gateway.maingateway.local.yaml`

### 6.2 启动网关

```bash
go run gateway/maingateway/gateway.go -bootstrap gateway/maingateway/etc/main-gateway.bootstrap.nacos.yaml
```

### 6.3 手动验证（按顺序）

1. 在 Nacos 控制台确认 dataId 内容已发布
2. 在 GoLand 打开 [spec10-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/spec10-smoke.http)
3. 执行 A 段第 1、2、3 步（基础链路）
4. 执行 B 段第 4 步（先确认当前 200）
5. 在终端把 `gateway-config.yaml` 的 `Auth.AccessSecret` 改成错误值并重新发布（nacos）  
   命令：`./tools/smoke/spec10/publish_nacos_config.sh`
6. 重启网关（仍用 nacos bootstrap 启动）
7. 执行 B 段第 5、6 步
8. 预期：B 段第 6 步返回非 200
9. 把 `Auth.AccessSecret` 改回原值并再次发布（nacos）
10. 再次重启网关（仍用 nacos bootstrap）
11. 执行 B 段第 7、8 步
12. 预期：B 段第 8 步恢复 200

## 7. 动态更新实验（建议做）

实验目标：理解“配置中心变更后，重启网关即可确定性生效”。

步骤：

1. 先正常启动网关（etcd 或 Nacos 任意一种）
2. 修改 [gateway-config.yaml](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/gateway-config.yaml) 的 `Auth.AccessSecret`
3. 再次执行发布脚本（etcd 或 Nacos）
4. 观察网关日志中的 config listener 输出
5. 再次调用 gRPC ping，观察鉴权行为由“成功 -> 失败”
6. 把 secret 改回原值并发布，观察请求恢复成功

如果你用手动方式，直接按 [spec10-smoke.http](/Users/miwucc/GolandProjects/gozerosample/tools/smoke/spec10/spec10-smoke.http) 的 B 段执行，按上面第 5 节或第 6 节顺序重启并观察“成功 -> 失败 -> 恢复”。

说明：

1. `Auth.AccessSecret` 变更后重启网关即可生效（自动冒烟已覆盖）
2. `Host/Port/Upstreams/Mappings` 变更仍需重启网关

## 8. 常见问题排查

1. `Failed to connect ... 8889`  
   `usercenter-api` 没启动或端口不对。
2. `Failed to connect ... 8080`  
   `ordercenter-rpc` 没启动。
3. `nacos login failed`  
   检查 Nacos 地址与账号密码。
4. `gateway failed to start with bootstrap`  
   先看 bootstrap 文件里的 key/dataId，再看配置中心里是否已发布对应内容。
5. `port 8890 already in use`  
   有旧网关进程占用端口，先停止旧进程再重试。

## 9. 关于 Auth.AccessSecret 的用途（常见误解）

本项目里 `Auth.AccessSecret` 的作用不是“给网关接口本身加 JWT 保护”。

它当前用于：

1. 网关 `HeaderProcessor` 在没有显式 `X-User-Id` 时，尝试解析 `Authorization` 里的 JWT；
2. 从 JWT 中提取 `userId` 后补成 gRPC metadata 的 `x-user-id`；
3. 让下游 `ordercenter-rpc` 的鉴权拦截器能做一致校验。

所以：

1. 你改这个 secret，主要会影响“网关到 RPC 的 metadata 补全与鉴权协同”；
2. 它不会自动让所有网关 HTTP 路由都变成“未登录不可访问”。
