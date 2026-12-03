package healthchecker

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-hclog"

	"balancer/internal/config"
)

type Checker struct {
	log     hclog.Logger
	client  *http.Client
	healthy map[string]bool
	mu      sync.RWMutex
}

func NewChecker(log hclog.Logger, backends []config.Backend) *Checker {
	healthy := make(map[string]bool)

	for _, backend := range backends {
		healthy[backend.URL] = true
	}

	return &Checker{
		log:     log,
		client:  &http.Client{Timeout: 2 * time.Second},
		healthy: healthy,
	}
}

func (c *Checker) IsHealthy(url string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.healthy[url]
}

func (c *Checker) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.checkAll()
			}
		}
	}()
}

func (c *Checker) checkAll() {
	for url := range c.healthy {
		c.check(url)
	}
}

func (c *Checker) check(url string) {
	healthURL := strings.TrimRight(url, "/") + "/health"
	resp, err := c.client.Get(healthURL)
	if err != nil {
		c.set(url, false)
		c.log.Error("health check failed", "url", url, "error", err)
		return
	}
	defer resp.Body.Close()

	c.set(url, resp.StatusCode >= 200 && resp.StatusCode < 300)
}

func (c *Checker) set(url string, healthy bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.healthy[url] = healthy
}
