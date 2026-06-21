package repository

import (
	"context"

	"koreader-server/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnfileirarLivro(ctx context.Context, pool *pgxpool.Pool, userID int, filename string, content []byte) (int, error) {
	var id int
	err := pool.QueryRow(ctx, `
		INSERT INTO delivery_queue (user_id, filename, content)
		VALUES ($1, $2, $3)
		RETURNING id
	`, userID, filename, content).Scan(&id)
	return id, err
}

func BuscarPendentes(ctx context.Context, pool *pgxpool.Pool, userID int) ([]*domain.Delivery, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, user_id, filename, delivered, created_at
		FROM delivery_queue
		WHERE user_id = $1 AND delivered = FALSE
		ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*domain.Delivery
	for rows.Next() {
		d := &domain.Delivery{}
		if err := rows.Scan(&d.ID, &d.UserID, &d.Filename, &d.Delivered, &d.CreatedAt); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, d)
	}
	return deliveries, nil
}

func BuscarLivroPorID(ctx context.Context, pool *pgxpool.Pool, id, userID int) (*domain.Delivery, error) {
	d := &domain.Delivery{}
	err := pool.QueryRow(ctx, `
		SELECT id, user_id, filename, content, delivered, created_at
		FROM delivery_queue
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(&d.ID, &d.UserID, &d.Filename, &d.Content, &d.Delivered, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func MarcarComoEntregue(ctx context.Context, pool *pgxpool.Pool, id, userID int) error {
	_, err := pool.Exec(ctx, `
		DELETE FROM delivery_queue
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	return err
}
