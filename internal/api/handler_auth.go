package api

import (
	"encoding/json"
	"net/http"

	"koreader-server/internal/repository"
	"koreader-server/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	pool *pgxpool.Pool
}

func NewAuthHandler(pool *pgxpool.Pool) *AuthHandler {
	return &AuthHandler{pool: pool}
}

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) CriarUsuario(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "body inválido", http.StatusBadRequest)
		return
	}

	hash, err := service.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	if err := repository.CriarUsuario(r.Context(), h.pool, req.Username, hash); err != nil {
		http.Error(w, "usuário já existe", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *AuthHandler) AutenticarUsuario(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("x-auth-user")
	password := r.Header.Get("x-auth-key")
	if username == "" || password == "" {
		http.Error(w, "autenticação necessária", http.StatusUnauthorized)
		return
	}

	user, err := repository.BuscarUsuarioPorUsername(r.Context(), h.pool, username)
	if err != nil || user == nil {
		http.Error(w, "usuário não encontrado", http.StatusUnauthorized)
		return
	}

	if !service.CheckPassword(user.Password, password) {
		http.Error(w, "senha inválida", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
}
