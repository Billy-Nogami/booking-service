package repository

import (
	"context"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, bool, error)
}
