package processor

import "testing"

func TestRewritePathStripsConfiguredHTTPPrefixes(t *testing.T) {
	tests := []struct {
		name string
		in   string
		out  string
	}{
		{name: "usercenter", in: "/api/usercenter/auth/login", out: "/auth/login"},
		{name: "ordercenter", in: "/api/ordercenter/orders/1", out: "/orders/1"},
		{name: "grpc path untouched", in: "/api/rpc/ordercenter/ping", out: "/api/rpc/ordercenter/ping"},
		{name: "unknown path untouched", in: "/healthz", out: "/healthz"},
	}

	for _, tt := range tests {
		if got := rewritePath(tt.in); got != tt.out {
			t.Fatalf("%s: expected %s, got %s", tt.name, tt.out, got)
		}
	}
}
