package cache

// 缓存 Key 前缀常量
// 用于统一管理所有缓存键的命名规范
const (
	// OrderPrefix 订单相关缓存前缀
	OrderPrefix = "order"

	// UserPrefix 用户相关缓存前缀
	UserPrefix = "user"
)

// 缓存 Key 类型常量
const (
	// OrderDetailKey 订单详情缓存键类型
	// 完整格式: ordercenter:order:detail:{orderId}
	OrderDetailKey = "detail"

	// OrderListKey 订单列表缓存键类型
	// 完整格式: ordercenter:order:list:{userId}
	OrderListKey = "list"

	// OrderCountKey 订单统计缓存键类型
	// 完整格式: ordercenter:order:count:stat
	OrderCountKey = "count:stat"
)
