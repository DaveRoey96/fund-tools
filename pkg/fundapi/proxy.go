package fundapi

import (
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"time"
)

// ProxyManager 代理管理器
type ProxyManager struct {
	proxies []string
	rng     *rand.Rand
}

// NewProxyManager 创建新的代理管理器
func NewProxyManager() *ProxyManager {
	source := rand.NewSource(time.Now().UnixNano())
	return &ProxyManager{
		proxies: []string{
			// 这里添加你的代理 IP 列表
			// 格式: "http://ip:port"
			// 例如: "http://127.0.0.1:7890"
		},
		rng: rand.New(source),
	}
}

// GetProxy 获取一个随机代理
func (pm *ProxyManager) GetProxy() string {
	if len(pm.proxies) == 0 {
		return ""
	}
	return pm.proxies[pm.rng.Intn(len(pm.proxies))]
}

// AddProxy 添加代理
func (pm *ProxyManager) AddProxy(proxy string) {
	pm.proxies = append(pm.proxies, proxy)
}

// CreateProxyClient 创建带代理的 HTTP 客户端
func (pm *ProxyManager) CreateProxyClient() *http.Client {
	proxyAddr := pm.GetProxy()

	var transport *http.Transport
	if proxyAddr != "" {
		proxyURL, err := url.Parse(proxyAddr)
		if err == nil {
			transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
		}
	}

	if transport == nil {
		transport = &http.Transport{}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
}

// AntiCrawlerHeaders 生成反爬虫请求头
func AntiCrawlerHeaders() http.Header {
	headers := http.Header{}

	// 随机 User-Agent
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Safari/605.1.15",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:89.0) Gecko/20100101 Firefox/89.0",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
	}

	source := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(source)
	userAgent := userAgents[rng.Intn(len(userAgents))]

	headers.Set("User-Agent", userAgent)
	headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	headers.Set("Accept-Language", "zh-CN,zh;q=0.8,en-US;q=0.5,en;q=0.3")
	headers.Set("Accept-Encoding", "gzip, deflate")
	headers.Set("Connection", "keep-alive")
	headers.Set("Upgrade-Insecure-Requests", "1")
	headers.Set("Cache-Control", "max-age=0")

	return headers
}

// WithAntiCrawler 为请求添加反爬虫头
func WithAntiCrawler(req *http.Request) {
	headers := AntiCrawlerHeaders()
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
}

// RetryWithBackoff 带退避的重试机制
func RetryWithBackoff(maxRetries int, fn func() error) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err
		waitTime := time.Duration(1<<uint(i)) * time.Second
		jitter := time.Duration(rand.Intn(1000)) * time.Millisecond
		time.Sleep(waitTime + jitter)
	}

	return fmt.Errorf("max retries reached: %v", lastErr)
}
