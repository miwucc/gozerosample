package configsource

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/configcenter/subscriber"
)

const (
	defaultNacosGroup        = "DEFAULT_GROUP"
	defaultNacosPollInterval = 5 * time.Second
	defaultNacosTimeout      = 3 * time.Second
)

type NacosConfig struct {
	Endpoint            string
	Namespace           string
	Group               string
	DataID              string
	Username            string
	Password            string
	PollIntervalSeconds int
	TimeoutMs           int
}

type nacosSubscriber struct {
	conf   NacosConfig
	client *http.Client

	token string

	lock      sync.Mutex
	listeners []func()

	lastValue atomic.Value // string
}

var _ subscriber.Subscriber = (*nacosSubscriber)(nil)

func NewNacosSubscriber(conf NacosConfig) (subscriber.Subscriber, error) {
	// 基础参数校验，避免启动后才出现隐式错误。
	if strings.TrimSpace(conf.Endpoint) == "" {
		return nil, fmt.Errorf("nacos endpoint is required")
	}
	if strings.TrimSpace(conf.DataID) == "" {
		return nil, fmt.Errorf("nacos dataId is required")
	}
	if strings.TrimSpace(conf.Group) == "" {
		conf.Group = defaultNacosGroup
	}
	if conf.PollIntervalSeconds <= 0 {
		conf.PollIntervalSeconds = int(defaultNacosPollInterval / time.Second)
	}
	if conf.TimeoutMs <= 0 {
		conf.TimeoutMs = int(defaultNacosTimeout / time.Millisecond)
	}

	sub := &nacosSubscriber{
		conf: conf,
		client: &http.Client{
			Timeout: time.Duration(conf.TimeoutMs) * time.Millisecond,
		},
	}

	// 启动时先拉一次配置，确保“空配置不启动”。
	content, err := sub.fetchConfig()
	if err != nil {
		return nil, err
	}
	sub.lastValue.Store(content)

	// 后台轮询 nacos；内容变化后触发 listener，交给 ConfigCenter 再做结构化解析。
	go sub.watchLoop(time.Duration(conf.PollIntervalSeconds) * time.Second)
	return sub, nil
}

func (s *nacosSubscriber) AddListener(listener func()) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.listeners = append(s.listeners, listener)
	return nil
}

func (s *nacosSubscriber) Value() (string, error) {
	// ConfigCenter 初始化和回调时会调用 Value，这里返回“最新字符串配置内容”。
	content, err := s.fetchConfig()
	if err != nil {
		return "", err
	}
	s.lastValue.Store(content)
	return content, nil
}

func (s *nacosSubscriber) watchLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		content, err := s.fetchConfig()
		if err != nil {
			// 轮询阶段错误不打断循环，等待下一次重试。
			continue
		}

		old, _ := s.lastValue.Load().(string)
		if content == old {
			continue
		}

		s.lastValue.Store(content)
		s.notifyListeners()
	}
}

func (s *nacosSubscriber) notifyListeners() {
	s.lock.Lock()
	listeners := make([]func(), len(s.listeners))
	copy(listeners, s.listeners)
	s.lock.Unlock()

	for _, listener := range listeners {
		// 回调由上层注册（ConfigCenter），这里仅负责触发。
		listener()
	}
}

func (s *nacosSubscriber) fetchConfig() (string, error) {
	// 先确保 token，再读取配置内容。
	token, err := s.ensureToken()
	if err != nil {
		return "", err
	}

	content, status, err := s.getConfigWithToken(token)
	if err != nil {
		return "", err
	}

	// token 失效时刷新一次并重试，降低短暂鉴权波动对读取配置的影响。
	if status == http.StatusForbidden || status == http.StatusUnauthorized {
		s.token = ""
		token, err = s.ensureToken()
		if err != nil {
			return "", err
		}
		content, _, err = s.getConfigWithToken(token)
		if err != nil {
			return "", err
		}
	}

	return content, nil
}

func (s *nacosSubscriber) ensureToken() (string, error) {
	// 有缓存 token 直接复用，减少登录接口压力。
	if strings.TrimSpace(s.token) != "" {
		return s.token, nil
	}

	form := url.Values{}
	form.Set("username", s.conf.Username)
	form.Set("password", s.conf.Password)

	resp, err := s.client.PostForm(strings.TrimRight(s.conf.Endpoint, "/")+"/nacos/v1/auth/users/login", form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("nacos login failed, status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var loginResp struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return "", err
	}
	if strings.TrimSpace(loginResp.AccessToken) == "" {
		return "", fmt.Errorf("empty nacos access token")
	}

	s.token = loginResp.AccessToken
	return s.token, nil
}

func (s *nacosSubscriber) getConfigWithToken(token string) (string, int, error) {
	// Nacos 配置查询参数：dataId + group + tenant(namespace)。
	values := url.Values{}
	values.Set("dataId", s.conf.DataID)
	values.Set("group", s.conf.Group)
	if strings.TrimSpace(s.conf.Namespace) != "" {
		values.Set("tenant", s.conf.Namespace)
	}
	values.Set("accessToken", token)

	reqURL := strings.TrimRight(s.conf.Endpoint, "/") + "/nacos/v1/cs/configs?" + values.Encode()
	resp, err := s.client.Get(reqURL)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, err
	}

	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, fmt.Errorf("nacos get config failed, status=%d body=%s",
			resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return string(body), resp.StatusCode, nil
}
