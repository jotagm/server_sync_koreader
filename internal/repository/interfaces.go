package repository

import (
	"context"

	"koreader-server/internal/domain"
)

type UserRepository interface {
	BuscarUsuarioPorUsername(ctx context.Context, username string) (*domain.User, error)
	CriarUsuario(ctx context.Context, username, passwordHash string) error
}

type ProgressRepository interface {
	SalvarProgresso(ctx context.Context, p *domain.Progress) error
	BuscarProgresso(ctx context.Context, userID int, document string) (*domain.Progress, error)
	ListarProgressos(ctx context.Context, userID int) ([]domain.Progress, error)
}

type DeliveryRepository interface {
	EnfileirarLivro(ctx context.Context, userID int, filename string, content []byte) (int, error)
	BuscarPendentes(ctx context.Context, userID int) ([]domain.Delivery, error)
	BuscarLivroPorID(ctx context.Context, id, userID int) (*domain.Delivery, error)
	MarcarComoEntregue(ctx context.Context, id, userID int) error
}
