package repository

import (
	"context"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error)
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
	GetByRoomID(ctx context.Context, roomID string) (domain.Schedule, bool, error)
}
