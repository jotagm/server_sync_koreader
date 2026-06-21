package api

import (
	"context"
	"net/http"

	"koreader-server/internal/repository"
	"koreader-server/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type contextKey string

const userContextKey contextKey = "user_id"

func BasicAuthMiddleware(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			username := r.Header.Get("x-auth-user")
			password := r.Header.Get("x-auth-key")
			if username == "" || password == "" {
				http.Error(w, "autenticação necessária", http.StatusUnauthorized)
				return
			}

			user, err := repository.BuscarUsuarioPorUsername(r.Context(), pool, username)
			if err != nil || user == nil {
				http.Error(w, "credenciais inválidas", http.StatusUnauthorized)
				return
			}

			if !service.CheckPassword(user.Password, password) {
				http.Error(w, "credenciais inválidas", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, user.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userContextKey).(int)
	return id, ok
}
