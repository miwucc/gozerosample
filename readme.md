# gozero简单上手

# 1 gozero的工程哲学规范：

```

单仓库单模块多服务，一个工程对应一个业务领域划分，下面可以有多个微服务
部署的时候可以build多个微服务成一个来启动，也可以分开build进行部署

官方推荐工程目录如下
.
├── consumer //mq相关
├── go.mod。//go项目模块
├── internal //工程内部可访问的公共模块
│   └── model
├── job //定时任务
├── pkg //外部工程可以访问的公共模块
├── restful //api接口
├── script //脚本
└── service //内部rpc服务

# 创建project项目空间

也可以直接在IDEA中创建gozerosample工程
初始化模块文件
go mod init gozerosample

```

## 2 创建api服务

### 2.1 在工程根目录下创建api目录
gozerosample/api

执行指令生成 order api 服务,不支持中划线命名

cd api
$ goctl api new ordercenter
api/order 下则会自动创建api服务对应的文件和文件夹目录

```
api/ordercenter //单个服务目录，一般是某微服务名称
├── etc //静态配置文件目录
│   └── example.yaml //这里放服务的配置文件
├── main.go //启动入口
└── internal //单个服务内部文件，其可见范围仅限当前服务
├── config //静态配置文件对应的结构体声明目录
│   └── config.go
├── handler //handler 目录，可选，一般 http 服务会有这一层做路由管理，handler 为固定后缀
│   ├── xxxhandler.go
│   └── xxxhandler.go
├── logic //业务目录，所有业务编码文件都存放在这个目录下面，logic 为固定后缀
│   └── xxxlogic.go
├── svc //依赖注入目录，所有 logic 层需要用到的依赖都要在这里进行显式注入
│   └── servicecontext.go
└── types //结构体存放目录
└── types.go
```

在go.mod同目录下执行：go mod tidy 确保包引入正常

###  2.2 修改api配置文件并重新生成代码

打开ordercenter.api文件,在里面写下内容：

```
syntax = "v1"

//创建订单请求结构体
type CreateOrderReq {
UserId   int64  `json:"userId"`
ProductId int64 `json:"productId"`
Quantity int    `json:"quantity"`
}

//订单信息结构体
type OrderInfo {
Id        int64  `json:"id"`
UserId    int64  `json:"userId"`
ProductId int64  `json:"productId"`
Quantity  int    `json:"quantity"`
Status    string `json:"status"`
CreatedAt string `json:"createdAt"`
}

//创建订单返回结构体
type CreateOrderResp {
Id int64 `json:"id"`
Order OrderInfo `json:"order"`
}

//查询订单请求结构体
type GetOrderReq {
Id int64 `path:"id"`
}

//查询订单返回结构体
type GetOrderResp {
Order OrderInfo `json:"order"`
}

//订单服务 定义路由分组，及其handler，api接口，order-api这个名字只是配置内有效
service ordercenter-api {

	//按gozero规定，一个rest接口比哦嘘对应一个handler，service代表路由组
	@handler CreateOrderHandler
	post /orders/create (CreateOrderReq) returns (CreateOrderResp)

	@handler QueryOrderHandler
	get /orders/:id (GetOrderReq) returns (GetOrderResp)

}

```

重新生成api代码：

cd api/ordercenter

```

goctl api go -api ordercenter.api -dir . --style gozero

默认按下面执行的时候，如果有文件已经有了，会自动忽略不会重新生成覆盖，打印如下
etc/ordercenter-api.yaml exists, ignored generation
internal/config/config.go exists, ignored generation
ordercenter.go exists, ignored generation
internal/svc/servicecontext.go exists, ignored generation

```

### 2.3 修改queryOrderLogic方法，构造返回：

```
func (l *QueryOrderLogic) QueryOrder(req *types.GetOrderReq) (resp *types.GetOrderResp, err error) {
// todo: add your logic here and delete this line
return &types.GetOrderResp{
Order: types.OrderInfo{
Id:        req.Id,
UserId:    1001,
ProductId: 2001,
Quantity:  2,
Status:    "created",
CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
},
}, nil
}
```

### 2.4 启动服务测试api服务

go run ordercenter.go -f etc/ordercenter-api.yaml

打开浏览器，输入：http://localhost:8888/orders/123 可以看到返回，api服务简单测试调通！


## 3 rpc服务示例
### 3.1 创建rpc目录

在工程目录下创建rpc目录 gozerosample/rpc
用goctl工具创建rpc服务，执行以下命令

```
goctl rpc new ordercenter
```

执行完指令后，会在当前目录下生成一个 demo 目录，该目录下包含了一个最小化的 gRPC 服务，我们来查看一下该服务的目录结构。

查看目录接口

```
.
├── ordercenter                    # proto生成的pb结构体和grpc服务接口定义目录
│   ├── ordercenter.pb.go          # protobuf协议生成的结构体定义文件
│   └── ordercenter_grpc.pb.go     # protobuf协议生成的gRPC服务接口定义文件
├── ordercenter.go                 # rpc服务主入口文件，包含main函数
├── ordercenter.proto              # protobuf协议定义文件，定义服务接口和消息结构
├── ordercenterclient             # rpc客户端调用封装目录
│   └── ordercenter.go            # rpc客户端调用实现文件
├── etc                           # 静态配置文件目录
│   └── ordercenter.yaml          # rpc服务的配置文件
├── go.mod                        # Go模块定义文件
└── internal                      # 服务内部逻辑代码目录
    ├── config                       # 配置结构体定义目录
    │   └── config.go                # 静态配置文件对应的结构体声明文件
    ├── logic                        # 业务逻辑目录，所有业务编码文件都存放在此目录下
    │   └── pinglogic.go             # 具体业务逻辑实现文件
    ├── server                       # gRPC服务端实现目录
    │   └── ordercenterserver.go     # gRPC服务端接口实现文件
    └── svc                          # 依赖注入目录，所有logic层需要用到的依赖都要在这里进行显式注入
    └── servicecontext.go           # 服务上下文，管理各种资源和服务依赖
```

### 3.2 修改proto定义文件 然后重新生成代码

修改ordercenter/ordercenter.proto文件

```
syntax = "proto3";


//package orderquery 是 Protocol Buffer 的包名，用于定义消息和服务的命名空间，避免命名冲突。代码组织：影响生成的 Go 结构体、接口等的命名空间
//option go_package="./ordercenter" 是生成 Go 代码时的包名，指定编译后 Go 文件所在的包路径。
//简单说：前者是 proto 文件内部的命名空间，后者是生成 Go 代码时的包路径。

package ordercenter;
option go_package="./ordercenter";

message Request {
  string ping = 1;
}

message Response {
  string pong = 1;
}

message GetOrderReq {
  int64 id = 1;
}

message OrderInfo {
  int64 id = 1;
  int64 userId = 2;
  int64 productId = 3;
  int32 quantity = 4;
  string status = 5;
  string createdAt = 6;
}

message GetOrderResp {
  OrderInfo order = 1;
}

// 定义结构体
message SayHelloReq {}

message SayHelloResp {}

message SendMessageReq{
  string message = 1;
}
message SendMessageResp{
  int32 status = 1;
}

message GetMessageReq{
  int32 id = 1;
}
message GetMessageResp{
  string message = 1;
}


// 定义简单rpc接口方法 订单中心服务定义，相当于grpc接口组
service OrderCenter {
  // 获取订单信息
  rpc GetOrder(GetOrderReq) returns (GetOrderResp);
  // 健康检查
  rpc Ping(Request) returns(Response);

  // 定义客户端流式 rpc stream 是 Protocol Buffers 中用于定义流式 RPC 调用的关键字，表示数据可以以流的形式发送或接收，实现客户端流、服务端流或双向流式通信。
  rpc SendMessage(stream SendMessageReq) returns (SendMessageResp);
  // 定义服务端流式 rpc
  rpc GetMessage(GetMessageReq) returns (stream GetMessageResp);
  // 定义双向流式 rpc
  rpc PushMessage(stream SendMessageReq) returns (stream GetMessageResp);

}

```

在proto文件同目录下执行下面goctl命令

```
goctl rpc protoc ordercenter.proto  --go_out=./pb --go-grpc_out=./pb --zrpc_out=.

上面3个参数分别是生成
Protobuf 消息结构体（.pb.go）
gRPC 标准接口（.grpc.pb.go）
Go Zero 风格的服务骨架（main.go, internal/,包含里面config，logic,client，sever等）
```

### 3.3 修改logic并启动服务测试

修改 internal/logic下对应grpc接口的逻辑

[pinglogic.go](rpc/ordercenter/internal/logic/pinglogic.go)
中增加ping方法的返回：
```
return &ordercenter.Response{
    Pong: "pong",
}, nil
```

[getorderlogic.go](rpc/ordercenter/internal/logic/getorderlogic.go)
中增加getOrder方法的返回：
```

if in.Id != 123 {
    return nil, nil
} else {
    return &ordercenter.GetOrderResp{
        Order: &ordercenter.OrderInfo{
            Id:        in.Id,
            UserId:    1001,
            ProductId: 2001,
            Quantity:  2,
            Status:    "created",
            CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
        },
    }, nil
}

```
修改客户端获取stream消息的逻辑
[getmessagelogic.go](rpc/ordercenter/internal/logic/getmessagelogic.go)
```
// 从请求中获取消息ID
	id := in.GetId()

	// 发送多条消息给客户端
	for i := 0; i < 5; i++ {
		// 创建响应消息
		resp := &ordercenter.GetMessageResp{
			Message: fmt.Sprintf("Message %d for ID %d", i, id),
		}

		// 通过流发送消息,v不用close这样才可以发送多次
		if err := stream.Send(resp); err != nil {
			return err
		}
	}

	return nil
```

修改服务端获取客户端发来的stream消息的逻辑
[sendmessagelogic.go](rpc/ordercenter/internal/logic/sendmessagelogic.go)
```
var messages []string

	// 接收客户端发送的所有消息
	count := 0 // 添加计数器
	for {
		req, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				//流解释标志的时候跳出循环
				break
			}
			return err
		}
		count++ // 计数器递增
		messages = append(messages, req.GetMessage())
		logx.Info("Received message %d: %s", count, req.GetMessage()) // 打印计数和消息内容
	}

	// 处理业务逻辑
	resp := &ordercenter.SendMessageResp{
		Status: 200,
	}

	// 发送最终响应 proto 中的 returns (SendMessageResp) 是通过 SendAndClose() 方法实现的，而不是通过方法的返回值
	// 需要客户端主动发起关闭流，才会最终进行resp返回
	return stream.SendAndClose(resp)
```

修改双向流式接口的逻辑
[pushmessagelogic.go](rpc/ordercenter/internal/logic/pushmessagelogic.go)
```
// 保持连接，处理双向通信
	receiveCount := 0 // 接收消息计数器
	sendCount := 0    // 发送消息计数器

	for {
		// 接收客户端消息
		req, err := stream.Recv()
		if err != nil {
			//这个判断必须要有，不然最后客户端关闭流的时候会读到EOF，不做这个要报错
			if err == io.EOF {
				// 客户端正常关闭流，返回 nil 表示正常结束
				return nil
			}
			logx.Errorf("接收消息失败: %v", err)
			return err
		}

		receiveCount++ // 接收计数器递增
		logx.Infof("接收到第 %d 条客户端消息: %v", receiveCount, req)

		// 处理业务逻辑
		sendCount++ // 发送计数器递增
		resp := &ordercenter.GetMessageResp{
			Message: fmt.Sprintf("服务器已接收消息 %d: %s (当前回复第 %d 条)", receiveCount, req.Message, sendCount),
		}

		// 发送响应到客户端
		if err := stream.Send(resp); err != nil {
			logx.Errorf("发送第 %d 条响应失败: %v", sendCount, err)
			return err
		}
	}
	
```

修改yaml配置文件，先去除etcd默认注册，再打开dev模式
[ordercenter.yaml](rpc/ordercenter/etc/ordercenter.yaml)
修改为如下：
```
Name: ordercenter.rpc
ListenOn: 0.0.0.0:8080
# 演示暂时删除往etcd注册
#Etcd:
#  Hosts:
#  - 127.0.0.1:2379
#  Key: ordercenter.rpc
Mode: dev
```

然后
go mod tidy
go run ordercenter.go -f etc/ordercenter.yaml

启动后，用postman或者apifox启用grpc调试接口，测试ping和getOrder以及流式接口

## 4. 创建mysql model
### 4.1 生成默认model和方法
在数据库gozerosample库中创建表，建表语句如下
```
CREATE TABLE `order` (
`id` bigint NOT NULL AUTO_INCREMENT,
`user_id` bigint NOT NULL,
`product_id` bigint NOT NULL,
`quantity` int NOT NULL,
`status` varchar(20) NOT NULL DEFAULT 'created',
`created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
PRIMARY KEY (`id`),
KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

在ordercenter-api.yaml配置文件中配置数据库连接
```
DataSource: root:123456@tcp(localhost:3306)/gozerosample?charset=utf8&parseTime=true
Timeout: 60000 # 60秒，仅用于开发调试，以免打断点的时候超时 这个地方默认时1秒还是5秒
```
在logic同一层次执行goctl生成命令，生成model文件夹下层
```
goctl model mysql datasource -url="user:pwd@tcp(localhost:3306)/gozerosample" -table="order" -dir="./model"
```
会生成
ordermodel.go
ordermodel_gen.go
vars.go
三个文件，model层的结构体和方法接口都在ordermodel.go

修改原有logic方法，调用数据库操作
[createorderlogic.go](api/ordercenter/internal/logic/createorderlogic.go)
中修改CreateOrder方法插入数据库
```
func (l *CreateOrderLogic) CreateOrder(req *types.CreateOrderReq) (resp *types.CreateOrderResp, err error) {
// todo: add your logic here and delete this line

	// 参数验证
	if req == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	if req.UserId <= 0 {
		return nil, fmt.Errorf("invalid user id: %d", req.UserId)
	}

	if req.ProductId <= 0 {
		return nil, fmt.Errorf("invalid product id: %d", req.ProductId)
	}

	if req.Quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}

	// 创建订单对象
	order := &model.Order{
		UserId:    req.UserId,
		ProductId: req.ProductId,
		Quantity:  int64(req.Quantity), // 类型转换：int -> int64
		Status:    "pending",           // 使用更合适的初始状态
		CreatedAt: time.Now(),          // 直接使用
	}

	// 插入数据库
	result, err := l.svcCtx.OrderModel.Insert(l.ctx, order)
	if err != nil {
		l.Logger.Errorf("Failed to insert order: %v", err)
		return nil, err
	}

	// 获取插入的ID
	insertId, err := result.LastInsertId()
	if err != nil {
		l.Logger.Errorf("Failed to get last insert id: %v", err)
		return nil, err
	}

	// 返回响应
	resp = &types.CreateOrderResp{
		Id: insertId,
	}

	l.Logger.Infof("Successfully created order with ID: %d", insertId)
	return resp, nil

}
```

修改[queryorderlogic.go](api/ordercenter/internal/logic/queryorderlogic.go)中方法QueryOrder查询数据库
```
func (l *QueryOrderLogic) QueryOrder(req *types.GetOrderReq) (resp *types.GetOrderResp, err error) {
	// todo: add your logic here and delete this line

	//下面改为通过id从数据库中查询订单信息

	// 参数验证
	if req == nil {
		return nil, fmt.Errorf("request cannot be nil")
	}

	if req.Id <= 0 {
		return nil, fmt.Errorf("invalid order id: %d", req.Id)
	}

	// 从数据库查询订单
	order, err := l.svcCtx.OrderModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("order not found with id: %d", req.Id)
		}
		l.Logger.Errorf("Failed to query order: %v", err)
		return nil, err
	}

	// 构造响应
	resp = &types.GetOrderResp{
		Order: types.OrderInfo{
			Id:        order.Id,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}

	l.Logger.Infof("Successfully queried order with ID: %d", order.Id)
	return resp, nil

}
```

重新启动api服务，测试接口，可以看到可以正确对数据库进行插入和查询。
但是默认生成的crud方法只有4个，如需要自定义方法该怎么做呢？

### 4.2 创建自定义方法
生成的ordermodel_gen.go文件中有// Code generated by goctl. DO NOT EDIT.注释，意思是这个在工具生成的时候是会覆盖的，所以不要编辑这个文件
则在ordermodel中编辑创建新方法的结构体和接口实现，里面有注释：
// OrderModel is an interface to be customized, add more methods here,
// and implement the added methods in customOrderModel.

在ordermodel.go中添加自定义接口和方法如下：

```
type (
// OrderModel is an interface to be customized, add more methods here,
// and implement the added methods in customOrderModel.
OrderModel interface {
orderModel
withSession(session sqlx.Session) OrderModel

		//在这增加自定义方法接口
		FindOrderCount(ctx context.Context) ([]*OrderCountStat, error)
	}

	customOrderModel struct {
		*defaultOrderModel
	}
)

最下面增加方法实现和结构体实现
// ------------------------------------增加自定义方法和结构体实现上面自定义接口
func (m *customOrderModel) FindOrderCount(ctx context.Context) ([]*OrderCountStat, error) {

	query := fmt.Sprintf("SELECT o.user_id, o.status, SUM(o.quantity) AS total FROM `order` o GROUP BY o.user_id, o.status ORDER BY o.user_id DESC")

	var res []*OrderCountStat
	err := m.conn.QueryRowsPartial(&res, query)
	return res, err
}

type OrderCountStat struct {
	UserId int64  `db:"user_id"`
	Status string `db:"status"`
	Total  int64  `db:"total"`
}

```

### 4.3 创建自定义方法的handler入口

在api文件中增加新的接口描述

```
//自定义方法的返回体
type OrderCountStatResp {
    UserId int64  `json:"userId"`
    Status string `json:"status"`
    Total  int64  `json:"total"`
}

//订单服务 定义路由分组，及其handler，api接口，order-api这个名字只是配置内有效
service ordercenter-api {
//按gozero规定，一个rest接口比哦嘘对应一个handler，service代表路由组
@handler CreateOrderHandler
post /orders/create (CreateOrderReq) returns (CreateOrderResp)

	@handler QueryOrderHandler
	get /orders/:id (GetOrderReq) returns (GetOrderResp)

	//自定义方法
	@handler OrderCountStatHandler
	get /orders/count-stat returns ([]OrderCountStatResp)
}

```
用命令重新生成入口文件
这样回生成：
ordercountstathandler.go，和 ordercountstatlogic.go两个文件


在logic文件中补充逻辑：
```
func (l *OrderCountStatLogic) OrderCountStat() (resp []types.OrderCountStatResp, err error) {
// todo: add your logic here and delete this line

	orderCountStats, err := l.svcCtx.OrderModel.FindOrderCount(l.ctx)
	if err != nil {
		l.Logger.Errorf("Failed to query order count: %v", err)
		return nil, err
	}

	resp = make([]types.OrderCountStatResp, len(orderCountStats))
	for i, stat := range orderCountStats {
		resp[i] = types.OrderCountStatResp{
			UserId: stat.UserId,
			Status: stat.Status,
			Total:  stat.Total,
		}
	}
	return
}
```

重新启动进程，进行接口测试
请求接口：localhost:8888/orders/count-stat
返回：
[
{
"userId": 1000,
"status": "pending",
"total": 5
}
]

### 4.4 gozero model的哲学

在 Go-Zero 中，使用 goctl 生成数据库 Model 时，默认只按单表生成，不会自动处理表之间的关联关系（1:1、1:N、N:N），也不会在生成的 Model 结构体中嵌套其他表的对象 —— 这与 DDD（领域驱动设计）或 ORM（如 GORM 的预加载）的“关联对象嵌套”风格有本质区别

Go-Zero 的设计哲学是：
简单、明确、可控：避免 ORM 的“魔法”行为（如懒加载、N+1 问题）。
性能优先：显式写 SQL 或 Query 更容易优化。
解耦：Model 层只负责单表操作，关联逻辑放在 Logic 层（业务层）组合。
这符合 Go 社区“显式优于隐式”的风格，也避免了复杂 ORM 带来的学习成本和性能陷阱。

如何实现 1:1、1:N、N:N 关联？

你需要手动在 Logic 层组合多个 Model 的调用。

| 特性 | Go-Zero (`goctl model`) | GORM / DDD 风格 |
|------|--------------------------|------------------|
| 关联嵌套 | ❌ 不支持 | ✅ 支持（`User.Orders []Order`） |
| 自动生成 JOIN | ❌ 否 | ✅ `Preload("Orders")` |
| N+1 问题 | ❌ 不会出现（因为没自动加载） | ⚠️ 容易出现 |
| 控制粒度 | ✅ 完全手动，清晰可控 | ❌ 黑盒，调试难 |
| 性能 | ✅ 易优化（自己写 SQL） | ⚠️ 需理解 ORM 机制 |


**最佳实践建议**

接受“单表 Model”设计：这是 Go-Zero 的约定，不要试图强行模拟 ORM。
在 Logic 层组装关联数据：保持 Model 轻量，业务逻辑集中在 Logic。
自定义扩展 Model 方法：比如添加 FindByXxx、JoinXxx 等方法。
使用 DTO 返回聚合结果：不要直接返回多个 Model 的组合，定义清晰的响应结构。
复杂查询可写原生 SQL：Go-Zero 的 sqlx 支持 QueryRow, QueryRows，灵活高效。

## 5. redis缓存连接

### 5.1 缓存架构设计

本项目实现了一套灵活、可扩展的 Redis 缓存层架构，完全解耦于 goctl 生成的 model 层，提供了生产级的缓存功能。

**架构分层：**

```
┌─────────────────────────────────────────────────────────┐
│  Logic 层（业务逻辑）                                      │
│  - 调用业务缓存层的高级方法                                 │
│  - 不关心缓存实现细节                                       │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│  业务缓存层（api/ordercenter/internal/cache）              │
│  - OrderCache: 订单缓存封装                                │
│  - 提供业务级缓存方法（GetOrder、InvalidateOrder 等）       │
│  - 管理缓存 Key 命名规范                                    │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│  缓存策略层（common/cache/strategy）                       │
│  - CacheAsideStrategy: Cache-Aside 策略                  │
│  - 实现读写缓存的标准流程                                   │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│  通用缓存层（common/cache）                                │
│  - Cache 接口：统一缓存操作接口                             │
│  - RedisCache：Redis 实现                                 │
│  - KeyBuilder：缓存键生成器                                │
│  - Serializer：序列化器                                    │
└─────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────┐
│  Redis 客户端（go-zero/core/stores/redis）                │
└─────────────────────────────────────────────────────────┘
```

**核心特性：**

1. **防缓存穿透**：空值缓存（短 TTL）
2. **防缓存击穿**：singleflight 机制（同一时刻只有一个请求加载数据）
3. **防缓存雪崩**：随机 TTL（基础 TTL ± 10%）
4. **Cache-Aside 策略**：读操作先查缓存，写操作先写数据库后删除缓存
5. **自动序列化**：JSON 序列化/反序列化
6. **灵活配置**：支持前缀、TTL、空值缓存等配置

### 5.2 工程结构

```
gozerosample/
├── common/cache/                    # 通用缓存层（可跨服务复用）
│   ├── interface.go                 # 缓存接口定义
│   ├── redis_cache.go               # Redis 实现
│   ├── options.go                   # 配置选项
│   ├── key_builder.go               # Key 生成器
│   ├── serializer.go                # 序列化器
│   └── strategy/                    # 缓存策略
│       └── cache_aside.go           # Cache-Aside 策略
│
└── api/ordercenter/internal/
    ├── cache/                       # 业务缓存层
    │   ├── keys.go                  # 缓存 Key 常量
    │   └── order_cache.go           # 订单缓存封装
    ├── logic/                       # 业务逻辑层（使用缓存）
    │   ├── queryorderlogic.go       # 查询订单（带缓存）
    │   ├── createorderlogic.go      # 创建订单（失效缓存）
    │   └── ordercountstatlogic.go   # 订单统计（带缓存）
    └── svc/
        └── servicecontext.go        # 注入缓存实例
```

### 5.3 配置 Redis 连接

在 `api/ordercenter/etc/ordercenter-api.yaml` 中配置 Redis：

```yaml
# Redis 配置
Redis:
  Host: 127.0.0.1:6379  # Redis 服务器地址
  Pass: ""              # 密码，无密码留空
  Type: node            # node 或 cluster
```

**注意：** 请根据实际环境修改 `Host` 和 `Pass`。

### 5.4 核心代码说明

#### 5.4.1 通用缓存接口（common/cache/interface.go）

定义了统一的缓存操作接口：

```go
type Cache interface {
    Get(ctx context.Context, key string, val interface{}) error
    Set(ctx context.Context, key string, val interface{}, ttl time.Duration) error
    Del(ctx context.Context, keys ...string) error
    GetWithLoader(ctx context.Context, key string, val interface{}, loader LoaderFunc, ttl time.Duration) error
    // ... 更多方法
}
```

#### 5.4.2 Redis 缓存实现（common/cache/redis_cache.go）

核心功能：
- **自动序列化/反序列化**：使用 JSON 序列化
- **空值缓存**：防止缓存穿透
- **随机 TTL**：防止缓存雪崩
- **singleflight**：防止缓存击穿（同一时刻只有一个请求加载数据）

```go
// 创建 Redis 缓存实例
cache := NewRedisCache(
    redisClient,
    WithPrefix("ordercenter"),      // 键前缀
    WithDefaultTTL(3600),            // 默认 1 小时
    WithRandomTTL(true),             // 启用随机 TTL
    WithNullCache(true),             // 启用空值缓存
)
```

#### 5.4.3 业务缓存封装（api/ordercenter/internal/cache/order_cache.go）

提供订单相关的高级缓存方法：

```go
type OrderCache struct {
    cache      cache.Cache
    strategy   *strategy.CacheAsideStrategy
    orderModel model.OrderModel
    keyBuilder *cache.KeyBuilder
}

// 获取订单（带缓存）
func (oc *OrderCache) GetOrder(ctx context.Context, orderId int64) (*model.Order, error)

// 失效订单缓存
func (oc *OrderCache) InvalidateOrder(ctx context.Context, orderId int64) error

// 获取订单统计（带缓存）
func (oc *OrderCache) GetOrderCountStat(ctx context.Context) ([]*model.OrderCountStat, error)
```

#### 5.4.4 ServiceContext 注入（api/ordercenter/internal/svc/servicecontext.go）

在服务启动时初始化缓存层：

```go
func NewServiceContext(c config.Config) *ServiceContext {
    // 创建 Redis 客户端
    rds := redis.MustNewRedis(c.Redis)

    // 测试 Redis 连接
    if err := testRedisConnection(rds); err != nil {
        panic("failed to connect redis")
    }

    // 创建通用缓存实例
    baseCache := commonCache.NewRedisCache(
        rds,
        commonCache.WithPrefix(c.Name),
        commonCache.WithDefaultTTL(3600),
        commonCache.WithRandomTTL(true),
        commonCache.WithNullCache(true),
    )

    // 创建订单缓存层
    orderCache := cache.NewOrderCache(baseCache, orderModel, c.Name)

    return &ServiceContext{
        OrderCache: orderCache,
        // ...
    }
}
```

### 5.5 使用示例

#### 5.5.1 查询订单（带缓存）

在 `queryorderlogic.go` 中：

```go
func (l *QueryOrderLogic) QueryOrder(req *types.GetOrderReq) (*types.GetOrderResp, error) {
    // 使用缓存层查询订单
    // 流程：先查缓存 -> 未命中则查数据库 -> 自动回填缓存
    order, err := l.svcCtx.OrderCache.GetOrder(l.ctx, req.Id)
    if err != nil {
        return nil, err
    }

    // 构造响应
    return &types.GetOrderResp{
        Order: convertToOrderInfo(order),
    }, nil
}
```

#### 5.5.2 创建订单（失效缓存）

在 `createorderlogic.go` 中：

```go
func (l *CreateOrderLogic) CreateOrder(req *types.CreateOrderReq) (*types.CreateOrderResp, error) {
    // 1. 插入数据库
    result, err := l.svcCtx.OrderModel.Insert(l.ctx, order)
    if err != nil {
        return nil, err
    }

    // 2. 失效相关缓存（Cache-Aside 策略）
    l.svcCtx.OrderCache.InvalidateOrderList(l.ctx, req.UserId)
    l.svcCtx.OrderCache.InvalidateOrderCountStat(l.ctx)

    return &types.CreateOrderResp{Id: insertId}, nil
}
```

#### 5.5.3 订单统计（带缓存）

在 `ordercountstatlogic.go` 中：

```go
func (l *OrderCountStatLogic) OrderCountStat() ([]types.OrderCountStatResp, error) {
    // 使用缓存层查询统计数据（5 分钟缓存）
    stats, err := l.svcCtx.OrderCache.GetOrderCountStat(l.ctx)
    if err != nil {
        return nil, err
    }

    // 转换为响应格式
    return convertToStatResp(stats), nil
}
```

### 5.6 缓存 Key 命名规范

所有缓存 Key 遵循统一的命名规范：

```
{服务名}:{业务模块}:{类型}:{ID}
```

**示例：**

- 订单详情：`ordercenter-api:order:detail:123`
- 订单列表：`ordercenter-api:order:list:1001`
- 订单统计：`ordercenter-api:order:count:stat`

### 5.7 测试缓存功能

#### 5.7.1 启动服务

```bash
cd api/ordercenter
go run ordercenter.go -f etc/ordercenter-api.yaml
```

**启动日志：**
- 如果 Redis 连接成功，服务正常启动
- 如果 Redis 连接失败，服务会 panic 并提示错误

#### 5.7.2 测试查询订单（缓存命中）

**第一次请求（缓存未命中）：**

```bash
curl http://localhost:8888/orders/1
```

- 从数据库加载数据
- 自动回填缓存
- 响应时间较长

**第二次请求（缓存命中）：**

```bash
curl http://localhost:8888/orders/1
```

- 直接从缓存读取
- 响应时间显著缩短（毫秒级）

#### 5.7.3 测试创建订单（失效缓存）

```bash
curl -X POST http://localhost:8888/orders/create \
  -H "Content-Type: application/json" \
  -d '{
    "userId": 1001,
    "productId": 2001,
    "quantity": 2
  }'
```

- 插入数据库成功
- 自动失效相关缓存（订单列表、订单统计）

#### 5.7.4 测试订单统计（缓存命中）

**第一次请求（缓存未命中，触发慢查询）：**

```bash
curl http://localhost:8888/orders/count-stat
```

- 从数据库加载数据（耗时 1 秒+）
- 自动回填缓存（5 分钟 TTL）

**第二次请求（缓存命中）：**

```bash
curl http://localhost:8888/orders/count-stat
```

- 直接从缓存读取
- 不会触发慢查询
- 响应时间毫秒级

#### 5.7.5 验证缓存数据（使用 Redis CLI）

```bash
# 连接 Redis
redis-cli

# 查看所有缓存 Key
KEYS ordercenter-api:*

# 查看订单详情缓存
GET ordercenter-api:order:detail:1

# 查看订单统计缓存
GET ordercenter-api:order:count:stat

# 查看 Key 的 TTL
TTL ordercenter-api:order:detail:1
```

#### 5.7.6 测试缓存失效

**手动删除缓存：**

```bash
redis-cli DEL ordercenter-api:order:detail:1
```

**再次请求：**

```bash
curl http://localhost:8888/orders/1
```

- 缓存未命中，从数据库加载
- 自动回填缓存

### 5.8 性能对比

| 场景 | 无缓存 | 有缓存 | 性能提升 |
|------|--------|--------|----------|
| 查询订单详情 | ~50ms | ~2ms | **25x** |
| 订单统计（慢查询） | ~1000ms | ~2ms | **500x** |
| 并发查询（100 QPS） | 数据库压力大 | Redis 承载 | 数据库压力降低 **90%+** |

### 5.9 注意事项

1. **缓存一致性**：
   - 使用 Cache-Aside 策略，写操作后删除缓存
   - 可能存在短暂的数据不一致（秒级）
   - 适用于对一致性要求不高的场景

2. **缓存穿透**：
   - 已启用空值缓存（1 分钟 TTL）
   - 查询不存在的数据不会频繁打到数据库

3. **缓存击穿**：
   - 使用 singleflight 机制
   - 热点数据过期时，只有一个请求加载数据

4. **缓存雪崩**：
   - 启用随机 TTL（± 10%）
   - 避免大量缓存同时过期

5. **缓存 Key 管理**：
   - 统一使用 KeyBuilder 生成
   - 遵循命名规范，便于管理和监控

### 5.10 扩展功能（Phase 2/3）

当前实现了 Phase 1 的核心功能，后续可扩展：

**Phase 2（增强功能）：**
- Msgpack 序列化器（更高性能）
- 监控指标（命中率、延迟、错误率）
- 批量操作优化

**Phase 3（高级功能）：**
- 多级缓存（本地内存 + Redis）
- Write-Through 策略（强一致性）
- Write-Behind 策略（高性能写入）
- 缓存预热（启动时加载热点数据）

### 5.11 故障排查

**问题 1：服务启动失败，提示 "failed to connect redis"**

解决方案：
```bash
# 检查 Redis 是否启动
redis-cli ping

# 检查配置文件中的 Redis 地址
cat api/ordercenter/etc/ordercenter-api.yaml | grep -A 3 "Redis:"
```

**问题 2：缓存未生效，每次都查询数据库**

解决方案：
```bash
# 检查 Redis 中是否有缓存数据
redis-cli KEYS ordercenter-api:*

# 查看日志，确认缓存逻辑是否执行
tail -f logs/ordercenter-api/access.log
```

**问题 3：缓存数据不一致**

解决方案：
- 检查更新操作是否调用了 `InvalidateOrder` 等失效方法
- 手动清理缓存：`redis-cli FLUSHDB`（⚠️ 谨慎使用）




## 6. log日志打印
log zero框架提供了logx和logc两种日志打印方式
logc日志打印可以传递context在中间定义自定义kv键值对，比如traceId，方便分布式环境下调试日志

在ordercenter-api.yaml文件中增加日志配置
```
# 👇 日志配置（非必须，默认已开启）
Log:
Mode: file                      # console / file / volume
Encoding: json
Path: ./logs/ordercenter-api           # 日志目录
Level: info                       # debug, info, error, severe
Compress: true
KeepDays: 7
```

config.go中的结构体Config的字段rest.RestConf有logx.Conf相关配置可以直接读取上面的配置

在启动类ordercenter.go里面增加日志配置设置，则可以实现file和console双打印，同时测试logx和logc的用法

代码如下：
```
// config.go文件中的 rest.RestConf中引用了logx.conf,所以可以直接读取log的相关配置
	// 设置日志配置，增加console打印，这样yaml配置里面配置文件打印，代码同时配置console打印
	logx.MustSetup(c.RestConf.Log)
	logx.AddWriter(logx.NewWriter(os.Stdout))
	
   //启动日志测试线程
	go startLogTest()

// 日志测试函数
func startLogTest() {
	// 等待服务器启动
	time.Sleep(2 * time.Second)

	fmt.Println("开始日志测试...")

	// 测试把所有日志都增加一个键值对
	ctx := logx.ContextWithFields(context.Background(), logx.Field("path", "/user/info"))

	// 测试 logc 打印
	// logc 需要带上 context，会将 ctx 中的 traceID 等信息也打印出来，主要用于分布式的情况，方便追踪
	logc.Info(ctx, "hello world，this is the log-c printf", logc.Field("key", "value"))
	logc.Info(ctx, "logc 测试INFO消息 1")
	logc.Error(ctx, "logc 错误ERROR消息", logc.Field("error_code", "500"))

	// 测试 logx 打印
	logx.Info("hello world，this is the log-x printf")
	logx.Info("logx 测试INFO消息 1")
	logx.Error("logx 错误ERROR消息")

	// 无限打印测试，每秒打印一次当前时间，建一个定时器，每隔10秒触发一次。，
	ticker := time.NewTicker(10 * time.Second)
	//延迟在函数结束时确保释放定时器
	defer ticker.Stop()

	//无限循环监听定时器触发打印日志
	for i := 1; ; i++ {
		select {
		//ticker.C 是 Go 语言中 time.Ticker 结构体的一个字段，它是一个只读的 channel，用于接收定时器触发的信号。每当定时器到达指定的时间间隔时，这个 channel 就会接收到一个值。
		//定时器触发
		case <-ticker.C:
			// 使用不同的 context 进行测试，context.Background()是创建一个新的context

			testCtx := logx.ContextWithFields(context.Background(),
				logx.Field("test_trace_id", i),
				logx.Field("timestamp", time.Now().Unix()),
			)

			// 交替使用 logc 和 logx
			if i%2 == 0 {
				//logc要传入context,会发现上面设置的test_trace_id和timestamp会一只带上
				logc.Info(testCtx, "定时 logc 消息",
					logc.Field("count", i),
					logc.Field("type", "even"),
				)
			} else {
				//logx不用传入context，会发现上面设置的test_trace_id和timestamp会一只带上就没有，不会打印context中的附带key信息
				logx.Info("定时 logx 消息",
					logx.Field("count", i),
					logx.Field("type", "odd"),
				)
			}

			// 每10次打印一次总结
			if i%10 == 0 {
				logx.Info(fmt.Sprintf("已打印 %d 条测试日志", i))
			}
		}
	}
}
```

重新启动后可以观察日志打印在file和console里面的输出
file日志文件有下面几种日志文件

| 文件名       | 用途                     | 触发方式                        | 是否需要告警                                                                         |
|-------------|--------------------------|-----------------------------|--------------------------------------------------------------------------------|
| `access.log`   | 所有请求访问记录           | 每次请求自动记录                    | ❌ 一般不需要                                                                        |
| `error.log`    | 普通业务错误               | `logx.Error()`              | ⚠️ 可选                                                                          |
| `severe.log`   | 严重/致命错误              | `logx.Severe()` 或框架 recover | ✅ 强烈建议                                                                         |
| `slow.log`     | 超时/慢请求                | 请求耗时 > 阈值 默认1s无法配置   | ⚠️ 性能问题，驱动包 rest/handler/slowhandler.go（HTTP）、zrpc/.../slowinterceptor.go（gRPC） |
| `stat.log`     | 服务统计指标（QPS、延迟等） | 框架周期性汇总                     | ❌ 监控用，默认60秒生成一次，go-zero/core/stat 包驱动                                          |


将 severe.log 和 slow.log 接入告警系统（如 Prometheus + Alertmanager 或 ELK 告警）。
access.log 可用于链路追踪或安全审计。
stat.log 可配合 Grafana 做服务大盘监控。

在ordercountstatlogic.go文件中
方法增加睡1秒模拟慢查询，则可以看到slow.log中有慢日志出现
```
	// 模拟慢查询，睡1秒 则可以看到slow.log中有慢日志出现
	time.Sleep(1 * time.Second)
```

## 7. 微服务间 RPC 调用

本章节演示如何实现微服务间的 RPC 调用。我们将创建一个 `usercenter-api` 服务，通过 RPC 调用 `ordercenter-rpc` 服务来查询用户的订单列表。

### 7.1 实现场景

**目标：** 创建一个用户中心 API 服务，提供查询用户订单列表的接口，该接口内部调用订单中心 RPC 服务获取数据。

**调用链路：**
```
客户端 → usercenter-api (REST) → ordercenter-rpc (gRPC) → MySQL
```

**接口设计：**
- 路径：`GET /user/:userId/orders`
- 功能：根据用户 ID 查询该用户的所有订单

### 7.2 实现步骤

#### 步骤 1：在 ordercenter-rpc 中添加新的 RPC 方法

**1.1 编辑 proto 文件**

在 `rpc/ordercenter/ordercenter.proto` 中添加新的消息和方法：

```protobuf
// 添加请求和响应消息
message GetUserOrdersReq{
  int64 userId = 1;
}

message GetUserOrdersResp{
  repeated OrderInfo orders = 1;
}

// 在 service 中添加方法
service OrderCenter {
  // ... 其他方法

  // 根据用户ID获取订单列表
  rpc GetUserOrders(GetUserOrdersReq) returns (GetUserOrdersResp);
}
```

**1.2 重新生成 RPC 代码**

```bash
cd rpc/ordercenter
goctl rpc protoc ordercenter.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.
```

这会生成 `internal/logic/getuserorderslogic.go` 文件。

**1.3 在共享 model 中添加查询方法**

在 `model/ordermodel.go` 中添加按用户 ID 查询的方法：

```go
type OrderModel interface {
    orderModel
    withSession(session sqlx.Session) OrderModel
    FindByUserId(ctx context.Context, userId int64) ([]*Order, error)
}

// 实现方法
func (m *customOrderModel) FindByUserId(ctx context.Context, userId int64) ([]*Order, error) {
    query := fmt.Sprintf("SELECT %s FROM %s WHERE `user_id` = ? ORDER BY created_at DESC", orderRows, m.table)
    var resp []*Order
    err := m.conn.QueryRowsPartial(&resp, query, userId)
    return resp, err
}
```

**1.4 配置 RPC 服务的数据库连接**

在 `rpc/ordercenter/etc/ordercenter.yaml` 中添加：

```yaml
DataSource: root:123456@tcp(localhost:3306)/gozerosample?charset=utf8&parseTime=true
```

在 `rpc/ordercenter/internal/config/config.go` 中添加字段：

```go
type Config struct {
    zrpc.RpcServerConf
    DataSource string
}
```

在 `rpc/ordercenter/internal/svc/servicecontext.go` 中初始化 OrderModel：

```go
import (
    "gozerosample/model"
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
    Config     config.Config
    OrderModel model.OrderModel
}

func NewServiceContext(c config.Config) *ServiceContext {
    conn := sqlx.NewMysql(c.DataSource)
    return &ServiceContext{
        Config:     c,
        OrderModel: model.NewOrderModel(conn),
    }
}
```

**1.5 实现业务逻辑**

在 `rpc/ordercenter/internal/logic/getuserorderslogic.go` 中实现：

```go
func (l *GetUserOrdersLogic) GetUserOrders(in *ordercenter.GetUserOrdersReq) (*ordercenter.GetUserOrdersResp, error) {
    orders, err := l.svcCtx.OrderModel.FindByUserId(l.ctx, in.UserId)
    if err != nil {
        return nil, err
    }

    var orderInfos []*ordercenter.OrderInfo
    for _, order := range orders {
        orderInfos = append(orderInfos, &ordercenter.OrderInfo{
            Id:        order.Id,
            UserId:    order.UserId,
            ProductId: order.ProductId,
            Quantity:  int32(order.Quantity),
            Status:    order.Status,
            CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
        })
    }

    return &ordercenter.GetUserOrdersResp{Orders: orderInfos}, nil
}
```

#### 步骤 2：创建 usercenter-api 服务

**2.1 创建 API 定义文件**

创建 `api/usercenter/usercenter.api`：

```api
syntax = "v1"

type OrderInfo {
    Id        int64  `json:"id"`
    UserId    int64  `json:"userId"`
    ProductId int64  `json:"productId"`
    Quantity  int32  `json:"quantity"`
    Status    string `json:"status"`
    CreatedAt string `json:"createdAt"`
}

type GetUserOrdersRequest {
    UserId int64 `path:"userId"`
}

type GetUserOrdersResponse {
    Orders []OrderInfo `json:"orders"`
}

service usercenter-api {
    @handler GetUserOrders
    get /user/:userId/orders (GetUserOrdersRequest) returns (GetUserOrdersResponse)
}
```

**2.2 生成 API 服务代码**

```bash
cd api/usercenter
goctl api go -api usercenter.api -dir . --style gozero
```

**2.3 配置 RPC 客户端**

在 `api/usercenter/etc/usercenter-api.yaml` 中配置：

```yaml
Name: usercenter-api
Host: 0.0.0.0
Port: 8889

# OrderCenter RPC 配置（直连模式）
OrderCenterRpc:
  Endpoints:
    - 127.0.0.1:8080

Log:
  Mode: console
  Level: info
```

在 `api/usercenter/internal/config/config.go` 中添加 RPC 配置：

```go
import (
    "github.com/zeromicro/go-zero/rest"
    "github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
    rest.RestConf
    OrderCenterRpc zrpc.RpcClientConf
}
```

在 `api/usercenter/internal/svc/servicecontext.go` 中初始化 RPC 客户端：

```go
import (
    "gozerosample/rpc/ordercenter/ordercenterclient"
    "github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
    Config         config.Config
    OrderCenterRpc ordercenterclient.OrderCenter
}

func NewServiceContext(c config.Config) *ServiceContext {
    return &ServiceContext{
        Config:         c,
        OrderCenterRpc: ordercenterclient.NewOrderCenter(zrpc.MustNewClient(c.OrderCenterRpc)),
    }
}
```

**2.4 实现业务逻辑**

在 `api/usercenter/internal/logic/getuserorderslogic.go` 中实现：

```go
import (
    "gozerosample/rpc/ordercenter/pb/ordercenter"
)

func (l *GetUserOrdersLogic) GetUserOrders(req *types.GetUserOrdersRequest) (resp *types.GetUserOrdersResponse, err error) {
    // 调用 RPC 服务
    rpcResp, err := l.svcCtx.OrderCenterRpc.GetUserOrders(l.ctx, &ordercenter.GetUserOrdersReq{
        UserId: req.UserId,
    })
    if err != nil {
        return nil, err
    }

    // 转换响应格式
    var orders []types.OrderInfo
    for _, order := range rpcResp.Orders {
        orders = append(orders, types.OrderInfo{
            Id:        order.Id,
            UserId:    order.UserId,
            ProductId: order.ProductId,
            Quantity:  order.Quantity,
            Status:    order.Status,
            CreatedAt: order.CreatedAt,
        })
    }

    return &types.GetUserOrdersResponse{Orders: orders}, nil
}
```

**2.5 更新依赖**

```bash
cd /path/to/gozerosample
go mod tidy
```

### 7.3 测试微服务调用

#### 3.1 启动 ordercenter-rpc 服务

```bash
cd rpc/ordercenter
go run ordercenter.go -f etc/ordercenter.yaml
```

**启动成功日志：**
```
Starting rpc server at 0.0.0.0:8080...
```

#### 3.2 启动 usercenter-api 服务

打开新的终端窗口：

```bash
cd api/usercenter
go run usercenter.go -f etc/usercenter-api.yaml
```

**启动成功日志：**
```
Starting server at 0.0.0.0:8889...
```

#### 3.3 测试接口调用

**测试查询用户订单列表：**

```bash
# 查询用户 ID 为 1001 的订单
curl http://localhost:8889/user/1001/orders | jq .
```

**预期响应：**
```json
{
  "orders": [
    {
      "id": 8,
      "userId": 1001,
      "productId": 2001,
      "quantity": 2,
      "status": "pending",
      "createdAt": "2026-02-26 16:25:58"
    },
    {
      "id": 7,
      "userId": 1001,
      "productId": 2001,
      "quantity": 2,
      "status": "pending",
      "createdAt": "2026-02-26 16:24:44"
    }
  ]
}
```

**测试不存在的用户：**

```bash
curl http://localhost:8889/user/9999/orders | jq .
```

**预期响应：**
```json
{
  "orders": null
}
```

#### 3.4 验证 RPC 调用链路

**查看 RPC 服务日志：**

```bash
# 在 ordercenter-rpc 的终端中查看日志
# 应该能看到类似以下的日志：
```

```json
{
  "@timestamp": "2026-03-09T11:54:17.579+08:00",
  "caller": "sqlx/stmt.go:274",
  "content": "sql query: SELECT ... FROM `order` WHERE `user_id` = 1001 ORDER BY created_at DESC",
  "duration": "37.0ms",
  "level": "info"
}
{
  "@timestamp": "2026-03-09T11:54:17.579+08:00",
  "caller": "serverinterceptors/statinterceptor.go:90",
  "content": "127.0.0.1:60014 - /ordercenter.OrderCenter/GetUserOrders - {\"userId\":1001}",
  "duration": "37.2ms",
  "level": "info"
}
```

从日志可以看到：
1. RPC 服务接收到 `GetUserOrders` 调用
2. 执行了 SQL 查询：`WHERE user_id = 1001`
3. 整个 RPC 调用耗时约 37ms

### 7.4 核心要点总结

#### 4.1 Go internal 包限制

**问题：** RPC 服务不能直接引用 API 服务的 `internal/model` 包。

**解决方案：** 将共享的 Model 放在项目根目录的 `model/` 目录下，供所有服务使用。

```
gozerosample/
├── model/              # 共享 Model（所有服务可访问）
│   ├── ordermodel.go
│   └── ordermodel_gen.go
├── api/
│   ├── ordercenter/
│   └── usercenter/
└── rpc/
    └── ordercenter/
```

#### 4.2 RPC 客户端配置模式

**开发环境（直连模式）：**
```yaml
OrderCenterRpc:
  Endpoints:
    - 127.0.0.1:8080
```

**生产环境（服务发现模式）：**
```yaml
OrderCenterRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: ordercenter.rpc
```

#### 4.3 类型转换

API 层的 `types` 和 RPC 层的 `protobuf` 类型需要手动转换：

```go
// API types → RPC protobuf
rpcReq := &ordercenter.GetUserOrdersReq{
    UserId: req.UserId,
}

// RPC protobuf → API types
apiOrder := types.OrderInfo{
    Id:        rpcOrder.Id,
    UserId:    rpcOrder.UserId,
    // ...
}
```

#### 4.4 错误处理

RPC 调用可能失败，需要妥善处理错误：

```go
rpcResp, err := l.svcCtx.OrderCenterRpc.GetUserOrders(l.ctx, rpcReq)
if err != nil {
    l.Logger.Errorf("RPC call failed: %v", err)
    return nil, err
}
```

### 7.5 跨工程的 RPC 客户端依赖管理

#### 5.1 问题场景

在实际的微服务架构中，不同的服务通常在不同的 Git 仓库中独立开发和部署：

```
公司代码仓库：
├── usercenter/          # 用户中心服务（独立仓库）
│   └── go.mod
├── ordercenter/         # 订单中心服务（独立仓库）
│   └── go.mod
└── productcenter/       # 商品中心服务（独立仓库）
    └── go.mod
```

**问题：** usercenter 需要调用 ordercenter 的 RPC 服务，但 `ordercenterclient.OrderCenter` 客户端代码在 ordercenter 仓库中，如何让 usercenter 引用？

这类似 Java 中需要将 jar 包发布到 Maven 仓库的场景。

#### 5.2 Go 语言的解决方案

Go 语言通过 **Go Modules** 机制管理依赖，有以下几种方案：

##### 方案 1：发布 RPC 客户端到 Git 仓库（推荐）

**原理：** Go Modules 可以直接从 Git 仓库拉取依赖，类似 Maven 从远程仓库拉取 jar 包。

**步骤：**

**1. 在 ordercenter 仓库中组织代码结构**

```
ordercenter/                    # Git 仓库根目录
├── go.mod                      # module github.com/yourcompany/ordercenter
├── api/                        # REST API 服务
│   └── ordercenter/
├── rpc/                        # gRPC 服务
│   └── ordercenter/
│       ├── ordercenter.proto
│       ├── pb/                 # 生成的 protobuf 代码
│       └── ordercenterclient/  # 客户端代码（重点）
│           └── ordercenter.go
└── model/                      # 共享 Model
    └── ordermodel.go
```

**2. 在 ordercenter 仓库打 Git Tag**

```bash
cd ordercenter
git tag v1.0.0
git push origin v1.0.0
```

**3. 在 usercenter 仓库中引入依赖**

```bash
cd usercenter
go get github.com/yourcompany/ordercenter@v1.0.0
```

**4. 在 usercenter 代码中使用**

```go
import (
    "github.com/yourcompany/ordercenter/rpc/ordercenter/ordercenterclient"
    "github.com/yourcompany/ordercenter/rpc/ordercenter/pb/ordercenter"
)

// 初始化 RPC 客户端
orderRpc := ordercenterclient.NewOrderCenter(zrpc.MustNewClient(c.OrderCenterRpc))

// 调用 RPC 方法
resp, err := orderRpc.GetUserOrders(ctx, &ordercenter.GetUserOrdersReq{
    UserId: userId,
})
```

**优点：**
- ✅ 简单直接，Go 原生支持
- ✅ 版本管理清晰（通过 Git Tag）
- ✅ 适合开源项目或公司内部 Git 服务器

**缺点：**
- ⚠️ 需要访问 Git 仓库（私有仓库需要配置认证）
- ⚠️ 每次更新需要打新 Tag

##### 方案 2：独立的 Proto/Client 仓库

**原理：** 将 proto 文件和生成的客户端代码单独维护在一个仓库中，所有服务都依赖这个仓库。

**代码组织：**

```
公司代码仓库：
├── proto-repo/                 # 独立的 Proto 仓库
│   ├── go.mod                  # module github.com/yourcompany/proto
│   ├── ordercenter/
│   │   ├── ordercenter.proto
│   │   ├── ordercenter.pb.go
│   │   └── ordercenter_grpc.pb.go
│   ├── usercenter/
│   │   └── usercenter.proto
│   └── productcenter/
│       └── productcenter.proto
│
├── ordercenter/                # 订单服务实现
│   ├── go.mod
│   └── internal/
│       └── logic/              # 实现 proto 定义的接口
│
└── usercenter/                 # 用户服务实现
    ├── go.mod
    └── internal/
        └── logic/              # 调用 ordercenter 的客户端
```

**步骤：**

**1. 创建 proto-repo 仓库**

```bash
mkdir proto-repo
cd proto-repo
go mod init github.com/yourcompany/proto

# 添加 proto 文件
mkdir -p ordercenter
cp ordercenter.proto ordercenter/

# 生成代码
cd ordercenter
protoc --go_out=. --go-grpc_out=. ordercenter.proto

# 提交并打 Tag
git add .
git commit -m "Add ordercenter proto"
git tag v1.0.0
git push origin v1.0.0
```

**2. 在各服务中引入依赖**

```bash
# ordercenter 服务
cd ordercenter
go get github.com/yourcompany/proto@v1.0.0

# usercenter 服务
cd usercenter
go get github.com/yourcompany/proto@v1.0.0
```

**3. 在代码中使用**

```go
// ordercenter 服务实现接口
import "github.com/yourcompany/proto/ordercenter"

type OrderCenterServer struct {
    ordercenter.UnimplementedOrderCenterServer
}

func (s *OrderCenterServer) GetUserOrders(ctx context.Context, req *ordercenter.GetUserOrdersReq) (*ordercenter.GetUserOrdersResp, error) {
    // 实现逻辑
}

// usercenter 服务调用客户端
import "github.com/yourcompany/proto/ordercenter"

conn, _ := grpc.Dial("ordercenter:8080")
client := ordercenter.NewOrderCenterClient(conn)
resp, err := client.GetUserOrders(ctx, req)
```

**优点：**
- ✅ 接口定义集中管理
- ✅ 所有服务使用统一的 proto 版本
- ✅ 适合大型微服务架构

**缺点：**
- ⚠️ 需要额外维护一个仓库
- ⚠️ proto 变更需要同步更新所有服务

##### 方案 3：私有 Go Module Proxy（企业级）

**原理：** 搭建私有的 Go Module 代理服务器（类似 Maven 私服），缓存和管理内部依赖。

**常用工具：**
- **Athens**：开源的 Go Module 代理
- **GoCenter**：JFrog 提供的 Go Module 仓库
- **Nexus Repository**：支持 Go Modules

**架构：**

```
开发者 → Go Module Proxy (Athens) → Git 仓库
                ↓
            本地缓存
```

**配置示例（Athens）：**

```bash
# 1. 启动 Athens 服务
docker run -d \
  -p 3000:3000 \
  -e ATHENS_STORAGE_TYPE=disk \
  -e ATHENS_DISK_STORAGE_ROOT=/var/lib/athens \
  gomods/athens:latest

# 2. 配置 Go 环境变量
export GOPROXY=http://athens.yourcompany.com:3000,direct
export GOPRIVATE=github.com/yourcompany/*

# 3. 正常使用 go get
go get github.com/yourcompany/ordercenter@v1.0.0
```

**优点：**
- ✅ 加速依赖下载（本地缓存）
- ✅ 离线构建支持
- ✅ 统一管理内部依赖
- ✅ 适合大型企业

**缺点：**
- ⚠️ 需要运维成本
- ⚠️ 初期搭建复杂

##### 方案 4：Monorepo（单仓库，当前项目方式）

**原理：** 所有服务放在一个 Git 仓库中，共享同一个 `go.mod`。

**代码组织：**

```
gozerosample/                   # 单个 Git 仓库
├── go.mod                      # 统一的 go.mod
├── api/
│   ├── ordercenter/
│   └── usercenter/
├── rpc/
│   └── ordercenter/
│       └── ordercenterclient/  # 直接引用
└── model/                      # 共享代码
```

**使用方式：**

```go
// 直接使用相对路径引用
import "gozerosample/rpc/ordercenter/ordercenterclient"
```

**优点：**
- ✅ 最简单，无需额外配置
- ✅ 代码共享方便
- ✅ 适合小型项目或初创团队

**缺点：**
- ⚠️ 仓库体积大
- ⚠️ 服务耦合度高
- ⚠️ 不适合大规模团队协作

#### 5.3 方案对比

| 方案 | 适用场景 | 复杂度 | 版本管理 | 推荐度 |
|------|---------|--------|---------|--------|
| **方案 1：Git 仓库** | 中小型团队，服务数量 < 20 | ⭐⭐ | Git Tag | ⭐⭐⭐⭐⭐ |
| **方案 2：独立 Proto 仓库** | 大型团队，服务数量 > 20 | ⭐⭐⭐ | Git Tag | ⭐⭐⭐⭐ |
| **方案 3：私有 Proxy** | 企业级，服务数量 > 50 | ⭐⭐⭐⭐ | 自动化 | ⭐⭐⭐⭐⭐ |
| **方案 4：Monorepo** | 初创团队，服务数量 < 5 | ⭐ | 无需 | ⭐⭐⭐ |

#### 5.4 实战示例：方案 1 完整流程

假设你的公司 GitHub 组织是 `github.com/mycompany`，现在要将 ordercenter 服务拆分到独立仓库。

**步骤 1：创建 ordercenter 独立仓库**

```bash
# 创建新仓库
mkdir ordercenter
cd ordercenter
go mod init github.com/mycompany/ordercenter

# 复制代码
cp -r /path/to/gozerosample/rpc/ordercenter ./rpc/
cp -r /path/to/gozerosample/model ./

# 提交代码
git init
git add .
git commit -m "Initial commit"
git remote add origin git@github.com:mycompany/ordercenter.git
git push -u origin main

# 打版本 Tag
git tag v1.0.0
git push origin v1.0.0
```

**步骤 2：创建 usercenter 独立仓库**

```bash
mkdir usercenter
cd usercenter
go mod init github.com/mycompany/usercenter

# 复制代码
cp -r /path/to/gozerosample/api/usercenter ./api/

# 引入 ordercenter 依赖
go get github.com/mycompany/ordercenter@v1.0.0
```

**步骤 3：修改 usercenter 的 import 路径**

```go
// 修改前（Monorepo 方式）
import "gozerosample/rpc/ordercenter/ordercenterclient"

// 修改后（独立仓库方式）
import "github.com/mycompany/ordercenter/rpc/ordercenter/ordercenterclient"
```

**步骤 4：更新 ordercenter 接口后的流程**

```bash
# 1. 在 ordercenter 仓库修改 proto
cd ordercenter
vim rpc/ordercenter/ordercenter.proto

# 2. 重新生成代码
cd rpc/ordercenter
goctl rpc protoc ordercenter.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.

# 3. 提交并打新 Tag
git add .
git commit -m "Add new RPC method"
git tag v1.1.0
git push origin v1.1.0

# 4. 在 usercenter 仓库更新依赖
cd usercenter
go get github.com/mycompany/ordercenter@v1.1.0
go mod tidy
```

#### 5.5 私有仓库认证配置

如果使用私有 Git 仓库（如 GitHub 私有仓库、GitLab），需要配置认证。

**方法 1：SSH 密钥（推荐）**

```bash
# 配置 Git 使用 SSH
git config --global url."git@github.com:".insteadOf "https://github.com/"

# 配置 Go 使用私有仓库
export GOPRIVATE=github.com/mycompany/*
```

**方法 2：Personal Access Token**

```bash
# 配置 Git 凭证
git config --global url."https://${GITHUB_TOKEN}@github.com/".insteadOf "https://github.com/"

# 或者使用 .netrc 文件
cat >> ~/.netrc <<EOF
machine github.com
login ${GITHUB_USERNAME}
password ${GITHUB_TOKEN}
EOF
```

**方法 3：Go Module 私有代理**

```bash
# 配置 GOPROXY 跳过私有仓库
export GOPROXY=https://goproxy.cn,direct
export GOPRIVATE=github.com/mycompany/*
export GONOSUMDB=github.com/mycompany/*
```

#### 5.6 最佳实践建议

1. **小团队（< 10 人）**：使用 Monorepo 或方案 1（Git 仓库）
2. **中型团队（10-50 人）**：使用方案 1 或方案 2（独立 Proto 仓库）
3. **大型团队（> 50 人）**：使用方案 3（私有 Go Module Proxy）

**版本管理规范：**
- 使用语义化版本（Semantic Versioning）：`v1.2.3`
- 主版本号变更：不兼容的 API 修改
- 次版本号变更：向后兼容的功能新增
- 修订号变更：向后兼容的问题修正

**CI/CD 集成：**
```yaml
# .github/workflows/release.yml
name: Release
on:
  push:
    tags:
      - 'v*'
jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Generate proto
        run: |
          cd rpc/ordercenter
          goctl rpc protoc ordercenter.proto --go_out=./pb --go-grpc_out=./pb --zrpc_out=.
      - name: Create Release
        uses: actions/create-release@v1
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

### 7.6 扩展场景

基于本章节的实现，可以扩展更多微服务调用场景：

1. **用户服务调用订单服务**：查询用户的订单统计
2. **订单服务调用商品服务**：获取商品详情
3. **订单服务调用库存服务**：扣减库存
4. **订单服务调用支付服务**：创建支付订单

**最佳实践：**
- 每个服务只负责自己的业务领域
- 通过 RPC 调用实现服务间协作
- 避免循环依赖（A 调用 B，B 又调用 A）
- 使用超时控制和熔断机制保证服务稳定性


