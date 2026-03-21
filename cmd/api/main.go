package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/config"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/migrations"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/postgres"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg := config.Load()

	db, err := postgres.NewDB(cfg.Postgres)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer db.Close()

	if err := migrations.Up(db, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           http.NewServeMux(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	log.Printf("server is starting on %s", cfg.HTTP.Address)

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown server: %v", err)
	}
}
