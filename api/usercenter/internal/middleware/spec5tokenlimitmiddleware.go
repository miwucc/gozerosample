package middleware

import (
	"net/http"
	"sync"

	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Spec5TokenLimitMiddleware Redis 令牌桶限流中间件。
// go-zero TokenLimiter 自带 Redis 故障自动降级为进程内限流器能力。
type Spec5TokenLimitMiddleware struct {
	enabled   bool
	debug     bool
	rate      int
	burst     int
	keyPrefix string
	store     *redis.Redis
	limiters  sync.Map // map[string]*limit.TokenLimiter
}

func NewSpec5TokenLimitMiddleware(enabled, debug bool, rate, burst int, store *redis.Redis, keyPrefix string) Spec5TokenLimitMiddleware {
	if rate <= 0 {
		rate = 5
	}
	// 最佳实践：burst 约为 rate 的 2 倍，吸收短时毛刺。
	if burst <= 0 {
		burst = rate * 2
	}
	if burst < rate {
		burst = rate * 2
	}
	if keyPrefix == "" {
		keyPrefix = "spec5:rl:token:"
	}

	return Spec5TokenLimitMiddleware{
		enabled:   enabled,
		debug:     debug,
		rate:      rate,
		burst:     burst,
		keyPrefix: keyPrefix,
		store:     store,
	}
}

func (m *Spec5TokenLimitMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !m.enabled {
			next(w, r)
			return
		}

		key := m.keyPrefix + buildSpec5LimitKey(r)
		limiter := m.getLimiter(key)
		if !limiter.AllowCtx(r.Context()) {
			if m.debug {
				logx.WithContext(r.Context()).Infof("spec5 token limiter reject, key=%s", key)
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":429,"message":"token limiter exceeded"}`))
			return
		}
		if m.debug {
			logx.WithContext(r.Context()).Infof("spec5 token limiter pass, key=%s", key)
		}

		next(w, r)
	}
}

func (m *Spec5TokenLimitMiddleware) getLimiter(key string) *limit.TokenLimiter {
	if val, ok := m.limiters.Load(key); ok {
		return val.(*limit.TokenLimiter)
	}

	newLimiter := limit.NewTokenLimiter(m.rate, m.burst, m.store, key)
	actual, _ := m.limiters.LoadOrStore(key, newLimiter)
	return actual.(*limit.TokenLimiter)
}
