package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health",
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("health check 200"))
		})

	authHandler := NewAuthHandler(pool)
	sync := NewSyncHandler(pool)
	r.Post("/users/create", authHandler.CriarUsuario)
	r.Get("/users/auth", authHandler.AutenticarUsuario)

	delivery := NewDeliveryHandler(pool)

	r.Group(func(r chi.Router) {
		r.Use(BasicAuthMiddleware(pool))
		r.Put("/syncs/progress", sync.Sincronizar)
		r.Get("/syncs/progress", sync.ListarProgressos)
		r.Get("/syncs/progress/{document}", sync.BuscarLeituraPorIdUsuario)

		r.Post("/queue", delivery.EnfileirarLivro)
		r.Get("/queue/pending", delivery.BuscarPendentes)
		r.Get("/books/{id}/download", delivery.DownloadLivro)
		r.Delete("/queue/{id}", delivery.ConfirmarEntrega)
	})

	return r

}
