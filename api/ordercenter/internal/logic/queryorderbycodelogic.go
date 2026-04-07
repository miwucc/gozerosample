// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
)

type QueryOrderByCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryOrderByCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryOrderByCodeLogic {
	return &QueryOrderByCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryOrderByCode 根据订单编号查询订单
//
// ─── 缓���原理说明（重点学习）───────────────────────────────────────────────
//
// 由于 order_code 是唯一索引（非主键），goctl 自动生成了 FindOneByOrderCode，
// 其内部使用 sqlc.CachedConn.QueryRowIndexCtx 实现了【二级索引双层缓存】：
//
//	第一层（索引缓存）：
//	  key  = "cache:gozerosample:order:orderCode:{orderCode}"
//	  value = 主键 id（仅存 id，不存完整对象）
//	  TTL  = 主键缓存 TTL + 5秒（保证索引缓存比主键缓存先过期）
//
//	第二层（主键缓存）：
//	  key  = "cache:gozerosample:order:id:{id}"
//	  value = 完整 Order 对象（JSON）
//	  TTL  = config.Cache 中 WithExpiry 配置（默认 7×24h）
//
// 查询流程：
//
//	┌─ 第一层：读索引缓存（orderCode → id）
//	│   命中 → 继续第二层
//	│   未命中 → 查 DB（SELECT WHERE order_code=?）→ 写索引缓存 + 写主键缓存 → 返回
//	└─ 第二层：读主键缓存（id → Order）
//	    命中 → 直接返回（无 DB 查询）
//	    未命中 → 查 DB（SELECT WHERE id=?）→ 写主键缓存 → 返回
//
// 优势：
//   - 同一订单无论通过 id 还是 orderCode 查询，都共享同一份主键缓存
//   - Update/Delete 时只需失效主键缓存 + 索引缓存，两个 key 框架自动处理
//   - 防止缓存穿透：不存在的 orderCode 写入占位符 "*"，短 TTL 过期
//
// 对比主键查询（FindOne）：
//
//	FindOne        → QueryRowCtx（单层缓存，直接 key=id → Order）
//	FindOneByXxx   → QueryRowIndexCtx（双层缓存，key=orderCode → id → Order）
//
// ──────────────────────────────────────────────────────────────────────────
func (l *QueryOrderByCodeLogic) QueryOrderByCode(req *types.GetOrderByCodeReq) (resp *types.GetOrderByCodeResp, err error) {
	if req.OrderCode == "" {
		return nil, fmt.Errorf("orderCode cannot be empty")
	}

	// ✅ 直接调用 goctl 生成的 FindOneByOrderCode
	// 内部自动走 QueryRowIndexCtx 双层缓存，无需手动管理任何缓存逻辑
	// 显式标记读副本：走 go-zero 官方读写分离路由。
	readCtx := sqlx.WithReadReplica(l.ctx)
	order, err := l.svcCtx.OrderModel.FindOneByOrderCode(readCtx, req.OrderCode)
	if err != nil {
		if errors.Is(err, sqlc.ErrNotFound) {
			return nil, fmt.Errorf("order not found: %s", req.OrderCode)
		}
		l.Logger.Errorf("failed to query order by code %s: %v", req.OrderCode, err)
		return nil, err
	}

	return &types.GetOrderByCodeResp{
		Order: types.OrderInfo{
			Id:        order.Id,
			OrderCode: order.OrderCode,
			UserId:    order.UserId,
			ProductId: order.ProductId,
			Quantity:  int(order.Quantity),
			Status:    order.Status,
			CreatedAt: order.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}
