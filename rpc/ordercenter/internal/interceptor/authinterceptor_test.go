package interceptor

import (
	"context"
	"testing"
	"time"

	"gozerosample/rpc/ordercenter/internal/config"

	"github.com/golang-jwt/jwt/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestUnaryAuthInterceptorSuccess(t *testing.T) {
	secret := "shared-access-secret-change-me"
	cfg := config.AuthConf{AccessSecret: secret}
	token := mustSignAccessToken(t, secret, 1001)
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer "+token,
		"x-user-id", "1001",
	))

	interceptor := UnaryAuthInterceptor(cfg)
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/ordercenter.OrderCenter/GetOrder"},
		func(ctx context.Context, req any) (any, error) {
			return "ok", nil
		},
	)
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestUnaryAuthInterceptorInvalidToken(t *testing.T) {
	cfg := config.AuthConf{AccessSecret: "shared-access-secret-change-me"}
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer bad-token",
		"x-user-id", "1001",
	))

	interceptor := UnaryAuthInterceptor(cfg)
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/ordercenter.OrderCenter/GetOrder"},
		func(ctx context.Context, req any) (any, error) {
			return "ok", nil
		},
	)
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func mustSignAccessToken(t *testing.T, secret string, userID int64) string {
	t.Helper()
	now := time.Now().Unix()
	claims := jwt.MapClaims{
		"userId":    userID,
		"tokenType": "access",
		"iat":       now,
		"exp":       now + 3600,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}
