package middleware

import (
	"net"
	"net/http"
	"time"

	"github.com/go-chi/httprate"
)

// RateLimitByIP limits each IP to requestsPerWindow requests per minute.
func RateLimitByIP(requestsPerWindow int) func(http.Handler) http.Handler {
	return httprate.LimitByIP(requestsPerWindow, time.Minute)
}

// RateLimitLogin is a stricter limiter for auth endpoints (10 req/min per IP).
func RateLimitLogin() func(http.Handler) http.Handler {
	return httprate.Limit(
		10,
		time.Minute,
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			return "login:" + ip, nil
		}),
	)
}
