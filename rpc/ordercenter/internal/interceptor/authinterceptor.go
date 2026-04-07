package interceptor

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gozerosample/rpc/ordercenter/internal/config"

	"github.com/golang-jwt/jwt/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	authorizationKey = "authorization"
	userIDKey        = "x-user-id"
)

var skippedAuthMethods = map[string]struct{}{
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo": {},
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo":      {},
}

// 一元拦截器函数实现，实现函数签名
// UnaryAuthInterceptor validates metadata on unary RPC requests.
func UnaryAuthInterceptor(c config.AuthConf) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if shouldSkipAuth(info.FullMethod) {
			return handler(ctx, req)
		}

		if err := validateAuthMetadata(ctx, c); err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		return handler(ctx, req)
	}
}

// 流式拦截器函数实现，实现函数签名
// StreamAuthInterceptor validates metadata on stream RPC requests.
func StreamAuthInterceptor(c config.AuthConf) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if shouldSkipAuth(info.FullMethod) {
			return handler(srv, ss)
		}

		if err := validateAuthMetadata(ss.Context(), c); err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}

		return handler(srv, ss)
	}
}

func shouldSkipAuth(fullMethod string) bool {
	_, ok := skippedAuthMethods[fullMethod]
	return ok
}

func validateAuthMetadata(ctx context.Context, c config.AuthConf) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return fmt.Errorf("missing metadata")
	}

	authValues := md.Get(authorizationKey)
	if len(authValues) == 0 {
		return fmt.Errorf("missing authorization")
	}
	receivedToken := strings.TrimSpace(strings.TrimPrefix(authValues[0], "Bearer "))
	if receivedToken == "" {
		return fmt.Errorf("empty authorization token")
	}

	userValues := md.Get(userIDKey)
	if len(userValues) == 0 {
		return fmt.Errorf("missing x-user-id")
	}

	if c.AccessSecret != "" {
		claimUserID, err := verifyAndExtractUserID(receivedToken, c.AccessSecret)
		if err != nil {
			return err
		}
		if userValues[0] != strconv.FormatInt(claimUserID, 10) {
			return fmt.Errorf("x-user-id does not match jwt claim")
		}
		if c.UserId > 0 && claimUserID != c.UserId {
			return fmt.Errorf("invalid jwt userId")
		}
		return nil
	}

	if c.JwtToken != "" && receivedToken != c.JwtToken {
		return fmt.Errorf("invalid authorization token")
	}
	if c.UserId > 0 && userValues[0] != fmt.Sprintf("%d", c.UserId) {
		return fmt.Errorf("invalid x-user-id")
	}

	return nil
}

func verifyAndExtractUserID(token, secret string) (int64, error) {
	parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return 0, fmt.Errorf("invalid authorization token")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return 0, fmt.Errorf("invalid authorization token claims")
	}

	userVal, ok := claims["userId"]
	if !ok {
		return 0, fmt.Errorf("missing userId claim")
	}
	userID, err := parseInt64(userVal)
	if err != nil {
		return 0, fmt.Errorf("invalid userId claim")
	}
	return userID, nil
}

func parseInt64(v any) (int64, error) {
	switch val := v.(type) {
	case int64:
		return val, nil
	case int32:
		return int64(val), nil
	case int:
		return int64(val), nil
	case float64:
		return int64(val), nil
	case json.Number:
		return val.Int64()
	case string:
		return strconv.ParseInt(val, 10, 64)
	default:
		return 0, fmt.Errorf("unsupported type %T", v)
	}
}
