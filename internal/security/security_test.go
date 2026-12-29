package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNoStoreSetsPrivateHeaders(t *testing.T) {
	h := NoStore(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/private/portfolio", nil))
	if got := rec.Header().Get("Cache-Control"); got != "no-store, private" {
		t.Fatalf("unexpected Cache-Control header: %q", got)
	}
}

func TestLocalAccessGuardBlocksNonLoopback(t *testing.T) {
	h := LocalAccessGuard(true, false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/private/portfolio", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when non-loopback, got %d", rec.Code)
	}
}

func TestRedact(t *testing.T) {
	if got := Redact("super-secret-value"); got != "<redacted>" {
		t.Fatalf("expected <redacted>, got %q", got)
	}
	if got := Redact(""); got != "<empty>" {
		t.Fatalf("expected <empty>, got %q", got)
	}
}
