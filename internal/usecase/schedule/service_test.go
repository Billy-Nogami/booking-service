package schedule

import (
	"context"
	"errors"
	"testing"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

func TestServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(scheduleRoomRepositoryStub{}, &scheduleRepositoryStub{})

		_, err := service.Create(context.Background(), CreateInput{
			RoomID:     "room-1",
			DaysOfWeek: []int{1, 1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("room not found", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			scheduleRoomRepositoryStub{existsByID: false},
			&scheduleRepositoryStub{},
		)

		_, err := service.Create(context.Background(), CreateInput{
			RoomID:     "room-1",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		})
		if !errors.Is(err, domain.ErrRoomNotFound) {
			t.Fatalf("expected room not found error, got %v", err)
		}
	})

	t.Run("schedule already exists", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			scheduleRoomRepositoryStub{existsByID: true},
			&scheduleRepositoryStub{existsByRoomID: true},
		)

		_, err := service.Create(context.Background(), CreateInput{
			RoomID:     "room-1",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		})
		if !errors.Is(err, domain.ErrScheduleExists) {
			t.Fatalf("expected schedule exists error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := &scheduleRepositoryStub{
			createResult: domain.Schedule{
				ID:         "schedule-1",
				RoomID:     "room-1",
				DaysOfWeek: []domain.Weekday{domain.Monday, domain.Wednesday},
				StartTime:  "09:00",
				EndTime:    "10:00",
			},
		}
		service := NewService(
			scheduleRoomRepositoryStub{existsByID: true},
			repo,
		)

		created, err := service.Create(context.Background(), CreateInput{
			RoomID:     " room-1 ",
			DaysOfWeek: []int{1, 3},
			StartTime:  " 09:00 ",
			EndTime:    " 10:00 ",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if created.ID != "schedule-1" {
			t.Fatalf("expected created schedule id schedule-1, got %q", created.ID)
		}

		if repo.createdSchedule.RoomID != "room-1" {
			t.Fatalf("expected trimmed room id, got %q", repo.createdSchedule.RoomID)
		}

		if repo.createdSchedule.StartTime != "09:00" || repo.createdSchedule.EndTime != "10:00" {
			t.Fatalf("expected trimmed time range, got %q-%q", repo.createdSchedule.StartTime, repo.createdSchedule.EndTime)
		}

		if len(repo.createdSchedule.DaysOfWeek) != 2 || repo.createdSchedule.DaysOfWeek[0] != domain.Monday || repo.createdSchedule.DaysOfWeek[1] != domain.Wednesday {
			t.Fatalf("unexpected days of week: %#v", repo.createdSchedule.DaysOfWeek)
		}
	})
}

type scheduleRoomRepositoryStub struct {
	existsByID bool
	err        error
}

func (s scheduleRoomRepositoryStub) Create(context.Context, domain.Room) (domain.Room, error) {
	return domain.Room{}, nil
}

func (s scheduleRoomRepositoryStub) List(context.Context) ([]domain.Room, error) {
	return nil, nil
}

func (s scheduleRoomRepositoryStub) ExistsByID(context.Context, string) (bool, error) {
	return s.existsByID, s.err
}

type scheduleRepositoryStub struct {
	existsByRoomID  bool
	existsErr       error
	createErr       error
	createResult    domain.Schedule
	createdSchedule domain.Schedule
}

func (s *scheduleRepositoryStub) Create(_ context.Context, schedule domain.Schedule) (domain.Schedule, error) {
	s.createdSchedule = schedule
	if s.createErr != nil {
		return domain.Schedule{}, s.createErr
	}
	if s.createResult.ID == "" {
		return schedule, nil
	}
	return s.createResult, nil
}

func (s *scheduleRepositoryStub) ExistsByRoomID(context.Context, string) (bool, error) {
	return s.existsByRoomID, s.existsErr
}

func (s *scheduleRepositoryStub) GetByRoomID(context.Context, string) (domain.Schedule, bool, error) {
	return domain.Schedule{}, false, nil
}
