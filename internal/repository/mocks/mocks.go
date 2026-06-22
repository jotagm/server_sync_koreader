package mocks

import (
	"context"

	"koreader-server/internal/domain"
)

// MockUserRepository permite controlar o comportamento nos testes.
type MockUserRepository struct {
	Usuario  *domain.User
	Err      error
	CriarErr error
}

func (m *MockUserRepository) BuscarUsuarioPorUsername(_ context.Context, _ string) (*domain.User, error) {
	return m.Usuario, m.Err
}

func (m *MockUserRepository) CriarUsuario(_ context.Context, _, _ string) error {
	return m.CriarErr
}

// MockProgressRepository controla respostas de progresso nos testes.
type MockProgressRepository struct {
	Progresso  *domain.Progress
	Progressos []domain.Progress
	Err        error
}

func (m *MockProgressRepository) SalvarProgresso(_ context.Context, _ *domain.Progress) error {
	return m.Err
}

func (m *MockProgressRepository) BuscarProgresso(_ context.Context, _ int, _ string) (*domain.Progress, error) {
	return m.Progresso, m.Err
}

func (m *MockProgressRepository) ListarProgressos(_ context.Context, _ int) ([]domain.Progress, error) {
	return m.Progressos, m.Err
}

// MockDeliveryRepository controla respostas de entrega nos testes.
type MockDeliveryRepository struct {
	ID         int
	Delivery   *domain.Delivery
	Deliveries []domain.Delivery
	Err        error
}

func (m *MockDeliveryRepository) EnfileirarLivro(_ context.Context, _ int, _ string, _ []byte) (int, error) {
	return m.ID, m.Err
}

func (m *MockDeliveryRepository) BuscarPendentes(_ context.Context, _ int) ([]domain.Delivery, error) {
	return m.Deliveries, m.Err
}

func (m *MockDeliveryRepository) BuscarLivroPorID(_ context.Context, _, _ int) (*domain.Delivery, error) {
	return m.Delivery, m.Err
}

func (m *MockDeliveryRepository) MarcarComoEntregue(_ context.Context, _, _ int) error {
	return m.Err
}
