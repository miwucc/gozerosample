package logic

import (
	"context"
	"fmt"

	"gozerosample/rpc/ordercenter/internal/svc"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMessageLogic {
	return &GetMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 定义服务端流式 rpc
func (l *GetMessageLogic) GetMessage(in *ordercenter.GetMessageReq, stream ordercenter.OrderCenter_GetMessageServer) error {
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
}
