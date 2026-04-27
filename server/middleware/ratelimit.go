package middleware

import (
	"net/http"
	"sync"
	"time"
)

// RateLimit provides a simple token-bucket rate limiter per IP.
// For production use, consider a more sophisticated solution.
type RateLimit struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     int           // requests per window
	window   time.Duration // time window
}

type visitor struct {
	count   int
	resetAt time.Time
}

// NewRateLimit creates a rate limiter allowing `rate` requests per `window` duration.
func NewRateLimit(rate int, window time.Duration) *RateLimit {
	rl := &RateLimit{
		visitors: make(map[string]*visitor),
		rate:     rate,
		window:   window,
	}
	// Cleanup goroutine
	go rl.cleanup()
	return rl
}

// Wrap wraps an http.Handler with rate limiting.
func (rl *RateLimit) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr

		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		now := time.Now()

		if !exists || now.After(v.resetAt) {
			rl.visitors[ip] = &visitor{
				count:   1,
				resetAt: now.Add(rl.window),
			}
			rl.mu.Unlock()
			next.ServeHTTP(w, r)
			return
		}

		if v.count >= rl.rate {
			rl.mu.Unlock()
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Retry-After", v.resetAt.Format(time.RFC1123))
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"code":4001,"message":"rate limit exceeded","data":null}`))
			return
		}

		v.count++
		rl.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimit) cleanup() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, v := range rl.visitors {
			if now.After(v.resetAt) {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}
