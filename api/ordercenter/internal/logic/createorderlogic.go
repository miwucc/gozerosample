// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"gozerosample/model"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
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

	// ✅ 失效相关缓存（Cache-Aside 策略：写操作后删除缓存）
	// 1. 失效用户的订单列表缓存
	if err := l.svcCtx.OrderCache.InvalidateOrderList(l.ctx, req.UserId); err != nil {
		l.Logger.Errorf("Failed to invalidate order list cache: %v", err)
		// 缓存失效失败不影响业务，只记录日志
	}

	// 2. 失效订单统计缓存
	if err := l.svcCtx.OrderCache.InvalidateOrderCountStat(l.ctx); err != nil {
		l.Logger.Errorf("Failed to invalidate order count stat cache: %v", err)
	}

	// 返回响应
	resp = &types.CreateOrderResp{
		Id: insertId,
	}

	l.Logger.Infof("Successfully created order with ID: %d", insertId)
	return resp, nil

}
