package handler

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"live-streaming/pkg/httpx"
)

var (
	rateLimitMu     sync.Mutex
	rateLimitMap    = make(map[string][]time.Time)
	rateLimitMax    = 60
	rateLimitWindow = time.Minute
)

func resetRateLimit() {
	rateLimitMu.Lock()
	defer rateLimitMu.Unlock()
	rateLimitMap = make(map[string][]time.Time)
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			token := r.Header.Get("Authorization")
			if token == "" && r.Method != "GET" {
				_ = token
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if idx := strings.LastIndex(ip, ":"); idx != -1 {
			ip = ip[:idx]
		}
		rateLimitMu.Lock()
		now := time.Now()
		cutoff := now.Add(-rateLimitWindow)
		times := rateLimitMap[ip]
		valid := make([]time.Time, 0, len(times))
		for _, t := range times {
			if t.After(cutoff) {
				valid = append(valid, t)
			}
		}
		if len(valid) >= rateLimitMax {
			rateLimitMu.Unlock()
			httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁，请稍后再试")
			return
		}
		valid = append(valid, now)
		rateLimitMap[ip] = valid
		rateLimitMu.Unlock()
		next.ServeHTTP(w, r)
	})
}
