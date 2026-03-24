package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	created := booking
	if created.ID == "" {
		created.ID = uuid.NewString()
	}

	const query = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.SlotID,
		created.UserID,
		created.Status,
		created.ConferenceLink,
	).Scan(&created.CreatedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Booking{}, domain.ErrSlotBooked
		}

		return domain.Booking{}, fmt.Errorf("insert booking: %w", err)
	}

	return created, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, bookingID string) (domain.Booking, bool, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`

	var booking domain.Booking
	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Booking{}, false, nil
		}

		return domain.Booking{}, false, fmt.Errorf("get booking by id: %w", err)
	}

	return booking, true, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, bookingID string) (domain.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = $2
		WHERE id = $1
		RETURNING id, slot_id, user_id, status, conference_link, created_at
	`

	var booking domain.Booking
	if err := r.db.QueryRowContext(ctx, query, bookingID, domain.BookingStatusCancelled).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
	); err != nil {
		return domain.Booking{}, fmt.Errorf("cancel booking: %w", err)
	}

	return booking, nil
}

func (r *BookingRepository) ListByUserIDFuture(ctx context.Context, userID string, now time.Time) ([]domain.Booking, error) {
	const query = `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1
			AND s.start_time >= $2
		ORDER BY s.start_time ASC, b.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("list future bookings by user id: %w", err)
	}
	defer rows.Close()

	return scanBookings(rows)
}

func (r *BookingRepository) ListPaginated(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	const totalQuery = `
		SELECT COUNT(*)
		FROM bookings
	`

	var total int
	if err := r.db.QueryRowContext(ctx, totalQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	offset := (page - 1) * pageSize

	const listQuery = `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, listQuery, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings paginated: %w", err)
	}
	defer rows.Close()

	bookings, err := scanBookings(rows)
	if err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}

func scanBookings(rows *sql.Rows) ([]domain.Booking, error) {
	bookings := make([]domain.Booking, 0)
	for rows.Next() {
		var booking domain.Booking
		if err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
	}

	return bookings, nil
}
