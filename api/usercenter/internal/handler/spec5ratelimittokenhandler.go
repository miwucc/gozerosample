package handler

import (
	"net/http"

	"gozerosample/api/usercenter/internal/logic"
	"gozerosample/api/usercenter/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func Spec5RateLimitTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewSpec5RateLimitTokenLogic(r.Context(), svcCtx)
		resp, err := l.Spec5RateLimitToken()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
