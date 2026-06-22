package api

import (
	"encoding/json"
	"net/http"

	"koreader-server/internal/domain"
	"koreader-server/internal/repository"

	"github.com/go-chi/chi/v5"
)

type SyncHandler struct {
	progress repository.ProgressRepository
}

func NewSyncHandler(progress repository.ProgressRepository) *SyncHandler {
	return &SyncHandler{progress: progress}
}

type syncRequest struct {
	Document   string  `json:"document"`
	Progress   string  `json:"progress"`
	Percentage float64 `json:"percentage"`
	Device     string  `json:"device"`
	DeviceID   string  `json:"device_id"`
	Metadata   string  `json:"metadata"`
}

func (h *SyncHandler) Sincronizar(w http.ResponseWriter, r *http.Request) {
	var req syncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "body inválido", http.StatusBadRequest)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	p := &domain.Progress{
		UserID:     userID,
		Document:   req.Document,
		Progress:   req.Progress,
		Percentage: req.Percentage,
		Device:     req.Device,
	}

	if err := h.progress.SalvarProgresso(r.Context(), p); err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *SyncHandler) ListarProgressos(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	progressos, err := h.progress.ListarProgressos(r.Context(), userID)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	if progressos == nil {
		progressos = []domain.Progress{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(progressos)
}

func (h *SyncHandler) BuscarLeituraPorIdUsuario(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "não autenticado", http.StatusUnauthorized)
		return
	}

	document := chi.URLParam(r, "document")

	p, err := h.progress.BuscarProgresso(r.Context(), userID, document)
	if err != nil {
		http.Error(w, "progresso não encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
