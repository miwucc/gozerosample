package logic

import (
	"encoding/json"
	"fmt"
	"time"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/mq/common"
)

/*
*
这段代码定义了一个辅助函数 spec11Store，功能是：
创建一个并返回 Store 对象，该对象使用服务上下文中的 Spec11StateRedis（Redis 客户端）进行初始化，用于操作 Redis 存储
*/
func spec11Store(svcCtx *svc.ServiceContext) *common.Store {
	return common.NewStore(svcCtx.Spec11StateRedis)
}

func marshalSpec11(v any) (string, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func normalizeFailTimes(val int64) int64 {
	if val < 0 {
		return 0
	}

	return val
}

func defaultOrderCode(val string) string {
	if val != "" {
		return val
	}

	return fmt.Sprintf("MQ-ORD-%d", time.Now().UnixMilli())
}
