package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from env and files.
type Config struct {
	APIKey            string
	CNPJsPath         string
	OutputPath        string
	ProxiesPath       string
	APIBaseURL        string
	Workers           int
	RequestsPerSecond float64
	RequestTimeout    time.Duration
	PipelineTimeout   time.Duration
	Proxies           []*url.URL
	// Data pipeline: data dir and storage backend (csv or duckdb)
	DataDir        string
	StorageBackend string
}

const (
	// DefaultBaseURLCommercial is the base URL when using an API key (paid/commercial).
	DefaultBaseURLCommercial = "https://api.cnpja.com"
	// DefaultBaseURLFree is the base URL for the public free API (5 req/min per IP).
	DefaultBaseURLFree = "https://open.cnpja.com"
	// FreeAPIRequestsPerMinute is the rate limit of the free API (per IP, per documentation).
	FreeAPIRequestsPerMinute = 5
)

// IsFreeAPI returns true when no API key is set and the free public API is used.
func (c *Config) IsFreeAPI() bool {
	return c.APIKey == ""
}

// Load reads .env (if present), populates Config from environment, and loads proxies from file.
// If CNPJA_API_KEY is not set, free API mode is used: open.cnpja.com with 5 requests per minute per IP.
func Load() (*Config, error) {
	_ = godotenv.Load()

	apiKey := os.Getenv("CNPJA_API_KEY")
	var baseURL string
	var workers int
	var reqPerSec float64
	var pipelineTimeoutDefault time.Duration
	if apiKey == "" {
		baseURL = strings.TrimSuffix(getEnv("API_BASE_URL", DefaultBaseURLFree), "/")
		workers = getEnvInt("WORKERS", 2)
		// 5 requests per minute = 5/60 per second
		reqPerSec = getEnvFloat("REQUESTS_PER_SECOND", float64(FreeAPIRequestsPerMinute)/60.0)
		// Free API is very slow (5 req/min per IP); default pipeline timeout must be large.
		pipelineTimeoutDefault = 30 * time.Minute
	} else {
		baseURL = strings.TrimSuffix(getEnv("API_BASE_URL", DefaultBaseURLCommercial), "/")
		workers = getEnvInt("WORKERS", 10)
		reqPerSec = getEnvFloat("REQUESTS_PER_SECOND", 5)
		pipelineTimeoutDefault = 5 * time.Minute
	}

	c := &Config{
		APIKey:            apiKey,
		CNPJsPath:         getEnv("CNPJS_PATH", "cnpjs.txt"),
		OutputPath:        getEnv("OUTPUT_PATH", "empresas.json"),
		ProxiesPath:       getEnv("PROXIES_PATH", "proxies.txt"),
		APIBaseURL:        baseURL,
		Workers:           workers,
		RequestsPerSecond: reqPerSec,
		RequestTimeout:    getEnvDuration("REQUEST_TIMEOUT", 30*time.Second),
		PipelineTimeout:   getEnvDuration("PIPELINE_TIMEOUT", pipelineTimeoutDefault),
		DataDir:           getEnv("DATA_DIR", "data"),
		StorageBackend:    getEnv("STORAGE_BACKEND", "csv"),
	}

	proxies, err := LoadProxies(c.ProxiesPath)
	if err != nil {
		return nil, fmt.Errorf("load proxies: %w", err)
	}
	c.Proxies = proxies

	return c, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if v := os.Getenv(key); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil {
			return f
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return defaultVal
}

// LoadProxies reads proxy URLs from path, one per line. Empty lines and lines starting with # are ignored.
// If the file does not exist or is empty, returns nil slice without error (proxy is optional).
func LoadProxies(path string) ([]*url.URL, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var out []*url.URL
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u, err := url.Parse(line)
		if err != nil {
			continue
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			continue
		}
		out = append(out, u)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
