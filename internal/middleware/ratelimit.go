package middleware

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/alok-mishra143/ratelimit/internal/limiter"
)

func RateLimit(l limiter.Limiter, prefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip == "" {
			ip = r.RemoteAddr
		}

		result, err := l.Allow(r.Context(), prefix+":"+ip)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		h := w.Header()
		h.Set("X-RateLimit-Limit", strconv.Itoa(result.Limit))
		h.Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		h.Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))

		if !result.Allowed {
			remain := max(1, int(time.Until(result.ResetAt).Seconds()))
			h.Set("Retry-After", strconv.Itoa(remain))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
