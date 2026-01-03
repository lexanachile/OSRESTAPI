package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"OSRESTAPI/internal/config"

	"github.com/labstack/echo/v4"
)

type BackendServer struct {
	URL         string
	Failures    int
	LastFailure time.Time
	Mux         sync.RWMutex
}

var servers = []*BackendServer{
	{URL: "http://task-service-1:8081"},
	{URL: "http://task-service-2:8082"},
}

var counter uint64

func (s *BackendServer) isAvailable() bool {
	s.Mux.RLock()
	defer s.Mux.RUnlock()

	if s.Failures >= config.MaxFailures {
		if time.Since(s.LastFailure) > config.CircuitBreakerSleep {
			return true
		}
		return false
	}
	return true
}

func (s *BackendServer) recordFailure() {
	s.Mux.Lock()
	defer s.Mux.Unlock()
	s.Failures++
	s.LastFailure = time.Now()
	log.Printf("Server %s failure count: %d", s.URL, s.Failures)
}

func (s *BackendServer) recordSuccess() {
	s.Mux.Lock()
	defer s.Mux.Unlock()
	if s.Failures > 0 {
		s.Failures = 0
		log.Printf("Server %s recovered", s.URL)
	}
}

func Handler(c echo.Context) error {
	var targetServer *BackendServer
	attempts := 0

	for attempts < len(servers) {
		current := atomic.AddUint64(&counter, 1)
		index := int(current) % len(servers)
		candidate := servers[index]

		if candidate.isAvailable() {
			targetServer = candidate
			break
		}
		attempts++
	}

	if targetServer == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "No healthy upstream servers"})
	}

	target, _ := url.Parse(targetServer.URL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Proxy error to %s: %v", targetServer.URL, err)
		targetServer.recordFailure()
		w.WriteHeader(http.StatusBadGateway)
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		if resp.StatusCode >= 500 {
			targetServer.recordFailure()
		} else {
			targetServer.recordSuccess()
		}
		return nil
	}

	c.Request().URL.Host = target.Host
	c.Request().URL.Scheme = target.Scheme
	c.Request().Header.Set("X-Forwarded-Host", c.Request().Header.Get("Host"))
	c.Request().Host = target.Host

	proxy.ServeHTTP(c.Response().Writer, c.Request())
	return nil
}
