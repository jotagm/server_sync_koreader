package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConexaoAoBanco(ctx context.Context, databaseURL string) *pgxpool.Pool {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("banco inacessível: %v", err)
	}

	log.Println("banco conectado")
	return pool
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
            id          SERIAL PRIMARY KEY,
            username    TEXT UNIQUE NOT NULL,
            password    TEXT NOT NULL,
            created_at  TIMESTAMPTZ DEFAULT NOW()
        )`,
		`CREATE TABLE IF NOT EXISTS progress (
            id          SERIAL PRIMARY KEY,
            user_id     INTEGER REFERENCES users(id),
            document    TEXT NOT NULL,
            progress    TEXT NOT NULL,
            percentage  REAL NOT NULL,
            device      TEXT,
            updated_at  TIMESTAMPTZ DEFAULT NOW(),
            UNIQUE(user_id, document)
        )`,
		`ALTER TABLE progress ALTER COLUMN percentage TYPE DOUBLE PRECISION`,
		`CREATE TABLE IF NOT EXISTS delivery_queue (
            id          SERIAL PRIMARY KEY,
            user_id     INTEGER REFERENCES users(id),
            filename    TEXT NOT NULL,
            content     BYTEA NOT NULL,
            delivered   BOOLEAN DEFAULT FALSE,
            created_at  TIMESTAMPTZ DEFAULT NOW()
        )`,
	}

	for _, q := range queries {
		if _, err := pool.Exec(ctx, q); err != nil {
			log.Fatalf("erro ao executar migration: %v", err)
		}
	}

	log.Println("migrations aplicadas")
}
