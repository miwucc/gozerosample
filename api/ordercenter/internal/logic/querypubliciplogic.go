// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpc"
)

type QueryPublicIPLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryPublicIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryPublicIPLogic {
	return &QueryPublicIPLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryPublicIPLogic) QueryPublicIP() (resp *types.QueryPublicIPResp, err error) {
	// 按 spec3 要求演示 HTTP 客户端调用外部服务。
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	res, err := httpc.Do(ctx, http.MethodGet, "https://ipinfo.io/ip", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ipinfo status not ok: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return &types.QueryPublicIPResp{
		IP: strings.TrimSpace(string(body)),
	}, nil
}
