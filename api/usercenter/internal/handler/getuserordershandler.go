// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozerosample/api/usercenter/internal/logic"
	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
	"gozerosample/rpc/ordercenter/ordercenterclient"
)

func GetUserOrdersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUserOrdersRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		jwtUserID, err := userIDFromJwtContext(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if req.UserId != jwtUserID {
			http.Error(w, "forbidden: userId mismatch", http.StatusForbidden)
			return
		}

		// Per-request metadata overrides default rpc metadata in client interceptor.
		ctx := ordercenterclient.WithCallMeta(r.Context(), ordercenterclient.Meta{
			JwtToken: bearerToken(r.Header.Get("Authorization")),
			UserId:   jwtUserID,
		})

		l := logic.NewGetUserOrdersLogic(ctx, svcCtx)
		resp, err := l.GetUserOrders(&req)
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.OkJsonCtx(ctx, w, resp)
		}
	}
}
