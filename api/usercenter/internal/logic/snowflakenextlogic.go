// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SnowflakeNextLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSnowflakeNextLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SnowflakeNextLogic {
	return &SnowflakeNextLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SnowflakeNextLogic) SnowflakeNext(req *types.SnowflakeNextReq) (resp []types.SnowflakeNextResp, err error) {
	// 检查 Snowflake 实例初始化是否失败
	if l.svcCtx.SnowflakeErr != nil {
		return nil, fmt.Errorf("snowflake init failed: %w", l.svcCtx.SnowflakeErr)
	}
	// 检查 Snowflake 实例是否未启用
	if l.svcCtx.Snowflake == nil {
		return nil, fmt.Errorf("snowflake not enabled")
	}

	// 获取请求生成的数量，若未指定或非法则默认为 1
	count := req.Count
	if count <= 0 {
		count = 1
	}
	// 演示接口防止一次请求生成过多 ID，避免误用打爆进程，限制最大数量为 100
	if count > 100 {
		count = 100
	}

	// 初始化结果切片
	out := make([]types.SnowflakeNextResp, 0, count)
	// 循环生成指定数量的 Snowflake ID
	for i := int64(0); i < count; i++ {
		result, nextErr := l.svcCtx.Snowflake.Next()
		if nextErr != nil {
			return nil, nextErr
		}
		out = append(out, types.SnowflakeNextResp{
			Id:        result.ID,
			WorkerId:  result.WorkerID,
			Timestamp: result.Timestamp,
			Sequence:  result.Sequence,
		})
	}

	return out, nil
}
