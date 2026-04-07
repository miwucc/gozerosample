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

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	if req.UserId <= 0 {
		return nil, fmt.Errorf("invalid userId: %d", req.UserId)
	}

	now := time.Now().Unix()

	// Access token：短期凭证，给业务 API 调用。
	accessExpireAt := now + l.svcCtx.Config.Auth.AccessExpire
	accessClaims := jwt.MapClaims{
		"userId":    req.UserId,
		"tokenType": "access",
		"iat":       now,
		"exp":       accessExpireAt,
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	//这行代码使用指定的密钥（AccessSecret）对生成的 JWT Access Token 进行签名，将其序列化为最终的字符串格式，以便客户端在后续请求中携带和使用
	accessSigned, err := accessToken.SignedString([]byte(l.svcCtx.Config.Auth.AccessSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token：长期凭证，仅用于续期 access token。
	refreshExpireAt := now + l.svcCtx.Config.Auth.RefreshExpire
	refreshClaims := jwt.MapClaims{
		"userId":    req.UserId,
		"tokenType": "refresh",
		"iat":       now,
		"exp":       refreshExpireAt,
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshSigned, err := refreshToken.SignedString([]byte(l.svcCtx.Config.Auth.RefreshSecret))
	if err != nil {
		return nil, err
	}

	//JWTtoken因为不用服务器保存，可以直接自检查，所以这里暂时不用进行保存，直接返回

	return &types.LoginResp{
		Token:         accessSigned,
		ExpireAt:      accessExpireAt,
		RefreshToken:  refreshSigned,
		RefreshExpire: refreshExpireAt,
	}, nil
}
