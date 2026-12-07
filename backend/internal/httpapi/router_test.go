package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRouterRegistersCatalogAndAuthRoutes(t *testing.T) {
	handler := New(nil, nil)

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodGet, "/api/tours/featured", http.StatusServiceUnavailable},
		{http.MethodGet, "/api/hotels/search?query=safari", http.StatusServiceUnavailable},
		{http.MethodGet, "/api/reviews/hotel/test-hotel", http.StatusServiceUnavailable},
		{http.MethodPost, "/api/auth/register", http.StatusServiceUnavailable},
		{http.MethodPost, "/api/auth/google", http.StatusServiceUnavailable},
		{http.MethodPost, "/api/tours", http.StatusServiceUnavailable},
		{http.MethodGet, "/api/admin/payments", http.StatusServiceUnavailable},
		{http.MethodGet, "/api/admin/travel-funds", http.StatusServiceUnavailable},
		{http.MethodPost, "/api/contact/not-a-route", http.StatusNotFound},
		{http.MethodGet, "/not-a-route", http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.want, response.Body.String())
			}
			if test.want != http.StatusOK {
				var payload map[string]any
				if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
					t.Fatalf("response is not JSON: %v", err)
				}
			}
		})
	}
}

func TestStaticUploadsAreServedFromConfiguredDirectory(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "image.jpg"), []byte("image-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UPLOADS_DIR", directory)

	response := httptest.NewRecorder()
	New(nil, nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/uploads/image.jpg", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET /uploads/image.jpg = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.String() != "image-content" {
		t.Fatalf("response body = %q, want uploaded file contents", response.Body.String())
	}
}

func TestContactRateLimitAppliesToTrailingSlashRoute(t *testing.T) {
	t.Setenv("CONTACT_RATE_LIMIT_MAX", "1")
	handler := New(nil, nil)

	for _, path := range []string{"/api/contact", "/api/contact/"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, path, nil))
		want := http.StatusServiceUnavailable
		if path == "/api/contact/" {
			want = http.StatusTooManyRequests
		}
		if response.Code != want {
			t.Fatalf("POST %s = %d, want %d; body: %s", path, response.Code, want, response.Body.String())
		}
	}
}

func TestParseTokenDuration(t *testing.T) {
	tests := []struct {
		value string
		want  time.Duration
	}{
		{"15m", 15 * time.Minute},
		{"90d", 90 * 24 * time.Hour},
		{"3600", time.Hour},
	}
	for _, test := range tests {
		got, err := parseTokenDuration(test.value)
		if err != nil {
			t.Fatalf("parseTokenDuration(%q): %v", test.value, err)
		}
		if got != test.want {
			t.Errorf("parseTokenDuration(%q) = %s, want %s", test.value, got, test.want)
		}
	}
	if _, err := parseTokenDuration("0s"); err == nil {
		t.Fatal("expected invalid zero duration to fail")
	}
}

func TestRateLimiterWindow(t *testing.T) {
	limiter := newRateLimiter()
	now := time.Now()
	if allowed, _ := limiter.allow("client", 1, time.Minute, now); !allowed {
		t.Fatal("first request should pass")
	}
	if allowed, retry := limiter.allow("client", 1, time.Minute, now.Add(time.Second)); allowed || retry <= 0 {
		t.Fatal("second request should be rate limited with a retry duration")
	}
	if allowed, _ := limiter.allow("client", 1, time.Minute, now.Add(time.Minute)); !allowed {
		t.Fatal("request after the window should pass")
	}
}
