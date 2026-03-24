package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	created := user
	if created.ID == "" {
		created.ID = uuid.NewString()
	}

	const query = `
		INSERT INTO users (id, email, role, password_hash)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET role = EXCLUDED.role
		RETURNING id, email, role, created_at
	`

	if err := r.db.QueryRowContext(ctx, query, created.ID, created.Email, created.Role, nil).Scan(
		&created.ID,
		&created.Email,
		&created.Role,
		&created.CreatedAt,
	); err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}

	return created, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, bool, error) {
	const query = `
		SELECT id, email, role, created_at
		FROM users
		WHERE email = $1
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, false, nil
		}

		return domain.User{}, false, fmt.Errorf("get user by email: %w", err)
	}

	return user, true, nil
}
