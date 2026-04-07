// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
	"gozerosample/mq/common"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec11KafkaPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec11KafkaPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec11KafkaPublishLogic {
	return &Spec11KafkaPublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec11KafkaPublishLogic) Spec11KafkaPublish(req *types.Spec11KafkaPublishReq) (resp *types.Spec11KafkaPublishResp, err error) {
	if req.UserId <= 0 {
		return nil, fmt.Errorf("userId must be greater than 0")
	}

	event := common.KafkaEvent{
		EventID:      common.NewMessageID("evt"),
		EventType:    common.EventTypeOrderCreated,
		BizID:        defaultOrderCode(req.OrderCode),
		UserID:       req.UserId,
		OrderCode:    defaultOrderCode(req.OrderCode),
		Attempt:      0,
		FailTimes:    normalizeFailTimes(req.FailTimes), //请求的时候传入模拟失败次数
		ProducedAtMs: time.Now().UnixMilli(),
	}
	if req.ShouldFail && event.FailTimes == 0 {
		event.FailTimes = 1
	}

	//这一步是将 event 对象序列化为json字符串（payload），以便后续发送到 Kafka。如果序列化失败，会返回错误。
	payload, err := marshalSpec11(event)
	if err != nil {
		return nil, err
	}

	//创建一个Store 对象，用于操作 Redis 存储消息
	store := spec11Store(l.svcCtx)
	//
	if err := store.InitKafkaEvent(event); err != nil {
		return nil, err
	}

	//发送消息
	//1-PushWithKey(ctx, key, value)（当前代码使用）
	//特点：允许你显式指定一个字符串作为消息的 Key。
	//用途：确保具有相同 Key 的消息被发送到 Kafka 的同一个 Partition 中，从而保证局部顺序性。
	//场景：适用于需要保证同一订单、同一用户等操作顺序的场景（如你的代码中使用 event.EventID 作为 Key）。

	//2-Push(ctx, value)
	//特点：不指定 Key，只发送消息内容。
	//用途：Kafka 客户端通常会轮询（Round-Robin）将消息分发到各个 Partition，或者由 Kafka 服务端根据策略分配。
	//场景：适用于对消息顺序没有要求，仅需高吞吐量的日志收集或通知类场景。

	//3-KPush(ctx, key, value)
	//特点：通常用于发送结构化对象作为 Key（Key 会被序列化），而不仅仅是字符串。
	//用途：当你的 Key 是一个复杂结构体而非简单字符串时使用。
	//场景：较少用于简单的字符串 ID 场景，更多用于需要自定义 Key 序列化逻辑的高级场景。
	if err := l.svcCtx.Spec11KafkaPusher.PushWithKey(l.ctx, event.EventID, payload); err != nil {
		return nil, err
	}

	l.Logger.Infof("spec11 kafka event published: eventId=%s topic=%s", event.EventID, l.svcCtx.Config.Spec11.Kafka.Topic)

	return &types.Spec11KafkaPublishResp{
		EventId: event.EventID,
		Topic:   l.svcCtx.Config.Spec11.Kafka.Topic,
		Message: "Kafka event published",
	}, nil
}
