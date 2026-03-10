package cnpja

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/corpix/uarand"
	"github.com/gustavo/goscrap/internal/config"
	"github.com/gustavo/goscrap/internal/proxy"
	"github.com/hashicorp/go-retryablehttp"
	"golang.org/x/time/rate"
)

// context key for passing the chosen proxy URL (free API: 5 req/min per IP).
type ctxKey int

const proxyURLCtxKey ctxKey = 0

// OfficeResponse represents the API response for GET /office/{cnpj}.
// Structure matches the real CNPJa API (see https://api.cnpja.com/docs).
type OfficeResponse struct {
	Updated  string  `json:"updated"`
	TaxId    string  `json:"taxId"`
	Alias    *string `json:"alias"`
	Founded  string  `json:"founded"`
	Head     bool    `json:"head"`
	Company  *struct {
		Id     int    `json:"id"`
		Name   string `json:"name"`
		Equity int    `json:"equity"`
		Nature *struct {
			Id   int    `json:"id"`
			Text string `json:"text"`
		} `json:"nature"`
		Size *struct {
			Id       int    `json:"id"`
			Acronym  string `json:"acronym"`
			Text     string `json:"text"`
		} `json:"size"`
		Simples *struct {
			Optant bool   `json:"optant"`
			Since  string `json:"since"`
		} `json:"simples"`
		Simei *struct {
			Optant bool   `json:"optant"`
			Since  string `json:"since"`
		} `json:"simei"`
	} `json:"company"`
	StatusDate string `json:"statusDate"`
	Status     *struct {
		Id   int    `json:"id"`
		Text string `json:"text"`
	} `json:"status"`
	Address *struct {
		Municipality int    `json:"municipality"`
		Street       string `json:"street"`
		Number       string `json:"number"`
		District     string `json:"district"`
		City         string `json:"city"`
		State        string `json:"state"`
		Details      string `json:"details"`
		Zip          string `json:"zip"`
		Country      *struct {
			Id   int    `json:"id"`
			Name string `json:"name"`
		} `json:"country"`
	} `json:"address"`
	MainActivity *struct {
		Id   int    `json:"id"`
		Text string `json:"text"`
	} `json:"mainActivity"`
	Phones []struct {
		Type   string `json:"type"`
		Area   string `json:"area"`
		Number string `json:"number"`
	} `json:"phones"`
	Emails []struct {
		Ownership string `json:"ownership"`
		Address   string `json:"address"`
		Domain    string `json:"domain"`
	} `json:"emails"`
	SideActivities []struct {
		Id   int    `json:"id"`
		Text string `json:"text"`
	} `json:"sideActivities"`
	Suframa []interface{} `json:"suframa"`
}

// Client calls the CNPJa API with rate limiting, retries, and optional proxy/UA rotation.
// For the free API with proxies, rate limit is 5 req/min per IP (one limiter per proxy).
type Client struct {
	baseURL           string
	apiKey            string
	http              *retryablehttp.Client
	limiter           *rate.Limiter
	perProxyLimiters  []*rate.Limiter
	proxies           []*url.URL
	proxyRot          *proxy.Rotator
	perProxyLimiterMu sync.Mutex
}

// NewClient builds a CNPJa client from config. The underlying HTTP client uses proxy and User-Agent rotation
// from the config. For the free API (no key), rate limit is 5 req/min per IP; with proxies, one limiter per proxy.
func NewClient(cfg *config.Config) *Client {
	base := configToHTTPClient(cfg, cfg.Proxies)
	retryClient := retryablehttp.NewClient()
	retryClient.HTTPClient = base
	retryClient.RetryWaitMin = 1 * time.Second
	retryClient.RetryWaitMax = 30 * time.Second
	retryClient.RetryMax = 4
	retryClient.CheckRetry = checkRetry
	retryClient.Backoff = retryablehttp.DefaultBackoff
	retryClient.Logger = nil
	retryClient.RequestLogHook = requestLogHook
	retryClient.ResponseLogHook = responseLogHook(cfg.Proxies)

	// Free API: 5 req/min per IP. With proxies, one limiter per proxy; without, one global limiter.
	var limiter *rate.Limiter
	var perProxyLimiters []*rate.Limiter
	var proxies []*url.URL
	var proxyRot *proxy.Rotator

	if cfg.IsFreeAPI() && len(cfg.Proxies) > 0 {
		perMin := float64(config.FreeAPIRequestsPerMinute) / 60.0
		perProxyLimiters = make([]*rate.Limiter, len(cfg.Proxies))
		for i := range cfg.Proxies {
			perProxyLimiters[i] = rate.NewLimiter(rate.Limit(perMin), 1)
		}
		proxies = cfg.Proxies
		proxyRot = proxy.NewRotator(cfg.Proxies)
	} else {
		limiter = rate.NewLimiter(rate.Limit(cfg.RequestsPerSecond), 1)
		if len(cfg.Proxies) > 0 {
			proxyRot = proxy.NewRotator(cfg.Proxies)
		}
	}

	return &Client{
		baseURL:          cfg.APIBaseURL,
		apiKey:           cfg.APIKey,
		http:             retryClient,
		limiter:          limiter,
		perProxyLimiters: perProxyLimiters,
		proxies:          proxies,
		proxyRot:         proxyRot,
	}
}

func configToHTTPClient(cfg *config.Config, proxies []*url.URL) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	if len(proxies) > 0 {
		rot := proxy.NewRotator(proxies)
		transport.Proxy = func(req *http.Request) (*url.URL, error) {
			if v := req.Context().Value(proxyURLCtxKey); v != nil {
				u := v.(*url.URL)
				log.Printf("[PROXY] %s", u.Host)
				return u, nil
			}
			u := rot.Next()
			if u != nil {
				log.Printf("[PROXY] %s", u.Host)
			}
			return u, nil
		}
	}
	return &http.Client{
		Transport: transport,
		Timeout:   cfg.RequestTimeout,
	}
}

func checkRetry(ctx context.Context, resp *http.Response, err error) (bool, error) {
	if err != nil {
		// Retry on timeout and temporary errors
		return retryablehttp.DefaultRetryPolicy(ctx, nil, err)
	}
	if resp == nil {
		return false, nil
	}
	if resp.StatusCode == 429 {
		return true, nil
	}
	if resp.StatusCode >= 500 {
		return true, nil
	}
	return false, nil
}

func requestLogHook(_ retryablehttp.Logger, req *http.Request, attempt int) {
	if attempt > 0 {
		log.Printf("[RETRY] attempt=%d cnpj=%s", attempt, cnpjFromURL(req.URL))
	} else {
		log.Printf("[CNPJ] consulting cnpj=%s", cnpjFromURL(req.URL))
	}
	req.Header.Set("User-Agent", uarand.GetRandom())
}

func responseLogHook(proxies []*url.URL) func(retryablehttp.Logger, *http.Response) {
	return func(_ retryablehttp.Logger, resp *http.Response) {
		if resp == nil {
			return
		}
		if resp.Request != nil && resp.Request.URL != nil {
			cnpj := cnpjFromURL(resp.Request.URL)
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				log.Printf("[OK] cnpj=%s status=%d", cnpj, resp.StatusCode)
			} else {
				log.Printf("[ERR] cnpj=%s status=%d", cnpj, resp.StatusCode)
			}
		}
	}
}

func cnpjFromURL(u *url.URL) string {
	path := u.Path
	if i := strings.LastIndex(path, "/"); i >= 0 && i < len(path)-1 {
		return path[i+1:]
	}
	return path
}

// GetOffice fetches company data for the given CNPJ. Rate limiting and retries are applied internally.
// Free API with proxies: picks one proxy at random, waits on that IP's limiter (5/min), then requests via that proxy.
func (c *Client) GetOffice(ctx context.Context, cnpj string) (*OfficeResponse, error) {
	var requestCtx context.Context
	if len(c.perProxyLimiters) > 0 {
		c.perProxyLimiterMu.Lock()
		idx := rand.Intn(len(c.perProxyLimiters))
		c.perProxyLimiterMu.Unlock()
		if err := c.perProxyLimiters[idx].Wait(ctx); err != nil {
			return nil, err
		}
		requestCtx = context.WithValue(ctx, proxyURLCtxKey, c.proxies[idx])
	} else {
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, err
		}
		requestCtx = ctx
	}
	u := c.baseURL + "/office/" + strings.TrimSpace(cnpj)
	req, err := retryablehttp.NewRequestWithContext(requestCtx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	var out OfficeResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

// APIError is returned when the API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api returned %d: %s", e.StatusCode, e.Body)
}
