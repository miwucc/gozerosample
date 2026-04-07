package handler

import (
	"net/http"

	"gozerosample/api/usercenter/internal/logic"
	"gozerosample/api/usercenter/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func Spec5RateLimitPeriodHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewSpec5RateLimitPeriodLogic(r.Context(), svcCtx)
		resp, err := l.Spec5RateLimitPeriod()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
