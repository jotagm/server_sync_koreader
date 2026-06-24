package api

import (
	"net/http"

	"koreader-server/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool) http.Handler {
	users := repository.NewUserRepository(pool)
	progress := repository.NewProgressRepository(pool)
	delivery := repository.NewDeliveryRepository(pool)

	r := chi.NewRouter()
	r.Use(CORSMiddleware)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("health check 200"))
	})

	authHandler := NewAuthHandler(users)
	r.Post("/users/create", authHandler.CriarUsuario)
	r.Get("/users/auth", authHandler.AutenticarUsuario)

	sync := NewSyncHandler(progress)
	del := NewDeliveryHandler(delivery)

	r.Group(func(r chi.Router) {
		r.Use(BasicAuthMiddleware(users))
		r.Put("/syncs/progress", sync.Sincronizar)
		r.Get("/syncs/progress", sync.ListarProgressos)
		r.Get("/syncs/progress/{document}", sync.BuscarLeituraPorIdUsuario)
		r.Post("/queue", del.EnfileirarLivro)
		r.Get("/queue/pending", del.BuscarPendentes)
		r.Get("/books/{id}/download", del.DownloadLivro)
		r.Delete("/queue/{id}", del.ConfirmarEntrega)
	})

	return r
}
