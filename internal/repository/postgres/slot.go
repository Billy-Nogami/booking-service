package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type SlotRepository struct {
	db *sql.DB
}

func NewSlotRepository(db *sql.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) CreateManyIfNotExists(ctx context.Context, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	const query = `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, start_time, end_time) DO NOTHING
	`

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin slot transaction: %w", err)
	}

	for _, slot := range slots {
		slotID := slot.ID
		if slotID == "" {
			slotID = uuid.NewString()
		}

		if _, err := tx.ExecContext(ctx, query, slotID, slot.RoomID, slot.StartTime, slot.EndTime); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("insert slot: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit slot transaction: %w", err)
	}

	return nil
}

func (r *SlotRepository) GetByID(ctx context.Context, slotID string) (domain.Slot, bool, error) {
	const query = `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE id = $1
	`

	var slot domain.Slot
	err := r.db.QueryRowContext(ctx, query, slotID).Scan(
		&slot.ID,
		&slot.RoomID,
		&slot.StartTime,
		&slot.EndTime,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Slot{}, false, nil
		}

		return domain.Slot{}, false, fmt.Errorf("get slot by id: %w", err)
	}

	return slot, true, nil
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	startOfDay := date.UTC()
	endOfDay := startOfDay.Add(24 * time.Hour)

	const query = `
		SELECT s.id, s.room_id, s.start_time, s.end_time
		FROM slots s
		LEFT JOIN bookings b
			ON b.slot_id = s.id
			AND b.status = 'active'
		WHERE s.room_id = $1
			AND s.start_time >= $2
			AND s.start_time < $3
			AND b.id IS NULL
		ORDER BY s.start_time ASC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("select available slots: %w", err)
	}
	defer rows.Close()

	slots := make([]domain.Slot, 0)
	for rows.Next() {
		var slot domain.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.StartTime, &slot.EndTime); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}

		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate slots: %w", err)
	}

	return slots, nil
}
