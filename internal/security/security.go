package security

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

// SecurityHeaders attaches strict baseline HTTP security headers.
// External font CDNs are intentionally disallowed; stylesheets use local fonts.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// NoStore marks responses containing personal/private data as non-cacheable.
func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, private")
		w.Header().Set("Pragma", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// Redact returns a safe placeholder for secret or sensitive values in logs.
func Redact(value string) string {
	if strings.TrimSpace(value) == "" {
		return "<empty>"
	}
	return "<redacted>"
}

// LocalAccessGuard enforces that private endpoints cannot be served without
// auth unless explicitly running in local loopback read-only watch mode.
func LocalAccessGuard(disableLogin bool, loopbackOnly bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !disableLogin || !loopbackOnly {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"auth_required","message":"Authentication is required for private routes"}}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GenerateTokenHex returns n cryptographically random bytes encoded as lowercase hex.
func GenerateTokenHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
