package processor

import (
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest"
)

var httpDomainPrefixes = []string{
	"/api/usercenter",
	"/api/ordercenter",
}

// PathRewriteMiddleware strips the external domain prefix before forwarding
// to the upstream HTTP service. This lets the gateway expose domain-based
// paths while keeping backend service paths unchanged.
func PathRewriteMiddleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cloned := r.Clone(r.Context())
			cloned.URL.Path = rewritePath(cloned.URL.Path)
			cloned.RequestURI = cloned.URL.RequestURI()
			next(w, cloned)
		}
	}
}

func rewritePath(path string) string {
	for _, prefix := range httpDomainPrefixes {
		if strings.HasPrefix(path, prefix+"/") {
			return strings.TrimPrefix(path, prefix)
		}
	}

	return path
}
