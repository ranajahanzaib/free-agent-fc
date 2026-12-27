package main

import (
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

type bucket struct {
	start time.Time
	count int
}

func protect(next http.Handler) http.Handler {
	var mu sync.Mutex
	limits := map[string]bucket{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", token()[:16])
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "POST" {
			origin := r.Header.Get("Origin")
			if origin != "" && origin != os.Getenv("WEB_ORIGIN") {
				fail(w, 403, "Origin rejected")
				return
			}
			host, _, e := net.SplitHostPort(r.RemoteAddr)
			if e != nil {
				host = r.RemoteAddr
			}
			now := time.Now()
			key := host + ":writes"
			limit := 120
			if r.URL.Path == "/v1/auth/login" {
				key = host + ":login"
				limit = 30
			}
			mu.Lock()
			b := limits[key]
			if now.Sub(b.start) > time.Minute {
				b = bucket{start: now}
			}
			b.count++
			limits[key] = b
			if len(limits) > 10000 {
				for k, v := range limits {
					if now.Sub(v.start) > time.Minute {
						delete(limits, k)
					}
				}
			}
			mu.Unlock()
			if b.count > limit {
				w.Header().Set("Retry-After", "60")
				fail(w, 429, "Too many requests")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
