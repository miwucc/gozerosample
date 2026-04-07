package processor

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	authorizationHeader = "Authorization"
	userIDHeader        = "X-User-Id"
)

// BuildMetadataProcessor converts common HTTP auth headers into gRPC metadata.
func BuildMetadataProcessor(secret string) func(http.Header) []string {
	// 兼容旧调用方式：把固定 secret 包装成 provider。
	return BuildMetadataProcessorWithSecretProvider(func() string {
		return secret
	})
}

// BuildMetadataProcessorWithSecretProvider converts common HTTP auth headers into gRPC metadata.
// The secret is read per-request, so callers can update JWT verification secret dynamically.
func BuildMetadataProcessorWithSecretProvider(getSecret func() string) func(http.Header) []string {
	return func(header http.Header) []string {
		var metadata []string

		// 透传 Authorization，供 RPC 服务端鉴权拦截器直接使用。
		authorization := strings.TrimSpace(header.Get(authorizationHeader))
		if authorization != "" {
			metadata = append(metadata, "authorization:"+authorization)
		}

		// 若来路已显式带 x-user-id，优先使用，避免重复解析。
		if userID := strings.TrimSpace(header.Get(userIDHeader)); userID != "" {
			metadata = append(metadata, "x-user-id:"+userID)
			return metadata
		}

		// 否则尝试从 JWT 提取 userId，自动补齐给下游 RPC。
		secret := strings.TrimSpace(getSecret())
		if authorization == "" || secret == "" {
			return metadata
		}

		userID, err := extractUserID(authorization, secret)
		if err != nil {
			// 这里打点是为了排查配置中心场景：常见原因是网关当前 secret 与 token 签名 secret 不一致。
			logx.Infof("gateway header processor failed to derive x-user-id from jwt: %v", err)
			return metadata
		}

		metadata = append(metadata, "x-user-id:"+strconv.FormatInt(userID, 10))
		return metadata
	}
}

func extractUserID(authorization, secret string) (int64, error) {
	tokenString := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
	if tokenString == "" {
		return 0, fmt.Errorf("empty token")
	}

	parsed, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return 0, fmt.Errorf("invalid token")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("invalid claims")
	}

	userIDValue, ok := claims["userId"]
	if !ok {
		return 0, fmt.Errorf("missing userId")
	}

	switch v := userIDValue.(type) {
	case float64:
		return int64(v), nil
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("unsupported userId type %T", v)
	}
}
