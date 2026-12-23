package middleware

import (
	"context"
	"net/http"
	"redditclone/internal/model"
	"strings"
)

type contextKey string

const userContextKey contextKey = "user"

func WithUser(ctx context.Context, user model.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func UserFromContext(ctx context.Context) (model.User, bool) {
	user, ok := ctx.Value(userContextKey).(model.User)
	return user, ok
}

func MiddlewareCheckJWT(validateToken func(string) (model.User, error)) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				http.Error(w, "unathorized", http.StatusUnauthorized)
				return
			}

			token := strings.TrimSpace(parts[1])
			user, err := validateToken(token)
			if err != nil {
				http.Error(w, "unathorized", http.StatusUnauthorized)
				return
			}

			ctx := WithUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
