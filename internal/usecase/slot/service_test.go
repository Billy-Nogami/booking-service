package slot

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

func TestServiceListAvailable(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(slotRoomRepositoryStub{}, slotScheduleRepositoryStub{}, &slotRepositoryStub{})

		_, err := service.ListAvailable(context.Background(), ListAvailableInput{})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("room not found", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			slotRoomRepositoryStub{existsByID: false},
			slotScheduleRepositoryStub{},
			&slotRepositoryStub{},
		)

		_, err := service.ListAvailable(context.Background(), ListAvailableInput{
			RoomID: "room-1",
			Date:   time.Date(2026, 3, 25, 13, 0, 0, 0, time.UTC),
		})
		if !errors.Is(err, domain.ErrRoomNotFound) {
			t.Fatalf("expected room not found error, got %v", err)
		}
	})

	t.Run("schedule not found", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			slotRoomRepositoryStub{existsByID: true},
			slotScheduleRepositoryStub{found: false},
			&slotRepositoryStub{},
		)

		slots, err := service.ListAvailable(context.Background(), ListAvailableInput{
			RoomID: "room-1",
			Date:   time.Date(2026, 3, 25, 13, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(slots) != 0 {
			t.Fatalf("expected no slots, got %d", len(slots))
		}
	})

	t.Run("date outside schedule", func(t *testing.T) {
		t.Parallel()

		slotRepo := &slotRepositoryStub{}
		service := NewService(
			slotRoomRepositoryStub{existsByID: true},
			slotScheduleRepositoryStub{
				found: true,
				schedule: domain.Schedule{
					RoomID:     "room-1",
					DaysOfWeek: []domain.Weekday{domain.Monday},
					StartTime:  "09:00",
					EndTime:    "10:00",
				},
			},
			slotRepo,
		)

		slots, err := service.ListAvailable(context.Background(), ListAvailableInput{
			RoomID: "room-1",
			Date:   time.Date(2026, 3, 25, 13, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(slots) != 0 {
			t.Fatalf("expected no slots, got %d", len(slots))
		}
		if len(slotRepo.createdMany) != 0 {
			t.Fatalf("expected no materialized slots, got %d", len(slotRepo.createdMany))
		}
	})

	t.Run("materializes and returns available slots", func(t *testing.T) {
		t.Parallel()

		date := time.Date(2026, 3, 25, 15, 0, 0, 0, time.UTC)
		normalizedDate := time.Date(2026, 3, 25, 0, 0, 0, 0, time.UTC)
		available := []domain.Slot{
			{
				ID:        "slot-1",
				RoomID:    "room-1",
				StartTime: time.Date(2026, 3, 25, 9, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 3, 25, 9, 30, 0, 0, time.UTC),
			},
		}
		slotRepo := &slotRepositoryStub{availableResult: available}
		service := NewService(
			slotRoomRepositoryStub{existsByID: true},
			slotScheduleRepositoryStub{
				found: true,
				schedule: domain.Schedule{
					RoomID:     "room-1",
					DaysOfWeek: []domain.Weekday{domain.Wednesday},
					StartTime:  "09:00",
					EndTime:    "10:00",
				},
			},
			slotRepo,
		)

		slots, err := service.ListAvailable(context.Background(), ListAvailableInput{
			RoomID: "room-1",
			Date:   date,
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(slotRepo.createdMany) != 2 {
			t.Fatalf("expected 2 materialized slots, got %d", len(slotRepo.createdMany))
		}
		if slotRepo.createdMany[0].StartTime != time.Date(2026, 3, 25, 9, 0, 0, 0, time.UTC) || slotRepo.createdMany[1].StartTime != time.Date(2026, 3, 25, 9, 30, 0, 0, time.UTC) {
			t.Fatalf("unexpected materialized slots: %#v", slotRepo.createdMany)
		}
		if slotRepo.listDate != normalizedDate {
			t.Fatalf("expected normalized date %v, got %v", normalizedDate, slotRepo.listDate)
		}
		if len(slots) != 1 || slots[0].ID != "slot-1" {
			t.Fatalf("unexpected available slots: %#v", slots)
		}
	})
}

type slotRoomRepositoryStub struct {
	existsByID bool
	err        error
}

func (s slotRoomRepositoryStub) Create(context.Context, domain.Room) (domain.Room, error) {
	return domain.Room{}, nil
}

func (s slotRoomRepositoryStub) List(context.Context) ([]domain.Room, error) {
	return nil, nil
}

func (s slotRoomRepositoryStub) ExistsByID(context.Context, string) (bool, error) {
	return s.existsByID, s.err
}

type slotScheduleRepositoryStub struct {
	schedule domain.Schedule
	found    bool
	err      error
}

func (s slotScheduleRepositoryStub) Create(context.Context, domain.Schedule) (domain.Schedule, error) {
	return domain.Schedule{}, nil
}

func (s slotScheduleRepositoryStub) ExistsByRoomID(context.Context, string) (bool, error) {
	return false, nil
}

func (s slotScheduleRepositoryStub) GetByRoomID(context.Context, string) (domain.Schedule, bool, error) {
	return s.schedule, s.found, s.err
}

type slotRepositoryStub struct {
	createErr       error
	listErr         error
	availableResult []domain.Slot
	createdMany     []domain.Slot
	listRoomID      string
	listDate        time.Time
}

func (s *slotRepositoryStub) CreateManyIfNotExists(_ context.Context, slots []domain.Slot) error {
	s.createdMany = append([]domain.Slot(nil), slots...)
	return s.createErr
}

func (s *slotRepositoryStub) GetByID(context.Context, string) (domain.Slot, bool, error) {
	return domain.Slot{}, false, nil
}

func (s *slotRepositoryStub) ListAvailableByRoomAndDate(_ context.Context, roomID string, date time.Time) ([]domain.Slot, error) {
	s.listRoomID = roomID
	s.listDate = date
	return s.availableResult, s.listErr
}
