package middlewares

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.Mutex
	rate     time.Duration
	burst    int
}

type Visitor struct {
	lastSeen time.Time
	count    int
}

func NewRateLimiter(rate time.Duration, burst int) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*Visitor),
		rate:     rate,
		burst:    burst,
	}
}

func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr

		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		if !exists {
			v = &Visitor{lastSeen: time.Now(), count: 1}
			rl.visitors[ip] = v
		} else {
			if time.Since(v.lastSeen) > rl.rate {
				v.count = 1
				v.lastSeen = time.Now()
			} else {
				v.count++
				if v.count > rl.burst {
					rl.mu.Unlock()
					http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
					return
				}
			}
		}
		rl.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
