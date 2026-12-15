package middleware

import (
	"context"
	"net/http"

	"rrspace/backend/internal/models"
)

type contextKey string

const userContextKey contextKey = "user"
const sessionSecretContextKey contextKey = "sessionSecret"

func withSessionSecret(ctx context.Context, secret string) context.Context {
	return context.WithValue(ctx, sessionSecretContextKey, secret)
}

func getSessionSecretFromContext(r *http.Request) string {
	if s, ok := r.Context().Value(sessionSecretContextKey).(string); ok {
		return s
	}
	return ""
}

// GetUserFromContext zwraca użytkownika z kontekstu
func GetUserFromContext(r *http.Request) *models.User {
	if u, ok := r.Context().Value(userContextKey).(*models.User); ok {
		return u
	}
	return nil
}

func WithUser(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// AuthMiddleware — waliduje token Appwrite / JWT
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
   cookie, err := r.Cookie("appwrite_session")
   if err != nil || cookie.Value == "" {
   	http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
   	return
   }

   ctx := WithSessionSecret(r.Context(), cookie.Value)
   ctx = WithUser(ctx, user)
   next.ServeHTTP(w, r.WithContext(ctx))
	})
}
