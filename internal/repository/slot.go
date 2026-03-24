package repository

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type SlotRepository interface {
	CreateManyIfNotExists(ctx context.Context, slots []domain.Slot) error
	GetByID(ctx context.Context, slotID string) (domain.Slot, bool, error)
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error)
}
