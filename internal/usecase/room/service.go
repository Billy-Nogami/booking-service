package room

import (
	"context"
	"errors"
	"strings"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository"
)

type Service struct {
	roomRepository repository.RoomRepository
}

type CreateInput struct {
	Name        string
	Description *string
	Capacity    *int
}

func NewService(roomRepository repository.RoomRepository) *Service {
	return &Service{roomRepository: roomRepository}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Room, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Room{}, domain.ErrInvalidInput
	}

	if input.Capacity != nil && *input.Capacity <= 0 {
		return domain.Room{}, domain.ErrInvalidInput
	}

	var description *string
	if input.Description != nil {
		trimmed := strings.TrimSpace(*input.Description)
		description = &trimmed
	}

	room := domain.Room{
		Name:        name,
		Description: description,
		Capacity:    input.Capacity,
	}

	return s.roomRepository.Create(ctx, room)
}

func (s *Service) List(ctx context.Context) ([]domain.Room, error) {
	rooms, err := s.roomRepository.List(ctx)
	if err != nil {
		return nil, err
	}

	if rooms == nil {
		return []domain.Room{}, nil
	}

	return rooms, nil
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput)
}
