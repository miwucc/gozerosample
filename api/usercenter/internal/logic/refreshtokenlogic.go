// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type RefreshTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefreshTokenLogic) RefreshToken(req *types.RefreshTokenReq) (resp *types.RefreshTokenResp, err error) {
	if req.RefreshToken == "" {
		return nil, fmt.Errorf("refreshToken is required")
	}

	// 1. 解析并验证刷新令牌 (Refresh Token)
	parsed, err := jwt.Parse(req.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		// 确保签名方法是 HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// 返回用于签名的密钥
		return []byte(l.svcCtx.Config.Auth.RefreshSecret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid refreshToken: %w", err)
	}

	// 2. 提取并校验令牌声明 (Claims)
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return nil, fmt.Errorf("invalid refreshToken claims")
	}

	// 3. 验证令牌类型是否为 "refresh"
	tokenType, _ := claims["tokenType"].(string)
	if tokenType != "refresh" {
		return nil, fmt.Errorf("invalid token type: %s", tokenType)
	}

	// 4. 从声明中获取用户 ID
	userIdFloat, ok := claims["userId"].(float64)
	if !ok {
		return nil, fmt.Errorf("userId not found in refreshToken")
	}
	userId := int64(userIdFloat)

	// 5. 生成新的访问令牌 (Access Token)，refreshToken这里不做更新，到期后强制要求用户必须重新登陆一次
	now := time.Now().Unix()
	expireAt := now + l.svcCtx.Config.Auth.AccessExpire
	newClaims := jwt.MapClaims{
		"userId":    userId,
		"tokenType": "access", // 标记为新生成的访问令牌
		"iat":       now,      // 签发时间
		"exp":       expireAt, // 过期时间
	}
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims)
	signed, err := newToken.SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
	if err != nil {
		return nil, err
	}

	// 6. 返回新生成的令牌及过期时间
	return &types.RefreshTokenResp{
		Token:    signed,
		ExpireAt: expireAt,
	}, nil
}
