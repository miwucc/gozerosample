// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/logic"
	"gozerosample/.codex-tmp/spec7-ordercenter-gen/internal/svc"
)

func OrderCountStatHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewOrderCountStatLogic(r.Context(), svcCtx)
		resp, err := l.OrderCountStat()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
