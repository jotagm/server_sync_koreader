package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"koreader-server/internal/api"
	"koreader-server/internal/domain"
	"koreader-server/internal/repository/mocks"
	"koreader-server/internal/service"
)

func TestCriarUsuario_Sucesso(t *testing.T) {
	mock := &mocks.MockUserRepository{}
	handler := api.NewAuthHandler(mock)

	body, _ := json.Marshal(map[string]string{
		"username": "jota",
		"password": "1598",
	})

	req := httptest.NewRequest(http.MethodPost, "/users/create", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.CriarUsuario(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("esperado 201, obtido %d", rec.Code)
	}
}

func TestCriarUsuario_BodyInvalido(t *testing.T) {
	mock := &mocks.MockUserRepository{}
	handler := api.NewAuthHandler(mock)

	req := httptest.NewRequest(http.MethodPost, "/users/create", bytes.NewReader([]byte("não é json")))
	rec := httptest.NewRecorder()

	handler.CriarUsuario(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, obtido %d", rec.Code)
	}
}

func TestCriarUsuario_UsuarioJaExiste(t *testing.T) {
	mock := &mocks.MockUserRepository{CriarErr: errFake}
	handler := api.NewAuthHandler(mock)

	body, _ := json.Marshal(map[string]string{"username": "jota", "password": "1598"})
	req := httptest.NewRequest(http.MethodPost, "/users/create", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.CriarUsuario(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("esperado 409, obtido %d", rec.Code)
	}
}

func TestAutenticarUsuario_Sucesso(t *testing.T) {
	hash, _ := service.HashPassword("abc123")
	mock := &mocks.MockUserRepository{
		Usuario: &domain.User{ID: 1, Username: "jota", Password: hash, CreatedAt: time.Now()},
	}
	handler := api.NewAuthHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/users/auth", nil)
	req.Header.Set("x-auth-user", "jota")
	req.Header.Set("x-auth-key", "abc123")
	rec := httptest.NewRecorder()

	handler.AutenticarUsuario(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("esperado 200, obtido %d", rec.Code)
	}
}

func TestAutenticarUsuario_SenhErrada(t *testing.T) {
	hash, _ := service.HashPassword("senha_correta")
	mock := &mocks.MockUserRepository{
		Usuario: &domain.User{ID: 1, Username: "jota", Password: hash, CreatedAt: time.Now()},
	}
	handler := api.NewAuthHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/users/auth", nil)
	req.Header.Set("x-auth-user", "jota")
	req.Header.Set("x-auth-key", "senha_errada")
	rec := httptest.NewRecorder()

	handler.AutenticarUsuario(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, obtido %d", rec.Code)
	}
}

func TestAutenticarUsuario_HeadersAusentes(t *testing.T) {
	mock := &mocks.MockUserRepository{}
	handler := api.NewAuthHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/users/auth", nil)
	rec := httptest.NewRecorder()

	handler.AutenticarUsuario(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("esperado 401, obtido %d", rec.Code)
	}
}
