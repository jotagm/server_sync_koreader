package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"koreader-server/config"
	"koreader-server/internal/api"
	"koreader-server/internal/repository"
)

func main() {
	fmt.Println("koreader-server starting...")

	cfg := config.Load()
	ctx := context.Background()

	pool := repository.ConexaoAoBanco(ctx, cfg.DatabaseURL)

	defer pool.Close()

	repository.Migrate(ctx, pool)

	initServer := fmt.Sprintf(":%s", cfg.Port)
	appRouter := api.NewRouter(pool)
	log.Printf("server rodando em %s", initServer)
	if err := http.ListenAndServe(initServer, appRouter); err != nil {
		log.Fatalf("erro ao subir servidor %v", err)
	}
}
