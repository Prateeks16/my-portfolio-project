package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health/", nil)
	rec := httptest.NewRecorder()

	newRouter(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	// Encode ends its output with a newline.
	want := "{\"status\":\"ok\"}\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("expected body %q, got %q", want, got)
	}
}

func TestHealthRejectsPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/health/", nil)
	rec := httptest.NewRecorder()

	newRouter(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status code %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_PORT", "9000")

	if got := getEnv("TEST_PORT", "8080"); got != "9000" {
		t.Errorf("expected TEST_PORT value %q, got %q", "9000", got)
	}
}

func TestGetEnvFallback(t *testing.T) {
	// An empty value counts as not set.
	t.Setenv("TEST_PORT", "")

	if got := getEnv("TEST_PORT", "8080"); got != "8080" {
		t.Errorf("expected fallback %q, got %q", "8080", got)
	}
}

func TestAllowCORS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health/", nil)
	req.Header.Set("Origin", "https://prateeks16.in")
	rec := httptest.NewRecorder()

	allowCORS(newRouter(nil)).ServeHTTP(rec, req)

	got := rec.Header().Get("Access-Control-Allow-Origin")
	if got != "https://prateeks16.in" {
		t.Errorf("expected allowed origin %q, got %q", "https://prateeks16.in", got)
	}
}

func TestBlockCORS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health/", nil)
	req.Header.Set("Origin", "https://evil.com")
	rec := httptest.NewRecorder()

	allowCORS(newRouter(nil)).ServeHTTP(rec, req)
	got := rec.Header().Get("Access-Control-Allow-Origin")
	if got != "" {
		t.Errorf("expected no allowed origin, got %q", got)
	}
}

func TestPreflight(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/health/", nil)
	req.Header.Set("Origin", "https://prateeks16.in")
	rec := httptest.NewRecorder()

	allowCORS(newRouter(nil)).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status code %d, got %d", http.StatusNoContent, rec.Code)
	}

	want := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != want {
		t.Errorf("expected allowed methods %q, got %q", want, got)
	}
}

func TestRecoverPanic(t *testing.T) {
	crash := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	recoverPanic(crash).ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status code %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
