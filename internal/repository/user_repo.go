package repository

import (
	"context"
	"koreader-server/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CriarUsuario(ctx context.Context, pool *pgxpool.Pool, username, passwordHash string) error {
	_, err := pool.Exec(ctx,
		"INSERT INTO users (username, password) VALUES ($1, $2)",
		username, passwordHash,
	)
	return err
}

func BuscarUsuarioPorUsername(ctx context.Context, pool *pgxpool.Pool, username string) (*domain.User, error) {
	user := &domain.User{}
	err := pool.QueryRow(ctx,
		"SELECT id, username, password, created_at FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)

	if err != nil {
		return nil, err
	}
	return user, nil
}
