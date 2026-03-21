package schedule

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository"
)

const timeLayout = "15:04"

type Service struct {
	roomRepository     repository.RoomRepository
	scheduleRepository repository.ScheduleRepository
}

type CreateInput struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

func NewService(roomRepository repository.RoomRepository, scheduleRepository repository.ScheduleRepository) *Service {
	return &Service{
		roomRepository:     roomRepository,
		scheduleRepository: scheduleRepository,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Schedule, error) {
	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" {
		return domain.Schedule{}, domain.ErrInvalidInput
	}

	daysOfWeek, err := validateWeekdays(input.DaysOfWeek)
	if err != nil {
		return domain.Schedule{}, err
	}

	startTime, endTime, err := validateTimeRange(input.StartTime, input.EndTime)
	if err != nil {
		return domain.Schedule{}, err
	}

	roomExists, err := s.roomRepository.ExistsByID(ctx, roomID)
	if err != nil {
		return domain.Schedule{}, err
	}
	if !roomExists {
		return domain.Schedule{}, domain.ErrRoomNotFound
	}

	scheduleExists, err := s.scheduleRepository.ExistsByRoomID(ctx, roomID)
	if err != nil {
		return domain.Schedule{}, err
	}
	if scheduleExists {
		return domain.Schedule{}, domain.ErrScheduleExists
	}

	schedule := domain.Schedule{
		RoomID:     roomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	return s.scheduleRepository.Create(ctx, schedule)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput)
}

func IsRoomNotFound(err error) bool {
	return errors.Is(err, domain.ErrRoomNotFound)
}

func IsScheduleExists(err error) bool {
	return errors.Is(err, domain.ErrScheduleExists)
}

func validateWeekdays(days []int) ([]domain.Weekday, error) {
	if len(days) == 0 {
		return nil, domain.ErrInvalidInput
	}

	unique := make([]int, 0, len(days))
	for _, day := range days {
		if day < int(domain.Monday) || day > int(domain.Sunday) {
			return nil, domain.ErrInvalidInput
		}

		if slices.Contains(unique, day) {
			return nil, domain.ErrInvalidInput
		}

		unique = append(unique, day)
	}

	result := make([]domain.Weekday, 0, len(unique))
	for _, day := range unique {
		result = append(result, domain.Weekday(day))
	}

	return result, nil
}

func validateTimeRange(start, end string) (string, string, error) {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)

	startTime, err := time.Parse(timeLayout, start)
	if err != nil {
		return "", "", domain.ErrInvalidInput
	}

	endTime, err := time.Parse(timeLayout, end)
	if err != nil {
		return "", "", domain.ErrInvalidInput
	}

	if !startTime.Before(endTime) {
		return "", "", domain.ErrInvalidInput
	}

	return start, end, nil
}
