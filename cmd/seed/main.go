package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/config"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/platform/postgres"
)

const (
	adminUserID        = "00000000-0000-0000-0000-000000000001"
	adminUserEmail     = "dummy-admin@example.com"
	userUserID         = "00000000-0000-0000-0000-000000000002"
	userUserEmail      = "dummy-user@example.com"
	roomOneID          = "10000000-0000-0000-0000-000000000001"
	roomTwoID          = "10000000-0000-0000-0000-000000000002"
	scheduleOneID      = "20000000-0000-0000-0000-000000000001"
	scheduleTwoID      = "20000000-0000-0000-0000-000000000002"
	slotOneID          = "30000000-0000-0000-0000-000000000001"
	slotTwoID          = "30000000-0000-0000-0000-000000000002"
	slotThreeID        = "30000000-0000-0000-0000-000000000003"
	bookingActiveID    = "40000000-0000-0000-0000-000000000001"
	bookingCancelledID = "40000000-0000-0000-0000-000000000002"
)

func main() {
	cfg := config.Load()

	db, err := postgres.NewDB(cfg.Postgres)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer db.Close()

	if err := seed(context.Background(), db); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	log.Println("seed completed successfully")
}

func seed(ctx context.Context, db *sql.DB) error {
	targetDate := time.Now().UTC().AddDate(0, 0, 1)
	targetDate = time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC)
	weekday := int(targetDate.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	if err := upsertUser(ctx, db, adminUserID, adminUserEmail, "admin"); err != nil {
		return err
	}
	if err := upsertUser(ctx, db, userUserID, userUserEmail, "user"); err != nil {
		return err
	}

	if err := upsertRoom(ctx, db, roomOneID, "Seed Focus Room", stringPtr("Комната для быстрых встреч"), intPtr(6)); err != nil {
		return err
	}
	if err := upsertRoom(ctx, db, roomTwoID, "Seed Board Room", stringPtr("Комната для командных встреч"), intPtr(12)); err != nil {
		return err
	}

	if err := upsertSchedule(ctx, db, scheduleOneID, roomOneID, weekday, "09:00", "12:00"); err != nil {
		return err
	}
	if err := upsertSchedule(ctx, db, scheduleTwoID, roomTwoID, weekday, "13:00", "18:00"); err != nil {
		return err
	}

	slotOneStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 9, 0, 0, 0, time.UTC)
	slotOneEnd := slotOneStart.Add(30 * time.Minute)
	slotTwoStart := slotOneEnd
	slotTwoEnd := slotTwoStart.Add(30 * time.Minute)
	slotThreeStart := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 13, 0, 0, 0, time.UTC)
	slotThreeEnd := slotThreeStart.Add(30 * time.Minute)

	if err := upsertSlot(ctx, db, slotOneID, roomOneID, slotOneStart, slotOneEnd); err != nil {
		return err
	}
	if err := upsertSlot(ctx, db, slotTwoID, roomOneID, slotTwoStart, slotTwoEnd); err != nil {
		return err
	}
	if err := upsertSlot(ctx, db, slotThreeID, roomTwoID, slotThreeStart, slotThreeEnd); err != nil {
		return err
	}

	if err := upsertBooking(ctx, db, bookingActiveID, slotOneID, userUserID, "active", "https://conference.local/seed/active"); err != nil {
		return err
	}
	if err := upsertBooking(ctx, db, bookingCancelledID, slotThreeID, userUserID, "cancelled", "https://conference.local/seed/cancelled"); err != nil {
		return err
	}

	log.Printf("seeded data for %s (weekday=%d)", targetDate.Format("2006-01-02"), weekday)
	return nil
}

func upsertUser(ctx context.Context, db *sql.DB, id, email, role string) error {
	const query = `
		INSERT INTO users (id, email, role, password_hash)
		VALUES ($1, $2, $3, NULL)
		ON CONFLICT (email) DO UPDATE
		SET role = EXCLUDED.role
	`

	if _, err := db.ExecContext(ctx, query, id, email, role); err != nil {
		return fmt.Errorf("upsert user %s: %w", email, err)
	}

	return nil
}

func upsertRoom(ctx context.Context, db *sql.DB, id, name string, description *string, capacity *int) error {
	const query = `
		INSERT INTO rooms (id, name, description, capacity)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET name = EXCLUDED.name,
			description = EXCLUDED.description,
			capacity = EXCLUDED.capacity
	`

	if _, err := db.ExecContext(ctx, query, id, name, description, capacity); err != nil {
		return fmt.Errorf("upsert room %s: %w", name, err)
	}

	return nil
}

func upsertSchedule(ctx context.Context, db *sql.DB, id, roomID string, weekday int, startTime, endTime string) error {
	const query = `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, ARRAY[$3]::SMALLINT[], $4, $5)
		ON CONFLICT (room_id) DO UPDATE
		SET days_of_week = EXCLUDED.days_of_week,
			start_time = EXCLUDED.start_time,
			end_time = EXCLUDED.end_time
	`

	if _, err := db.ExecContext(ctx, query, id, roomID, weekday, startTime, endTime); err != nil {
		return fmt.Errorf("upsert schedule for room %s: %w", roomID, err)
	}

	return nil
}

func upsertSlot(ctx context.Context, db *sql.DB, id, roomID string, startTime, endTime time.Time) error {
	const query = `
		INSERT INTO slots (id, room_id, start_time, end_time)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE
		SET room_id = EXCLUDED.room_id,
			start_time = EXCLUDED.start_time,
			end_time = EXCLUDED.end_time
	`

	if _, err := db.ExecContext(ctx, query, id, roomID, startTime, endTime); err != nil {
		return fmt.Errorf("upsert slot %s: %w", id, err)
	}

	return nil
}

func upsertBooking(ctx context.Context, db *sql.DB, id, slotID, userID, status, conferenceLink string) error {
	const query = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET slot_id = EXCLUDED.slot_id,
			user_id = EXCLUDED.user_id,
			status = EXCLUDED.status,
			conference_link = EXCLUDED.conference_link
	`

	if _, err := db.ExecContext(ctx, query, id, slotID, userID, status, conferenceLink); err != nil {
		return fmt.Errorf("upsert booking %s: %w", id, err)
	}

	return nil
}

func intPtr(value int) *int {
	return &value
}

func stringPtr(value string) *string {
	return &value
}
