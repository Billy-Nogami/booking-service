package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type RoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, room domain.Room) (domain.Room, error) {
	created := domain.Room{
		ID:          uuid.NewString(),
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
	}

	const query = `
		INSERT INTO rooms (id, name, description, capacity)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.Name,
		created.Description,
		created.Capacity,
	).Scan(&created.CreatedAt); err != nil {
		return domain.Room{}, fmt.Errorf("insert room: %w", err)
	}

	return created, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]domain.Room, error) {
	const query = `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("select rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]domain.Room, 0)
	for rows.Next() {
		var room domain.Room
		var description sql.NullString
		var capacity sql.NullInt32
		var createdAt time.Time

		if err := rows.Scan(&room.ID, &room.Name, &description, &capacity, &createdAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}

		if description.Valid {
			room.Description = &description.String
		}

		if capacity.Valid {
			value := int(capacity.Int32)
			room.Capacity = &value
		}

		room.CreatedAt = createdAt
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return rooms, nil
}

func (r *RoomRepository) ExistsByID(ctx context.Context, roomID string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM rooms
			WHERE id = $1
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, roomID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check room exists by id: %w", err)
	}

	return exists, nil
}
