package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/skooleasy/skooleasy-backend/internal/config"
)

func TestHealthz(t *testing.T) {
	handler := New(config.Load(), nil)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
}

func TestProtectedRouteRequiresAuth(t *testing.T) {
	handler := New(config.Load(), nil)
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.Code)
	}
}
