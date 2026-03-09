package logic

import (
	"context"
	"fmt"
	"io"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type PushMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPushMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PushMessageLogic {
	return &PushMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 定义双向流式 rpc
func (l *PushMessageLogic) PushMessage(stream ordercenter.OrderCenter_PushMessageServer) error {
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
}
