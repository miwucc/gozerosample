package handler

import (
	"context"
	"net/http"

	"gozerosample/rpc/ordercenter/ordercenterclient"
)

func rpcCallContextFromRequest(r *http.Request) (context.Context, error) {
	jwtUserID, err := userIDFromJwtContext(r.Context())
	if err != nil {
		return nil, err
	}

	ctx := ordercenterclient.WithCallMeta(r.Context(), ordercenterclient.Meta{
		JwtToken: bearerToken(r.Header.Get("Authorization")),
		UserId:   jwtUserID,
	})

	return ctx, nil
}
