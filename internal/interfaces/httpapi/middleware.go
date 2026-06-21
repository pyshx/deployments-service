package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/pyshx/deployments-service/internal/infrastructure/auth"
)

// requireAuth rejects any request that doesn't carry a valid bearer token. The
// token's subject isn't needed downstream yet, so we only check validity.
func requireAuth(tokens *auth.TokenService, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r)
			if !ok {
				writeError(w, logger, http.StatusUnauthorized, "unauthorized",
					"missing or malformed Authorization header")
				return
			}
			if _, err := tokens.Verify(token); err != nil {
				writeError(w, logger, http.StatusUnauthorized, "unauthorized",
					"invalid or expired token")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// bearerToken pulls the token out of an "Authorization: Bearer <token>" header.
func bearerToken(r *http.Request) (string, bool) {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	return token, token != ""
}

// logRequests records one line per request with method, path, status, and how
// long it took. It wraps the whole mux, including unauthenticated routes.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}

// statusRecorder remembers the status code so the logger can report it; the
// ResponseWriter itself doesn't expose what was written.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
