package configsource

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNacosSubscriberValue(t *testing.T) {
	content := &atomic.Value{}
	content.Store("Name: test-gateway\nPort: 8890\n")

	sub := newMockedNacosSubscriber(content)
	got, err := sub.Value()
	if err != nil {
		t.Fatalf("value failed: %v", err)
	}
	if !strings.Contains(got, "test-gateway") {
		t.Fatalf("unexpected value: %s", got)
	}
}

func TestNacosSubscriberListener(t *testing.T) {
	content := &atomic.Value{}
	content.Store("Name: before\n")

	sub := newMockedNacosSubscriber(content)
	sub.lastValue.Store("Name: before\n")
	go sub.watchLoop(50 * time.Millisecond)

	notify := make(chan struct{}, 1)
	if err := sub.AddListener(func() {
		select {
		case notify <- struct{}{}:
		default:
		}
	}); err != nil {
		t.Fatalf("add listener failed: %v", err)
	}

	content.Store("Name: after\n")

	select {
	case <-notify:
	case <-time.After(4 * time.Second):
		t.Fatalf("listener was not triggered")
	}
}

func newMockedNacosSubscriber(content *atomic.Value) *nacosSubscriber {
	return &nacosSubscriber{
		conf: NacosConfig{
			Endpoint: "http://nacos.local",
			DataID:   "demo.yaml",
			Group:    "DEFAULT_GROUP",
			Username: "nacos",
			Password: "nacos",
		},
		client: &http.Client{
			Transport: &mockRoundTripper{
				handler: func(req *http.Request) (*http.Response, error) {
					switch {
					case strings.HasSuffix(req.URL.Path, "/nacos/v1/auth/users/login"):
						return textResponse(http.StatusOK, `{"accessToken":"token-1"}`), nil
					case strings.HasSuffix(req.URL.Path, "/nacos/v1/cs/configs"):
						v, _ := content.Load().(string)
						return textResponse(http.StatusOK, v), nil
					default:
						return textResponse(http.StatusNotFound, "not found"), nil
					}
				},
			},
			Timeout: 2 * time.Second,
		},
	}
}

type mockRoundTripper struct {
	lock    sync.Mutex
	handler func(req *http.Request) (*http.Response, error)
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	return m.handler(req)
}

func textResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}
