package proxy

import (
	"math/rand"
	"net/http"
	"net/url"
	"sync"
)

// Rotator selects a random proxy per request. Safe for concurrent use.
type Rotator struct {
	mu     sync.Mutex
	proxies []*url.URL
}

// NewRotator returns a Rotator with the given proxy URLs. URLs may be nil or empty (no proxy).
func NewRotator(proxies []*url.URL) *Rotator {
	if proxies == nil {
		proxies = nil
	}
	return &Rotator{proxies: proxies}
}

// Next returns a random proxy URL, or nil if no proxies are configured.
func (r *Rotator) Next() *url.URL {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.proxies) == 0 {
		return nil
	}
	return r.proxies[rand.Intn(len(r.proxies))]
}

// ProxyFunc returns an http.Client Proxy function that uses this rotator.
// Use with http.Transport.Proxy.
func (r *Rotator) ProxyFunc() func(*http.Request) (*url.URL, error) {
	return func(*http.Request) (*url.URL, error) {
		return r.Next(), nil
	}
}
