package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"koreader-server/internal/api"
	"koreader-server/internal/domain"
	"koreader-server/internal/repository/mocks"
)

// errFake é um erro genérico reutilizado nos testes.
var errFake = errors.New("erro simulado")

// ctxComUsuario injeta um user_id no contexto, simulando o middleware de auth.
func ctxComUsuario(r *http.Request, userID int) *http.Request {
	ctx := context.WithValue(r.Context(), api.ExportedUserContextKey, userID)
	return r.WithContext(ctx)
}

func TestSincronizar_Sucesso(t *testing.T) {
	mock := &mocks.MockProgressRepository{}
	handler := api.NewSyncHandler(mock)

	body, _ := json.Marshal(map[string]interface{}{
		"document":   "livro.pdf",
		"progress":   "page:42",
		"percentage": 0.42,
		"device":     "Kindle",
	})

	req := httptest.NewRequest(http.MethodPut, "/syncs/progress", bytes.NewReader(body))
	req = ctxComUsuario(req, 1)
	rec := httptest.NewRecorder()

	handler.Sincronizar(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}
}

func TestSincronizar_BodyInvalido(t *testing.T) {
	mock := &mocks.MockProgressRepository{}
	handler := api.NewSyncHandler(mock)

	req := httptest.NewRequest(http.MethodPut, "/syncs/progress", bytes.NewReader([]byte("inválido")))
	req = ctxComUsuario(req, 1)
	rec := httptest.NewRecorder()

	handler.Sincronizar(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, obtido %d", rec.Code)
	}
}

func TestSincronizar_ErroRepository(t *testing.T) {
	mock := &mocks.MockProgressRepository{Err: errFake}
	handler := api.NewSyncHandler(mock)

	body, _ := json.Marshal(map[string]interface{}{"document": "livro.pdf", "percentage": 0.1})
	req := httptest.NewRequest(http.MethodPut, "/syncs/progress", bytes.NewReader(body))
	req = ctxComUsuario(req, 1)
	rec := httptest.NewRecorder()

	handler.Sincronizar(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("esperado 500, obtido %d", rec.Code)
	}
}

func TestListarProgressos_Sucesso(t *testing.T) {
	mock := &mocks.MockProgressRepository{
		Progressos: []domain.Progress{
			{ID: 1, Document: "livro.pdf", Percentage: 0.5, Device: "Kindle", UpdatedAt: time.Now()},
			{ID: 2, Document: "outro.epub", Percentage: 0.9, Device: "Kobo", UpdatedAt: time.Now()},
		},
	}
	handler := api.NewSyncHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/syncs/progress", nil)
	req = ctxComUsuario(req, 1)
	rec := httptest.NewRecorder()

	handler.ListarProgressos(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}

	var result []domain.Progress
	if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
		t.Fatalf("resposta não é JSON válido: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("esperado 2 itens, obtido %d", len(result))
	}
}

func TestListarProgressos_Vazio(t *testing.T) {
	mock := &mocks.MockProgressRepository{Progressos: nil}
	handler := api.NewSyncHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/syncs/progress", nil)
	req = ctxComUsuario(req, 1)
	rec := httptest.NewRecorder()

	handler.ListarProgressos(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}

	var result []domain.Progress
	json.NewDecoder(rec.Body).Decode(&result)
	if result == nil {
		t.Error("esperado array vazio [], obtido null")
	}
}
