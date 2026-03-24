package repository

import (
	"context"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type BookingRepository interface {
	Create(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	GetByID(ctx context.Context, bookingID string) (domain.Booking, bool, error)
	Cancel(ctx context.Context, bookingID string) (domain.Booking, error)
	ListByUserIDFuture(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error)
	ListPaginated(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
}
