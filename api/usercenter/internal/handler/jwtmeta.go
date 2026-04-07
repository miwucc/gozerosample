package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func bearerToken(header string) string {
	if header == "" {
		return ""
	}
	if len(header) >= 7 && strings.EqualFold(header[:7], "Bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return strings.TrimSpace(header)
}

func userIDFromJwtContext(ctx context.Context) (int64, error) {
	val := ctx.Value("userId")
	if val == nil {
		return 0, fmt.Errorf("jwt userId claim missing")
	}

	switch v := val.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case json.Number:
		id, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("invalid jwt userId claim: %w", err)
		}
		return id, nil
	case string:
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid jwt userId claim: %w", err)
		}
		return id, nil
	default:
		return 0, fmt.Errorf("unsupported jwt userId claim type: %T", val)
	}
}
