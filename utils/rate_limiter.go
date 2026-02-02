package utils

import (
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

var (
	limiter *rate.Limiter
	once    sync.Once
)

func initRateLimiter() {
	limiter = rate.NewLimiter(rate.Limit(1000), 5000)
}

func RateLimitMiddleware(next http.Handler) http.Handler {
	once.Do(initRateLimiter)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
