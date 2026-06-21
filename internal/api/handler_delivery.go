package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"koreader-server/internal/repository"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxUploadSize = 64 << 20 // 64MB

type DeliveryHandler struct {
	pool *pgxpool.Pool
}

func NewDeliveryHandler(pool *pgxpool.Pool) *DeliveryHandler {
	return &DeliveryHandler{pool: pool}
}

func (h *DeliveryHandler) EnfileirarLivro(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "arquivo muito grande ou form inválido", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "campo 'file' ausente", http.StatusBadRequest)
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "erro ao ler arquivo", http.StatusInternalServerError)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	id, err := repository.EnfileirarLivro(r.Context(), h.pool, userID, header.Filename, content)
	if err != nil {
		http.Error(w, "erro ao enfileirar livro", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}

func (h *DeliveryHandler) BuscarPendentes(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	deliveries, err := repository.BuscarPendentes(r.Context(), h.pool, userID)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	type item struct {
		ID       int    `json:"id"`
		Filename string `json:"filename"`
	}

	result := make([]item, 0, len(deliveries))
	for _, d := range deliveries {
		result = append(result, item{ID: d.ID, Filename: d.Filename})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *DeliveryHandler) DownloadLivro(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	d, err := repository.BuscarLivroPorID(r.Context(), h.pool, id, userID)
	if err != nil {
		http.Error(w, "livro não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, d.Filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(d.Content)))
	w.Write(d.Content)
}

func (h *DeliveryHandler) ConfirmarEntrega(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	if err := repository.MarcarComoEntregue(r.Context(), h.pool, id, userID); err != nil {
		http.Error(w, "erro ao confirmar entrega", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
