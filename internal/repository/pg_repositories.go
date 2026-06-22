package repository

import (
	"context"

	"koreader-server/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxUserRepository implementa UserRepository usando pgxpool.
type PgxUserRepository struct{ pool *pgxpool.Pool }

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &PgxUserRepository{pool: pool}
}

func (r *PgxUserRepository) BuscarUsuarioPorUsername(ctx context.Context, username string) (*domain.User, error) {
	return BuscarUsuarioPorUsername(ctx, r.pool, username)
}

func (r *PgxUserRepository) CriarUsuario(ctx context.Context, username, passwordHash string) error {
	return CriarUsuario(ctx, r.pool, username, passwordHash)
}

// PgxProgressRepository implementa ProgressRepository usando pgxpool.
type PgxProgressRepository struct{ pool *pgxpool.Pool }

func NewProgressRepository(pool *pgxpool.Pool) ProgressRepository {
	return &PgxProgressRepository{pool: pool}
}

func (r *PgxProgressRepository) SalvarProgresso(ctx context.Context, p *domain.Progress) error {
	return SalvarProgresso(ctx, r.pool, p)
}

func (r *PgxProgressRepository) BuscarProgresso(ctx context.Context, userID int, document string) (*domain.Progress, error) {
	return BuscarProgresso(ctx, r.pool, userID, document)
}

func (r *PgxProgressRepository) ListarProgressos(ctx context.Context, userID int) ([]domain.Progress, error) {
	return ListarProgressos(ctx, r.pool, userID)
}

// PgxDeliveryRepository implementa DeliveryRepository usando pgxpool.
type PgxDeliveryRepository struct{ pool *pgxpool.Pool }

func NewDeliveryRepository(pool *pgxpool.Pool) DeliveryRepository {
	return &PgxDeliveryRepository{pool: pool}
}

func (r *PgxDeliveryRepository) EnfileirarLivro(ctx context.Context, userID int, filename string, content []byte) (int, error) {
	return EnfileirarLivro(ctx, r.pool, userID, filename, content)
}

func (r *PgxDeliveryRepository) BuscarPendentes(ctx context.Context, userID int) ([]domain.Delivery, error) {
	ptrs, err := BuscarPendentes(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Delivery, 0, len(ptrs))
	for _, p := range ptrs {
		result = append(result, *p)
	}
	return result, nil
}

func (r *PgxDeliveryRepository) BuscarLivroPorID(ctx context.Context, id, userID int) (*domain.Delivery, error) {
	return BuscarLivroPorID(ctx, r.pool, id, userID)
}

func (r *PgxDeliveryRepository) MarcarComoEntregue(ctx context.Context, id, userID int) error {
	return MarcarComoEntregue(ctx, r.pool, id, userID)
}
