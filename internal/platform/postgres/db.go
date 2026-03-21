package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/config"
)

func NewDB(cfg config.PostgresConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(int(cfg.MaxConns))

	if err := db.Ping(); err != nil {
		db.Close()

		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}
