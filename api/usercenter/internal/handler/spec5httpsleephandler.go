package handler

import (
	"net/http"

	"gozerosample/api/usercenter/internal/logic"
	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func Spec5HttpSleepHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Spec5HttpSleepReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewSpec5HttpSleepLogic(r.Context(), svcCtx)
		resp, err := l.Spec5HttpSleep(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
