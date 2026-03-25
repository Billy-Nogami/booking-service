package booking

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/repository"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type Service struct {
	bookingRepository repository.BookingRepository
	conferenceService ConferenceService
	slotRepository    repository.SlotRepository
}

type ConferenceService interface {
	CreateLink(ctx context.Context, slotID, userID string) (string, error)
}

type CreateInput struct {
	SlotID               string
	UserID               string
	CreateConferenceLink bool
}

type ListInput struct {
	Page     int
	PageSize int
}

type ListOutput struct {
	Bookings []domain.Booking
	Page     int
	PageSize int
	Total    int
}

type CancelInput struct {
	BookingID string
	UserID    string
}

func NewService(
	bookingRepository repository.BookingRepository,
	slotRepository repository.SlotRepository,
	conferenceService ConferenceService,
) *Service {
	return &Service{
		bookingRepository: bookingRepository,
		conferenceService: conferenceService,
		slotRepository:    slotRepository,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (domain.Booking, error) {
	slotID := strings.TrimSpace(input.SlotID)
	userID := strings.TrimSpace(input.UserID)
	if slotID == "" || userID == "" {
		return domain.Booking{}, domain.ErrInvalidInput
	}

	slot, found, err := s.slotRepository.GetByID(ctx, slotID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, domain.ErrSlotNotFound
	}

	if slot.StartTime.Before(time.Now().UTC()) {
		return domain.Booking{}, domain.ErrInvalidInput
	}

	booking := domain.Booking{
		SlotID: slotID,
		UserID: userID,
		Status: domain.BookingStatusActive,
	}
	if input.CreateConferenceLink {
		link, err := s.conferenceService.CreateLink(ctx, slotID, userID)
		if err != nil {
			return domain.Booking{}, err
		}
		booking.ConferenceLink = &link
	}

	return s.bookingRepository.Create(ctx, booking)
}

func (s *Service) List(ctx context.Context, input ListInput) (ListOutput, error) {
	page, pageSize, err := normalizePagination(input.Page, input.PageSize)
	if err != nil {
		return ListOutput{}, err
	}

	bookings, total, err := s.bookingRepository.ListPaginated(ctx, page, pageSize)
	if err != nil {
		return ListOutput{}, err
	}

	return ListOutput{
		Bookings: bookings,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) ListMy(ctx context.Context, userID string) ([]domain.Booking, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, domain.ErrInvalidInput
	}

	return s.bookingRepository.ListByUserIDFuture(ctx, userID, time.Now().UTC())
}

func (s *Service) Cancel(ctx context.Context, input CancelInput) (domain.Booking, error) {
	bookingID := strings.TrimSpace(input.BookingID)
	userID := strings.TrimSpace(input.UserID)
	if bookingID == "" || userID == "" {
		return domain.Booking{}, domain.ErrInvalidInput
	}

	booking, found, err := s.bookingRepository.GetByID(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, domain.ErrBookingNotFound
	}

	if booking.UserID != userID {
		return domain.Booking{}, domain.ErrForbidden
	}

	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}

	return s.bookingRepository.Cancel(ctx, bookingID)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput)
}

func IsSlotNotFound(err error) bool {
	return errors.Is(err, domain.ErrSlotNotFound)
}

func IsSlotBooked(err error) bool {
	return errors.Is(err, domain.ErrSlotBooked)
}

func IsBookingNotFound(err error) bool {
	return errors.Is(err, domain.ErrBookingNotFound)
}

func IsForbidden(err error) bool {
	return errors.Is(err, domain.ErrForbidden)
}

func normalizePagination(page, pageSize int) (int, int, error) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = defaultPageSize
	}

	if page < 1 || pageSize < 1 || pageSize > maxPageSize {
		return 0, 0, domain.ErrInvalidInput
	}

	return page, pageSize, nil
}
