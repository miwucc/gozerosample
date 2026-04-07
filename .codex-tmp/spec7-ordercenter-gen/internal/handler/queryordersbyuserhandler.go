// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/logic"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/types"
)

func QueryOrdersByUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetOrdersByUserReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewQueryOrdersByUserLogic(r.Context(), svcCtx)
		resp, err := l.QueryOrdersByUser(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
