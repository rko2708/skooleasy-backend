package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/skooleasy/skooleasy-backend/internal/platform/authn"
)

type contextKey string

const identityKey contextKey = "identity"

func RequireAuth(manager authn.Manager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondUnauthorized(w, `{"error":"missing authorization header"}`)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			respondUnauthorized(w, `{"error":"invalid authorization header"}`)
			return
		}

		identity, err := manager.ParseAccessToken(token)
		if err != nil {
			respondUnauthorized(w, `{"error":"invalid or expired access token"}`)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey, identity)))
	})
}

func IdentityFromContext(ctx context.Context) (authn.Identity, bool) {
	identity, ok := ctx.Value(identityKey).(authn.Identity)
	return identity, ok
}

func respondUnauthorized(w http.ResponseWriter, payload string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(payload))
}
