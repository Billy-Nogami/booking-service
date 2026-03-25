package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
)

func TestServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(&bookingRepositoryStub{}, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		_, err := service.Create(context.Background(), CreateInput{})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("slot not found", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{},
			&bookingSlotRepositoryStub{found: false},
			bookingConferenceServiceStub{},
		)

		_, err := service.Create(context.Background(), CreateInput{
			SlotID: "slot-1",
			UserID: "user-1",
		})
		if !errors.Is(err, domain.ErrSlotNotFound) {
			t.Fatalf("expected slot not found error, got %v", err)
		}
	})

	t.Run("slot in past", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{},
			&bookingSlotRepositoryStub{
				found: true,
				slot: domain.Slot{
					ID:        "slot-1",
					StartTime: time.Now().UTC().Add(-time.Hour),
				},
			},
			bookingConferenceServiceStub{},
		)

		_, err := service.Create(context.Background(), CreateInput{
			SlotID: "slot-1",
			UserID: "user-1",
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("success with conference link", func(t *testing.T) {
		t.Parallel()

		repo := &bookingRepositoryStub{
			createResult: domain.Booking{
				ID:     "booking-1",
				SlotID: "slot-1",
				UserID: "user-1",
				Status: domain.BookingStatusActive,
			},
		}
		service := NewService(
			repo,
			&bookingSlotRepositoryStub{
				found: true,
				slot: domain.Slot{
					ID:        "slot-1",
					StartTime: time.Now().UTC().Add(time.Hour),
				},
			},
			bookingConferenceServiceStub{
				link: "https://conference.local/slots/slot-1",
			},
		)

		booking, err := service.Create(context.Background(), CreateInput{
			SlotID:               "slot-1",
			UserID:               "user-1",
			CreateConferenceLink: true,
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if booking.ID != "booking-1" {
			t.Fatalf("expected booking-1, got %q", booking.ID)
		}
		if repo.createdBooking.Status != domain.BookingStatusActive {
			t.Fatalf("expected active status, got %q", repo.createdBooking.Status)
		}
		if repo.createdBooking.ConferenceLink == nil || *repo.createdBooking.ConferenceLink != "https://conference.local/slots/slot-1" {
			t.Fatalf("unexpected conference link: %#v", repo.createdBooking.ConferenceLink)
		}
	})

	t.Run("conference service failure", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{},
			&bookingSlotRepositoryStub{
				found: true,
				slot: domain.Slot{
					ID:        "slot-1",
					StartTime: time.Now().UTC().Add(time.Hour),
				},
			},
			bookingConferenceServiceStub{err: errors.New("conference unavailable")},
		)

		_, err := service.Create(context.Background(), CreateInput{
			SlotID:               "slot-1",
			UserID:               "user-1",
			CreateConferenceLink: true,
		})
		if err == nil {
			t.Fatal("expected error from conference service")
		}
	})

	t.Run("slot already booked", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{createErr: domain.ErrSlotBooked},
			&bookingSlotRepositoryStub{
				found: true,
				slot: domain.Slot{
					ID:        "slot-1",
					StartTime: time.Now().UTC().Add(time.Hour),
				},
			},
			bookingConferenceServiceStub{},
		)

		_, err := service.Create(context.Background(), CreateInput{
			SlotID: "slot-1",
			UserID: "user-1",
		})
		if !errors.Is(err, domain.ErrSlotBooked) {
			t.Fatalf("expected slot booked error, got %v", err)
		}
	})
}

func TestServiceList(t *testing.T) {
	t.Parallel()

	t.Run("invalid pagination", func(t *testing.T) {
		t.Parallel()

		service := NewService(&bookingRepositoryStub{}, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		_, err := service.List(context.Background(), ListInput{Page: 0, PageSize: 101})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("applies defaults", func(t *testing.T) {
		t.Parallel()

		repo := &bookingRepositoryStub{
			listResult: []domain.Booking{{ID: "booking-1"}},
			total:      1,
		}
		service := NewService(repo, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		result, err := service.List(context.Background(), ListInput{})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.Page != 1 || result.PageSize != 20 || result.Total != 1 {
			t.Fatalf("unexpected pagination result: %#v", result)
		}
		if repo.listPage != 1 || repo.listPageSize != 20 {
			t.Fatalf("expected default pagination, got page=%d size=%d", repo.listPage, repo.listPageSize)
		}
	})
}

func TestServiceListMy(t *testing.T) {
	t.Parallel()

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		service := NewService(&bookingRepositoryStub{}, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		_, err := service.ListMy(context.Background(), "")
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected invalid input error, got %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := &bookingRepositoryStub{
			listMyResult: []domain.Booking{{ID: "booking-1"}},
		}
		service := NewService(repo, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		bookings, err := service.ListMy(context.Background(), "user-1")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(bookings) != 1 || bookings[0].ID != "booking-1" {
			t.Fatalf("unexpected bookings: %#v", bookings)
		}
		if repo.listMyUserID != "user-1" {
			t.Fatalf("expected user-1, got %q", repo.listMyUserID)
		}
	})
}

func TestServiceCancel(t *testing.T) {
	t.Parallel()

	t.Run("booking not found", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{found: false},
			&bookingSlotRepositoryStub{},
			bookingConferenceServiceStub{},
		)

		_, err := service.Cancel(context.Background(), CancelInput{
			BookingID: "booking-1",
			UserID:    "user-1",
		})
		if !errors.Is(err, domain.ErrBookingNotFound) {
			t.Fatalf("expected booking not found error, got %v", err)
		}
	})

	t.Run("forbidden for чужая бронь", func(t *testing.T) {
		t.Parallel()

		service := NewService(
			&bookingRepositoryStub{
				found: true,
				getResult: domain.Booking{
					ID:     "booking-1",
					UserID: "another-user",
					Status: domain.BookingStatusActive,
				},
			},
			&bookingSlotRepositoryStub{},
			bookingConferenceServiceStub{},
		)

		_, err := service.Cancel(context.Background(), CancelInput{
			BookingID: "booking-1",
			UserID:    "user-1",
		})
		if !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("expected forbidden error, got %v", err)
		}
	})

	t.Run("already cancelled is idempotent", func(t *testing.T) {
		t.Parallel()

		repo := &bookingRepositoryStub{
			found: true,
			getResult: domain.Booking{
				ID:     "booking-1",
				UserID: "user-1",
				Status: domain.BookingStatusCancelled,
			},
		}
		service := NewService(repo, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		booking, err := service.Cancel(context.Background(), CancelInput{
			BookingID: "booking-1",
			UserID:    "user-1",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if booking.Status != domain.BookingStatusCancelled {
			t.Fatalf("expected cancelled status, got %q", booking.Status)
		}
		if repo.cancelCalls != 0 {
			t.Fatalf("expected no cancel call, got %d", repo.cancelCalls)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := &bookingRepositoryStub{
			found: true,
			getResult: domain.Booking{
				ID:     "booking-1",
				UserID: "user-1",
				Status: domain.BookingStatusActive,
			},
			cancelResult: domain.Booking{
				ID:     "booking-1",
				UserID: "user-1",
				Status: domain.BookingStatusCancelled,
			},
		}
		service := NewService(repo, &bookingSlotRepositoryStub{}, bookingConferenceServiceStub{})

		booking, err := service.Cancel(context.Background(), CancelInput{
			BookingID: "booking-1",
			UserID:    "user-1",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if booking.Status != domain.BookingStatusCancelled {
			t.Fatalf("expected cancelled status, got %q", booking.Status)
		}
		if repo.cancelCalls != 1 {
			t.Fatalf("expected one cancel call, got %d", repo.cancelCalls)
		}
	})
}

type bookingRepositoryStub struct {
	createResult   domain.Booking
	createErr      error
	getResult      domain.Booking
	found          bool
	getErr         error
	cancelResult   domain.Booking
	cancelErr      error
	cancelCalls    int
	listResult     []domain.Booking
	total          int
	listErr        error
	listPage       int
	listPageSize   int
	listMyResult   []domain.Booking
	listMyErr      error
	listMyUserID   string
	createdBooking domain.Booking
}

func (s *bookingRepositoryStub) Create(_ context.Context, booking domain.Booking) (domain.Booking, error) {
	s.createdBooking = booking
	if s.createErr != nil {
		return domain.Booking{}, s.createErr
	}
	if s.createResult.ID == "" {
		return booking, nil
	}
	return s.createResult, nil
}

func (s *bookingRepositoryStub) GetByID(context.Context, string) (domain.Booking, bool, error) {
	return s.getResult, s.found, s.getErr
}

func (s *bookingRepositoryStub) Cancel(_ context.Context, bookingID string) (domain.Booking, error) {
	s.cancelCalls++
	if s.cancelErr != nil {
		return domain.Booking{}, s.cancelErr
	}
	if s.cancelResult.ID == "" {
		return domain.Booking{ID: bookingID, Status: domain.BookingStatusCancelled}, nil
	}
	return s.cancelResult, nil
}

func (s *bookingRepositoryStub) ListByUserIDFuture(_ context.Context, userID string, _ time.Time) ([]domain.Booking, error) {
	s.listMyUserID = userID
	return s.listMyResult, s.listMyErr
}

func (s *bookingRepositoryStub) ListPaginated(_ context.Context, page, pageSize int) ([]domain.Booking, int, error) {
	s.listPage = page
	s.listPageSize = pageSize
	return s.listResult, s.total, s.listErr
}

type bookingSlotRepositoryStub struct {
	slot  domain.Slot
	found bool
	err   error
}

func (s *bookingSlotRepositoryStub) CreateManyIfNotExists(context.Context, []domain.Slot) error {
	return nil
}

func (s *bookingSlotRepositoryStub) GetByID(context.Context, string) (domain.Slot, bool, error) {
	return s.slot, s.found, s.err
}

func (s *bookingSlotRepositoryStub) ListAvailableByRoomAndDate(context.Context, string, time.Time) ([]domain.Slot, error) {
	return nil, nil
}

type bookingConferenceServiceStub struct {
	link string
	err  error
}

func (s bookingConferenceServiceStub) CreateLink(context.Context, string, string) (string, error) {
	if s.err != nil {
		return "", s.err
	}

	return s.link, nil
}
