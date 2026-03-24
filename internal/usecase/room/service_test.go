package room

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

		service := NewService(&roomRepositoryStub{})

		_, err := service.Create(context.Background(), CreateInput{Name: "   "})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("invalid capacity", func(t *testing.T) {
		t.Parallel()

		service := NewService(&roomRepositoryStub{})
		zero := 0

		_, err := service.Create(context.Background(), CreateInput{
			Name:     "Room",
			Capacity: &zero,
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("success trims fields", func(t *testing.T) {
		t.Parallel()

		description := "  Focus room  "
		capacity := 8
		repo := &roomRepositoryStub{
			createResult: domain.Room{
				ID:   "room-1",
				Name: "Blue room",
			},
		}
		service := NewService(repo)

		created, err := service.Create(context.Background(), CreateInput{
			Name:        "  Blue room  ",
			Description: &description,
			Capacity:    &capacity,
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if created.ID != "room-1" {
			t.Fatalf("expected room-1, got %q", created.ID)
		}
		if repo.createdRoom.Name != "Blue room" {
			t.Fatalf("expected trimmed room name, got %q", repo.createdRoom.Name)
		}
		if repo.createdRoom.Description == nil || *repo.createdRoom.Description != "Focus room" {
			t.Fatalf("unexpected description: %#v", repo.createdRoom.Description)
		}
		if repo.createdRoom.Capacity == nil || *repo.createdRoom.Capacity != 8 {
			t.Fatalf("unexpected capacity: %#v", repo.createdRoom.Capacity)
		}
	})
}

func TestServiceList(t *testing.T) {
	t.Parallel()

	t.Run("nil repository result becomes empty slice", func(t *testing.T) {
		t.Parallel()

		service := NewService(&roomRepositoryStub{})

		rooms, err := service.List(context.Background())
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(rooms) != 0 {
			t.Fatalf("expected empty slice, got %#v", rooms)
		}
	})

	t.Run("returns rooms from repository", func(t *testing.T) {
		t.Parallel()

		service := NewService(&roomRepositoryStub{
			listResult: []domain.Room{{ID: "room-1"}},
		})

		rooms, err := service.List(context.Background())
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(rooms) != 1 || rooms[0].ID != "room-1" {
			t.Fatalf("unexpected rooms: %#v", rooms)
		}
	})
}

type roomRepositoryStub struct {
	createResult domain.Room
	createErr    error
	listResult   []domain.Room
	listErr      error
	createdRoom  domain.Room
}

func (s *roomRepositoryStub) Create(_ context.Context, room domain.Room) (domain.Room, error) {
	s.createdRoom = room
	if s.createErr != nil {
		return domain.Room{}, s.createErr
	}
	if s.createResult.ID == "" {
		return room, nil
	}
	return s.createResult, nil
}

func (s *roomRepositoryStub) List(context.Context) ([]domain.Room, error) {
	return s.listResult, s.listErr
}

func (s *roomRepositoryStub) ExistsByID(context.Context, string) (bool, error) {
	return false, nil
}
