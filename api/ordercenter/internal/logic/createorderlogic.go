// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
	"gozerosample/model"
)

type CreateOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateOrderLogic {
	return &CreateOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateOrderLogic) CreateOrder(req *types.CreateOrderReq) (resp *types.CreateOrderResp, err error) {
	if req.UserId <= 0 {
		return nil, fmt.Errorf("invalid user id: %d", req.UserId)
	}
	if req.ProductId <= 0 {
		return nil, fmt.Errorf("invalid product id: %d", req.ProductId)
	}
	if req.Quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}

	// 写入数据库（事务：订单主表 + 订单详情）
	// OrderCode 生成规则：ORD-{时间戳毫秒}-{userId}，实际生产可用雪花 ID 等
	orderCode := fmt.Sprintf("ORD-%d-%d", time.Now().UnixMilli(), req.UserId)
	now := time.Now()
	order := &model.Order{
		OrderCode: orderCode,
		UserId:    req.UserId,
		ProductId: req.ProductId,
		Quantity:  int64(req.Quantity),
		Status:    "pending",
		CreatedAt: now,
	}
	var insertId int64
	var detailId int64
	// 官方场景3：事务中的读写都在主库，使用 WithWrite 标记事务上下文。
	writeCtx := sqlx.WithWrite(l.ctx)
	err = l.svcCtx.DBConn.TransactCtx(writeCtx, func(ctx context.Context, session sqlx.Session) error {
		//这段代码的作用是在数据库事务中，将当前的数据库会话（session）绑定到订单模型（OrderModel）和订单详情模型（OrderDetailModel）上。
		//这样做是为了确保后续对这两个模型执行的插入操作（Insert）都在同一个数据库事务中进行，从而保证数据的一致性：要么全部成功，要么全部回滚。
		txOrderModel := l.svcCtx.OrderModel.WithSession(session)
		txOrderDetailModel := l.svcCtx.OrderDetailModel.WithSession(session)

		result, err := txOrderModel.Insert(ctx, order)
		if err != nil {
			return err
		}

		insertId, err = result.LastInsertId()
		if err != nil {
			return err
		}

		detail := &model.OrderDetail{
			OrderId:   insertId,
			SkuId:     req.ProductId,
			SkuName:   fmt.Sprintf("SKU-%d", req.ProductId),
			UnitPrice: 100,
			Quantity:  int64(req.Quantity),
			CreatedAt: now,
		}
		detailResult, err := txOrderDetailModel.Insert(ctx, detail)
		if err != nil {
			return err
		}

		detailId, err = detailResult.LastInsertId()
		return err
	})
	if err != nil {
		l.Logger.Errorf("failed to create order transaction: %v", err)
		return nil, err
	}

	// ─── Cache-Aside 写策略：先写 DB，成功后失效缓存 ───────────────────
	//
	// ① sqlc.CachedConn 部分（主键缓存）：
	//   Insert/Update/Delete 时 ExecCtx 已自动调用 DelCache
	//   无需手动处理主键缓存的失效
	//
	// ② 业务缓存部分（统计、列表）：
	//   这些数据不在 sqlc 的管理范围内，需要手动 Del
	//
	// 注意：进程内内存缓存（LocalCache）目前只用于单个订单查询
	//       订单列表暂未使用 LocalCache，因此无需失效

	// 失效 Redis 业务缓存（统计数据、用户列表）
	if err := l.svcCtx.OrderCache.InvalidateOrderList(l.ctx, req.UserId); err != nil {
		// 缓存失效失败不影响业务，记录日志即可
		// go-zero 的 DelCtx 内部会异步重试，这里一般不会失败
		l.Logger.Errorf("failed to invalidate order list cache: %v", err)
	}
	if err := l.svcCtx.OrderCache.InvalidateOrderCountStat(l.ctx); err != nil {
		l.Logger.Errorf("failed to invalidate order count stat cache: %v", err)
	}

	l.Logger.Infof("order created: id=%d", insertId)
	return &types.CreateOrderResp{
		Id:       insertId,
		DetailId: detailId,
		Order: types.OrderInfo{
			Id:        insertId,
			OrderCode: order.OrderCode,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}
