# 13. Docker 部署

## 一、这一章要解决什么问题

前面的章节已经把 go-zero 示例工程的主要功能开发完了，但目前运行方式仍以“本机直接启动 Go 进程”为主。

这一章的目标，不是讲 Docker 的零碎命令，而是让学习者真正掌握一套适合实际团队协作的部署思路：

1. 开发环境 `dev`
   目标：在本机用 Goland 开发代码，但依赖组件和服务运行方式逐步向容器靠拢。
2. 容器联调环境 `docker / OrbStack`
   目标：在本机通过 Docker Compose 启动整套 go-zero 服务，验证镜像、网络、配置、日志、依赖连通。
3. 测试环境 `test`
   目标：在公司内网公共服务器上，通过 Jenkins 持续集成/持续部署，把同一套代码按规范发布到测试环境。

这一章学完后，应该能回答下面几个问题：

* [ ] 单仓库多服务项目，Docker 目录结构应该怎么组织
* [ ] go-zero 的 API、RPC、Gateway、Job，分别如何打包成镜像
* [ ] 本地直跑配置、Docker 配置、测试环境配置，应如何拆分
* [ ] Docker Compose 在教学项目里应该承担什么职责
* [ ] Jenkins 在测试环境部署链路里一般负责哪些步骤
* [ ] 手动冒烟时，如何确认“容器真的按预期工作了”

## 二、教学边界

这一章只聚焦 `Docker 部署`，不展开 K8s 编排细节。

本章范围：

* 多阶段 Dockerfile
* 单仓库多服务镜像构建
* Docker Compose 本地联调
* 配置文件挂载 / 环境变量注入
* 日志目录挂载
* 服务健康检查
* 测试环境的 Jenkins 部署链路设计
* 手动冒烟测试流程

本章不展开：

* K8s Deployment / StatefulSet / Ingress
* Helm / ArgoCD
* 生产级灰度发布、金丝雀发布

这些内容放到后续 `spec14 K8s 部署` 再讲更合适。

## 三、总体设计思路

这一章建议按“从本地到测试环境”的顺序学习，而不是一上来就写一堆 Dockerfile。

### 3.1 设计原则

1. 一份代码，多环境复用
   代码尽量不区分环境，环境差异主要通过配置文件、环境变量、Compose/Jenkins 参数来承载。
2. 镜像只负责运行
   镜像里放二进制、配置模板、运行所需最小依赖，不把开发工具链塞进去。
3. 先解决“可启动”，再解决“可维护”
   先让服务在容器里稳定跑起来，再补充日志、健康检查、目录规范、部署脚本。
4. dev 与 test 的差异只放在“配置与发布方式”，不要放在“代码分叉”
5. 当前章节以 Docker Compose 为主，K8s 编排留给后续章节

### 3.2 本章建议演示对象

优先选择已经完成的核心服务作为部署对象：

* `api/usercenter`
* `rpc/ordercenter`
* `api/ordercenter`
* `gateway/maingateway`

可选扩展：

* `job/spec12`
* `mq/spec11` 相关消费者

原因：

* 这 4 个服务已经覆盖了 API、RPC、Gateway 三类 go-zero 核心运行形态
* 既能讲清镜像构建，也能讲清服务间网络调用
* 足够支撑后续 Jenkins 和手动冒烟流程

## 四、环境划分与目标

### 4.1 dev 环境：本机开发环境

定义：

* 开发者在自己的 Mac 上写代码
* 主要使用 Goland 直接启动 Go 进程
* Docker 只承担 MySQL、Redis、Etcd、Kafka 这类基础依赖，或者承担整套服务联调

本阶段要学会：

* 哪些组件适合“本机直跑”
* 哪些组件适合“容器运行”
* 如何让本机 Go 服务访问容器中的依赖

### 4.2 docker / OrbStack 环境：本机容器联调环境

定义：

* 所有 go-zero 服务都以容器方式启动
* 通过 Docker Compose 组织服务、网络、挂载、依赖
* 用于验证“镜像是否可运行、容器网络是否通、配置是否正确”

本阶段要学会：

* 如何为每个服务构建镜像
* 如何用 Compose 启动多服务
* 如何做健康检查、日志挂载、环境注入

### 4.3 test 环境：公司测试环境

定义：

* 运行在公司内网公共服务器
* 通过 Jenkins 拉代码、构建镜像、推送镜像、下发部署
* 用于测试联调、回归验证、验收前检查

本阶段要学会：

* Jenkins 在这条链路里的职责
* Docker 镜像 tag 应如何管理
* 测试环境如何进行部署与回滚

## 五、单仓库多服务的目录组织目标

这一章最终应形成下面这类结构规范：

* [ ] 每个服务有自己的 `Dockerfile`
* [ ] 项目根目录有统一的 `docker-compose` 组织目录
* [ ] 环境配置按 `local / docker / test` 分层
* [ ] Jenkins 所需脚本单独放在 `tools/deploy` 或 `scripts/deploy`
* [ ] 冒烟测试文件单独放在 `tools/smoke/spec13`

建议最终组织方向：

```text
api/
  usercenter/
    Dockerfile
    etc/
      usercenter-api.yaml
      usercenter-api-docker.yaml
      usercenter-api-test.yaml

  ordercenter/
    Dockerfile
    etc/
      ordercenter-api.yaml
      ordercenter-api-docker.yaml
      ordercenter-api-test.yaml

rpc/
  ordercenter/
    Dockerfile
    etc/
      ordercenter-rpc.yaml
      ordercenter-rpc-docker.yaml
      ordercenter-rpc-test.yaml

gateway/
  maingateway/
    Dockerfile
    etc/
      gateway-local.yaml
      gateway-docker.yaml
      gateway-test.yaml

deploy/
  docker/
    compose/
      docker-compose.dev.yml
      docker-compose.test-example.yml
    env/
      dev.env.example
      test.env.example

tools/
  smoke/
    spec13/
      README.md
      spec13-smoke.http

scripts/
  deploy/
    build_images.sh
    push_images.sh
    deploy_test.sh
```

说明：

* `Dockerfile` 靠近服务放，阅读时最直观
* `compose` 聚合文件统一放在 `deploy/docker/compose`
* 环境变量模板不要散落在根目录
* Jenkins 脚本不要混进 smoke 脚本

## 六、spec13 任务拆解

### 阶段 1：先建立 Docker 部署认知

目标：

* 明确“镜像、容器、Compose、Jenkins”分别承担什么职责
* 明确本章和 `spec14 K8s 部署` 的边界

任务：

* [ ] 说明本项目中哪些进程需要容器化
* [ ] 说明基础依赖和业务服务如何分层
* [ ] 说明 dev / docker / test 三套环境差异
* [ ] 说明为什么单仓库项目需要统一部署目录规范

验收标准：

* [ ] 学习者能讲清楚“本地直跑”和“容器联调”的区别
* [ ] 学习者知道 Docker Compose 不是生产编排平台，而是教学和联调用

### 阶段 2：为核心服务编写 Dockerfile

目标：

* 给核心 go-zero 服务都补齐可复用的 Dockerfile

任务：

* [ ] 为 `usercenter-api` 编写多阶段 Dockerfile
* [ ] 为 `ordercenter-api` 编写多阶段 Dockerfile
* [ ] 为 `ordercenter-rpc` 编写多阶段 Dockerfile
* [ ] 为 `maingateway` 编写多阶段 Dockerfile
* [ ] 说明 go-zero 服务在镜像里如何指定启动命令与配置文件

知识点：

* 多阶段构建是什么
* 为什么要把编译和运行镜像分开
* 为什么优先选 `alpine` 或 `distroless`，而不是把完整 Go 环境带进运行镜像

验收标准：

* [ ] 每个核心服务都能单独构建镜像
* [ ] 容器启动后能正确读取对应配置

### 阶段 3：拆分本地配置与容器配置

目标：

* 让同一个服务在“本机直跑”和“Docker Compose”下都能工作

任务：

* [ ] 梳理当前配置里哪些地址是 `127.0.0.1`
* [ ] 为容器运行补充 docker 专用配置文件
* [ ] 说明容器内访问 MySQL / Redis / Etcd 时为什么不能继续写 `127.0.0.1`
* [ ] 给出服务名寻址规范，例如 `mysql:3306`、`redis:6379`

验收标准：

* [ ] 本地直跑配置仍可使用
* [ ] Docker 配置下服务间可互联

### 阶段 4：编写 Compose 联调编排

目标：

* 在 OrbStack 中一键拉起完整示例链路

任务：

* [ ] 设计 `docker-compose.dev.yml`
* [ ] 纳入基础依赖：MySQL、Redis、Etcd
* [ ] 纳入业务服务：gateway、usercenter-api、ordercenter-rpc、ordercenter-api
* [ ] 配置网络、端口、depends_on、restart、healthcheck
* [ ] 配置日志卷挂载
* [ ] 配置必要的数据卷

验收标准：

* [ ] `docker compose up -d` 后所有核心服务可启动
* [ ] 网关入口可访问
* [ ] API 到 RPC 链路可打通

### 阶段 5：补齐容器运维必备能力

目标：

* 不是“能跑就行”，而是具备基本运维可观测性

任务：

* [ ] 设计统一日志挂载目录
* [ ] 增加健康检查
* [ ] 说明容器重启策略
* [ ] 说明如何查看容器日志、容器状态、网络情况
* [ ] 说明如何排查“容器启动成功但服务不可用”

验收标准：

* [ ] 学习者可以通过 `docker ps`、`docker logs`、`docker inspect` 判断问题点
* [ ] 学习者知道健康检查失败时要看哪里

### 阶段 6：设计 test 环境的 Jenkins 部署链路

目标：

* 不直接写死某家公司流程，而是抽象出通用的测试环境部署过程

任务：

* [ ] 说明 Jenkins 在这里负责哪些事情
* [ ] 规划镜像 tag 策略，例如 `git-sha`、`build-number`
* [ ] 规划测试环境配置文件来源
* [ ] 设计“构建 -> 推送 -> 拉取 -> 重启服务 -> 冒烟验证”的链路
* [ ] 说明最基础的回滚思路

建议教学链路：

1. Jenkins 拉取代码
2. 执行单元测试 / 基础校验
3. 构建各服务镜像
4. 打上测试环境 tag
5. 推送到公司镜像仓库
6. 登录测试服务器或通过远程 Agent 执行部署脚本
7. `docker compose pull`
8. `docker compose up -d`
9. 执行 spec13 冒烟测试

验收标准：

* [ ] 学习者理解 Jenkins 不是“运行服务”，而是“驱动构建与部署”
* [ ] 学习者理解测试环境应使用固定镜像 tag，而不是 `latest`

### 阶段 7：编写 spec13 教学文档

目标：

* 让一个刚入门 go-zero 的后端同学，按文档顺序可以独立跑通 docker 部署

任务：

* [ ] 写清 Docker 部署的总体设计思路
* [ ] 写清目录结构与每类文件职责
* [ ] 写清本机直跑和 Docker 运行的配置差异
* [ ] 写清 Compose 文件中的关键字段
* [ ] 写清 Jenkins 测试环境部署链路
* [ ] 写清常见故障排查方法

验收标准：

* [ ] 不看聊天记录，只看 docs 也能理解整个部署过程

### 阶段 8：编写手动冒烟测试

目标：

* 让学习者部署完成后，知道如何验证“不是只启动了容器，而是真的工作正常”

任务：

* [ ] 编写 `tools/smoke/spec13/README.md`
* [ ] 编写 `tools/smoke/spec13/spec13-smoke.http`
* [ ] 给出启动前检查项
* [ ] 给出部署后验证项
* [ ] 给出日志与健康检查观察项

建议手动冒烟内容：

* [ ] 检查所有容器状态
* [ ] 检查健康检查状态
* [ ] 用户注册
* [ ] 用户登录
* [ ] 使用 JWT 访问受保护接口
* [ ] gateway -> api -> rpc 链路验证
* [ ] 查看容器日志中是否有异常
* [ ] 模拟重启某个服务并验证整体可恢复

验收标准：

* [ ] 冒烟步骤执行完，能明确判断每一步是否成功

## 七、推荐最终交付物

这一章最终建议产出这些文件：

* [ ] 每个核心服务自己的 `Dockerfile`
* [ ] `deploy/docker/compose/docker-compose.dev.yml`
* [ ] `deploy/docker/compose/docker-compose.test-example.yml`
* [ ] 各服务 `*-docker.yaml`
* [ ] 各服务 `*-test.yaml` 或 test 环境配置模板
* [ ] `scripts/deploy/build_images.sh`
* [ ] `scripts/deploy/deploy_test.sh`
* [ ] `docs/13-Docker部署.md`
* [ ] `tools/smoke/spec13/README.md`
* [ ] `tools/smoke/spec13/spec13-smoke.http`

## 八、这一章最值得学习的知识点

* [ ] go-zero 服务镜像应该如何组织
* [ ] 为什么配置要按运行环境拆分
* [ ] Docker Compose 中服务名如何作为内网 DNS 使用
* [ ] 为什么健康检查不是可有可无
* [ ] 为什么日志目录要挂载出来
* [ ] 为什么 Jenkins 部署不能依赖 `latest`
* [ ] 为什么测试环境的部署也要有冒烟验证

## 九、后续真正落地时的实施顺序

后面开始真正写代码和部署文件时，建议按这个顺序往下做：

1. 先补各服务 Dockerfile
2. 再补 docker 专用配置文件
3. 再写 Compose
4. 再把容器启动跑通
5. 再补日志、健康检查、挂载目录
6. 再写 Jenkins 测试环境示例脚本
7. 最后写 docs 和手动冒烟

这样推进最稳，因为每一步都能看见结果，也更适合教学。
