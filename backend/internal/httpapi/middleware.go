package httpapi

import (
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type rateBucket struct {
	start time.Time
	count int
}

type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]rateBucket
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]rateBucket)}
}

func (l *rateLimiter) allow(key string, limit int, window time.Duration, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buckets) > 5000 {
		for existing, bucket := range l.buckets {
			if now.Sub(bucket.start) >= window {
				delete(l.buckets, existing)
			}
		}
	}
	bucket, ok := l.buckets[key]
	if !ok || now.Sub(bucket.start) >= window {
		l.buckets[key] = rateBucket{start: now, count: 1}
		return true, 0
	}
	if bucket.count >= limit {
		return false, window - now.Sub(bucket.start)
	}
	bucket.count++
	l.buckets[key] = bucket
	return true, 0
}

func (a *API) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		limit := envInt("RATE_LIMIT_MAX", 100)
		window := time.Duration(envInt("RATE_LIMIT_WINDOW", 15)) * time.Minute
		if allowed, retry := a.limits.allow("api:"+clientIP(r), limit, window, time.Now()); !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(max(1, int(retry.Seconds()))))
			write(w, http.StatusTooManyRequests, map[string]any{"status": "error", "message": "Too many requests from this IP, please try again later"})
			return
		}
		contactPath := strings.TrimRight(r.URL.Path, "/")
		if contactPath == "/api/contact" || contactPath == "/api/contacts" {
			contactLimit := envInt("CONTACT_RATE_LIMIT_MAX", 8)
			if allowed, retry := a.limits.allow("contact:"+clientIP(r), contactLimit, 15*time.Minute, time.Now()); !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(max(1, int(retry.Seconds()))))
				write(w, http.StatusTooManyRequests, map[string]any{"status": "error", "message": "Too many inquiry submissions from this IP, please try again later"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(envValue(key, ""))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func clientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func (a *API) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-DNS-Prefetch-Control", "off")
		w.Header().Set("X-Download-Options", "noopen")
		w.Header().Set("X-Permitted-Cross-Domain-Policies", "none")
		w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		next.ServeHTTP(w, r)
	})
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	write(w, http.StatusNotFound, map[string]any{
		"status":  "error",
		"message": "Cannot find " + r.URL.RequestURI() + " on this server",
	})
}

func (a *API) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("HTTP handler panic: %v", recovered)
				write(w, http.StatusInternalServerError, map[string]any{"status": "error", "message": "An internal server error occurred"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *statusRecorder) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (a *API) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		log.Printf("%s %s %d %s", r.Method, r.URL.RequestURI(), status, time.Since(start).Round(time.Millisecond))
	})
}
