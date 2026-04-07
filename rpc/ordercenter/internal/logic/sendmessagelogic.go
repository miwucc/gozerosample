package logic

import (
	"context"
	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"
	"io"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendMessageLogic {
	return &SendMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 流：单次会话，用完即
// 定义客户端流式 rpc stream 是 Protocol Buffers 中用于定义流式 RPC 调用的关键字，表示数据可以以流的形式发送或接收，实现客户端流、服务端流或双向流式通信。
// 客户端流式 RPC 的实现应该：
// 接收客户端流消息：使用 stream.Recv() 接收多个请求
// 处理业务逻辑：对收到的消息进行处理
// 发送最终响应：使用 stream.SendAndClose(resp) 发送最终响应
// 返回错误：方法返回 error 表示处理结果
func (l *SendMessageLogic) SendMessage(stream ordercenter.OrderCenter_SendMessageServer) error {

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
		logx.Infof("Received message %d: %s", count, req.GetMessage()) // 打印计数和消息内容
	}

	// 处理业务逻辑
	resp := &ordercenter.SendMessageResp{
		Status: 200,
	}

	// 发送最终响应 proto 中的 returns (SendMessageResp) 是通过 SendAndClose() 方法实现的，而不是通过方法的返回值
	// 需要客户端主动发起关闭流，才会最终进行resp返回
	return stream.SendAndClose(resp)

}
