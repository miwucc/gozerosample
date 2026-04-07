// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozerosample/api/ordercenter/internal/logic"
	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"
)

func Spec11KafkaPublishHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Spec11KafkaPublishReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewSpec11KafkaPublishLogic(r.Context(), svcCtx)
		resp, err := l.Spec11KafkaPublish(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
