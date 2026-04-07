// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gozerosample/api/usercenter/internal/logic"
	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
)

func QueryUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.QueryUserReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		jwtUserID, err := userIDFromJwtContext(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if req.Id != jwtUserID {
			http.Error(w, "forbidden: userId mismatch", http.StatusForbidden)
			return
		}

		l := logic.NewQueryUserLogic(r.Context(), svcCtx)
		resp, err := l.QueryUser(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
