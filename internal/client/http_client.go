package client

import (
	"net/http"
	"time"

	"github.com/gustavo/goscrap/internal/agent"
	"github.com/gustavo/goscrap/internal/proxy"
)

// Options configures the HTTP client.
type Options struct {
	Timeout        time.Duration
	ProxyRotator   *proxy.Rotator
	AgentRotator   *agent.Rotator
}

// New builds an *http.Client that uses optional proxy rotation and User-Agent rotation.
// The returned client is suitable for use as the underlying client of retryablehttp.
func New(opts Options) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	if opts.ProxyRotator != nil {
		transport.Proxy = opts.ProxyRotator.ProxyFunc()
	}
	rt := http.RoundTripper(transport)
	if opts.AgentRotator != nil {
		opts.AgentRotator.Next = transport
		rt = opts.AgentRotator
	}
	return &http.Client{
		Transport: rt,
		Timeout:   opts.Timeout,
	}
}
