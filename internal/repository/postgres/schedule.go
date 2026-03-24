package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	created := domain.Schedule{
		ID:         uuid.NewString(),
		RoomID:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}

	daysOfWeek := make([]int16, 0, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		daysOfWeek = append(daysOfWeek, int16(day))
	}

	const query = `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
	`

	if _, err := r.db.ExecContext(ctx, query, created.ID, created.RoomID, daysOfWeek, created.StartTime, created.EndTime); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Schedule{}, domain.ErrScheduleExists
		}

		return domain.Schedule{}, fmt.Errorf("insert schedule: %w", err)
	}

	return created, nil
}

func (r *ScheduleRepository) ExistsByRoomID(ctx context.Context, roomID string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM schedules
			WHERE room_id = $1
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, roomID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check schedule exists by room id: %w", err)
	}

	return exists, nil
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (domain.Schedule, bool, error) {
	const query = `
		SELECT id, room_id, array_to_string(days_of_week, ','), to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
		FROM schedules
		WHERE room_id = $1
	`

	var schedule domain.Schedule
	var daysOfWeekRaw string

	err := r.db.QueryRowContext(ctx, query, roomID).Scan(
		&schedule.ID,
		&schedule.RoomID,
		&daysOfWeekRaw,
		&schedule.StartTime,
		&schedule.EndTime,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Schedule{}, false, nil
		}

		return domain.Schedule{}, false, fmt.Errorf("get schedule by room id: %w", err)
	}

	if daysOfWeekRaw == "" {
		return domain.Schedule{}, false, fmt.Errorf("get schedule by room id: empty days_of_week")
	}

	daysOfWeekParts := strings.Split(daysOfWeekRaw, ",")
	schedule.DaysOfWeek = make([]domain.Weekday, 0, len(daysOfWeekParts))
	for _, part := range daysOfWeekParts {
		day, err := strconv.Atoi(part)
		if err != nil {
			return domain.Schedule{}, false, fmt.Errorf("parse schedule weekday: %w", err)
		}

		schedule.DaysOfWeek = append(schedule.DaysOfWeek, domain.Weekday(day))
	}

	return schedule, true, nil
}
