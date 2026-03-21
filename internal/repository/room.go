package repository

import (
	"context"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type RoomRepository interface {
	Create(ctx context.Context, room domain.Room) (domain.Room, error)
	List(ctx context.Context) ([]domain.Room, error)
	ExistsByID(ctx context.Context, roomID string) (bool, error)
}
