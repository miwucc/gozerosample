package middleware

import (
	"net/http"

	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Spec5PeriodLimitMiddleware Redis 固定窗口限流中间件。
type Spec5PeriodLimitMiddleware struct {
	enabled bool
	debug   bool
	limiter *limit.PeriodLimit
}

func NewSpec5PeriodLimitMiddleware(enabled, debug bool, periodSeconds, quota int, store *redis.Redis, keyPrefix string) Spec5PeriodLimitMiddleware {
	if periodSeconds <= 0 {
		periodSeconds = 10
	}
	if quota <= 0 {
		quota = 5
	}
	if keyPrefix == "" {
		keyPrefix = "spec5:rl:period:"
	}

	return Spec5PeriodLimitMiddleware{
		enabled: enabled,
		debug:   debug,
		limiter: limit.NewPeriodLimit(periodSeconds, quota, store, keyPrefix),
	}
}

func (m Spec5PeriodLimitMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 如果中间件未启用，直接调用下一个处理函数并返回
		if !m.enabled {
			next(w, r)
			return
		}

		// 尝试获取限流令牌
		key := buildSpec5LimitKey(r)
		state, err := m.limiter.TakeCtx(r.Context(), key)
		if err != nil {
			if m.debug {
				logx.WithContext(r.Context()).Errorf("spec5 period limiter unavailable, key=%s, err=%v", key, err)
			}
			// 如果限流器内部发生错误（如 Redis 连接失败），返回 503 服务不可用
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":503,"message":"period limiter unavailable"}`))
			return
		}

		// 如果请求超过配额限制，返回 429 请求过多
		if state == limit.OverQuota {
			if m.debug {
				logx.WithContext(r.Context()).Infof("spec5 period limiter reject, key=%s", key)
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":429,"message":"period limiter exceeded"}`))
			return
		}
		if m.debug {
			logx.WithContext(r.Context()).Infof("spec5 period limiter pass, key=%s, state=%d", key, state)
		}

		// 限流检查通过，调用下一个处理函数
		next(w, r)
	}
}
