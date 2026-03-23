package slot

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository"
)

const slotDuration = 30 * time.Minute
const scheduleTimeLayout = "15:04"

type Service struct {
	roomRepository     repository.RoomRepository
	scheduleRepository repository.ScheduleRepository
	slotRepository     repository.SlotRepository
}

type ListAvailableInput struct {
	RoomID string
	Date   time.Time
}

func NewService(
	roomRepository repository.RoomRepository,
	scheduleRepository repository.ScheduleRepository,
	slotRepository repository.SlotRepository,
) *Service {
	return &Service{
		roomRepository:     roomRepository,
		scheduleRepository: scheduleRepository,
		slotRepository:     slotRepository,
	}
}

func (s *Service) ListAvailable(ctx context.Context, input ListAvailableInput) ([]domain.Slot, error) {
	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" || input.Date.IsZero() {
		return nil, domain.ErrInvalidInput
	}

	roomExists, err := s.roomRepository.ExistsByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !roomExists {
		return nil, domain.ErrRoomNotFound
	}

	schedule, found, err := s.scheduleRepository.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !found {
		return []domain.Slot{}, nil
	}

	date := normalizeDate(input.Date)
	if !isScheduleActiveOnDate(schedule, date) {
		return []domain.Slot{}, nil
	}

	slots, err := buildSlotsForDate(roomID, date, schedule.StartTime, schedule.EndTime)
	if err != nil {
		return nil, err
	}

	if err := s.slotRepository.CreateManyIfNotExists(ctx, slots); err != nil {
		return nil, err
	}

	return s.slotRepository.ListAvailableByRoomAndDate(ctx, roomID, date)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput)
}

func IsRoomNotFound(err error) bool {
	return errors.Is(err, domain.ErrRoomNotFound)
}

func normalizeDate(date time.Time) time.Time {
	return time.Date(date.UTC().Year(), date.UTC().Month(), date.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func isScheduleActiveOnDate(schedule domain.Schedule, date time.Time) bool {
	weekday := domain.Sunday
	if date.Weekday() != time.Sunday {
		weekday = domain.Weekday(date.Weekday())
	}

	for _, day := range schedule.DaysOfWeek {
		if day == weekday {
			return true
		}
	}

	return false
}

func buildSlotsForDate(roomID string, date time.Time, start, end string) ([]domain.Slot, error) {
	startTime, err := time.Parse(scheduleTimeLayout, start)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	endTime, err := time.Parse(scheduleTimeLayout, end)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	current := time.Date(date.Year(), date.Month(), date.Day(), startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	finish := time.Date(date.Year(), date.Month(), date.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

	slots := make([]domain.Slot, 0)
	for next := current.Add(slotDuration); !next.After(finish); next = current.Add(slotDuration) {
		slots = append(slots, domain.Slot{
			RoomID:    roomID,
			StartTime: current,
			EndTime:   next,
		})

		current = next
	}

	return slots, nil
}
