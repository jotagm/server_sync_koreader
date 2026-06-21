package repository

import (
	"context"
	"koreader-server/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SalvarProgresso(ctx context.Context, pool *pgxpool.Pool, p *domain.Progress) error {
	_, err := pool.Exec(ctx, `
        INSERT INTO progress (user_id, document, progress, percentage, device, updated_at)
        VALUES ($1, $2, $3, $4, $5, NOW())
        ON CONFLICT (user_id, document) DO UPDATE SET
            progress   = EXCLUDED.progress,
            percentage = EXCLUDED.percentage,
            device     = EXCLUDED.device,
            updated_at = NOW()
    `, p.UserID, p.Document, p.Progress, p.Percentage, p.Device)
	return err
}

func ListarProgressos(ctx context.Context, pool *pgxpool.Pool, userID int) ([]domain.Progress, error) {
	rows, err := pool.Query(ctx, `
        SELECT id, user_id, document, progress, percentage, device, updated_at
        FROM progress
        WHERE user_id = $1
        ORDER BY updated_at DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var progressos []domain.Progress
	for rows.Next() {
		var p domain.Progress
		if err := rows.Scan(&p.ID, &p.UserID, &p.Document, &p.Progress, &p.Percentage, &p.Device, &p.UpdatedAt); err != nil {
			return nil, err
		}
		progressos = append(progressos, p)
	}
	return progressos, nil
}

func BuscarProgresso(ctx context.Context, pool *pgxpool.Pool, userID int, document string) (*domain.Progress, error) {
	progress := &domain.Progress{}
	err := pool.QueryRow(ctx, `
        SELECT id, user_id, document, progress, percentage, device, updated_at
        FROM progress
        WHERE user_id = $1 AND document = $2
    `, userID, document).Scan(
		&progress.ID,
		&progress.UserID,
		&progress.Document,
		&progress.Progress,
		&progress.Percentage,
		&progress.Device,
		&progress.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return progress, nil
}
