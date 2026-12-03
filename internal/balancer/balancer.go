package balancer

import (
	"net/http"
	"net/http/httputil"
	"sync/atomic"

	"balancer/internal/config"
	healthchecker "balancer/internal/health-checker"

	"github.com/hashicorp/go-hclog"
)

type LoadBalancer struct {
	log     hclog.Logger
	Servers []*Backend
	Counter uint64
	Proxy   *httputil.ReverseProxy
	checker *healthchecker.Checker
}

func NewLoadBalancer(log hclog.Logger, servers []config.Backend, checker *healthchecker.Checker) *LoadBalancer {
	backends := make([]*Backend, 0, len(servers))

	for _, server := range servers {
		backends = append(backends, NewBackend(log, server.Name, server.URL))
	}

	lb := &LoadBalancer{
		log:     log,
		Servers: backends,
		Proxy:   nil,
		checker: checker,
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			// Set server
			for range lb.Servers {
				index := atomic.AddUint64(&lb.Counter, 1) % uint64(len(lb.Servers))
				backend := lb.Servers[index]
				if lb.checker.IsHealthy(backend.TargetURL.String()) {
					r.SetURL(backend.TargetURL)
					return
				}
				lb.log.Warn("backend is unhealthy, skipping", "url", backend.TargetURL.String())
			}
			index := atomic.AddUint64(&lb.Counter, 1) % uint64(len(lb.Servers))
			lb.log.Warn("all backends are unhealthy, forwarding anyway", "url", lb.Servers[index].TargetURL.String())
			r.SetURL(lb.Servers[index].TargetURL)
		},
		Transport: &http.Transport{
			MaxIdleConns: 100,
		},
	}

	lb.Proxy = proxy
	return lb
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	lb.log.Debug("Serve")
	lb.Proxy.ServeHTTP(w, r)
}
