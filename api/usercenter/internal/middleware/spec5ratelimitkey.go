package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func buildSpec5LimitKey(r *http.Request) string {
	user := "anonymous"
	if uid, ok := userIDFromContext(r.Context()); ok && uid > 0 {
		user = strconv.FormatInt(uid, 10)
	} else if ip := clientIP(r); ip != "" {
		user = "ip:" + ip
	}

	// 最佳实践：按“接口 + 用户”设计 key，避免全局单 key 被单用户打满。
	return fmt.Sprintf("%s:%s:user:%s",
		strings.ToUpper(r.Method),
		r.URL.Path,
		user,
	)
}

func userIDFromContext(ctx context.Context) (int64, bool) {
	val := ctx.Value("userId")
	if val == nil {
		return 0, false
	}

	switch v := val.(type) {
	case int64:
		return v, true
	case int32:
		return int64(v), true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	case json.Number:
		id, err := v.Int64()
		return id, err == nil
	case string:
		id, err := strconv.ParseInt(v, 10, 64)
		return id, err == nil
	default:
		return 0, false
	}
}

func clientIP(r *http.Request) string {
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	xri := strings.TrimSpace(r.Header.Get("X-Real-Ip"))
	if xri != "" {
		return xri
	}

	host := strings.TrimSpace(r.RemoteAddr)
	if host == "" {
		return ""
	}
	if idx := strings.LastIndex(host, ":"); idx > 0 {
		return host[:idx]
	}
	return host
}
