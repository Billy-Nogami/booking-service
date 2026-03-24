package handler

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/authctx"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	bookingusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/booking"
)

func (h *APIHandler) PostBookingsCreate(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "authorization token is required")
		return
	}

	var request openapi.PostBookingsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	booking, err := h.bookingService.Create(r.Context(), bookingusecase.CreateInput{
		SlotID:               request.SlotId.String(),
		UserID:               user.ID,
		CreateConferenceLink: request.CreateConferenceLink != nil && *request.CreateConferenceLink,
	})
	if err != nil {
		switch {
		case bookingusecase.IsInvalidInput(err):
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
		case bookingusecase.IsSlotNotFound(err):
			writeError(w, http.StatusNotFound, openapi.SLOTNOTFOUND, "slot not found")
		case bookingusecase.IsSlotBooked(err):
			writeError(w, http.StatusConflict, openapi.SLOTALREADYBOOKED, "slot is already booked")
		default:
			writeInternalError(w)
		}
		return
	}

	response := struct {
		Booking openapi.Booking `json:"booking"`
	}{
		Booking: mapBooking(booking),
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *APIHandler) GetBookingsList(w http.ResponseWriter, r *http.Request, params openapi.GetBookingsListParams) {
	page := 0
	if params.Page != nil {
		page = *params.Page
	}

	pageSize := 0
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	result, err := h.bookingService.List(r.Context(), bookingusecase.ListInput{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		if bookingusecase.IsInvalidInput(err) {
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
			return
		}

		writeInternalError(w)
		return
	}

	items := make([]openapi.Booking, 0, len(result.Bookings))
	for _, booking := range result.Bookings {
		items = append(items, mapBooking(booking))
	}

	response := struct {
		Bookings   []openapi.Booking  `json:"bookings"`
		Pagination openapi.Pagination `json:"pagination"`
	}{
		Bookings: items,
		Pagination: openapi.Pagination{
			Page:     result.Page,
			PageSize: result.PageSize,
			Total:    result.Total,
		},
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *APIHandler) GetBookingsMy(w http.ResponseWriter, r *http.Request) {
	user, ok := authctx.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "authorization token is required")
		return
	}

	bookings, err := h.bookingService.ListMy(r.Context(), user.ID)
	if err != nil {
		if bookingusecase.IsInvalidInput(err) {
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
			return
		}

		writeInternalError(w)
		return
	}

	items := make([]openapi.Booking, 0, len(bookings))
	for _, booking := range bookings {
		items = append(items, mapBooking(booking))
	}

	response := struct {
		Bookings []openapi.Booking `json:"bookings"`
	}{
		Bookings: items,
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *APIHandler) PostBookingsBookingIdCancel(w http.ResponseWriter, r *http.Request, bookingId openapi.BookingIdPath) {
	user, ok := authctx.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, openapi.UNAUTHORIZED, "authorization token is required")
		return
	}

	booking, err := h.bookingService.Cancel(r.Context(), bookingusecase.CancelInput{
		BookingID: bookingId.String(),
		UserID:    user.ID,
	})
	if err != nil {
		switch {
		case bookingusecase.IsInvalidInput(err):
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
		case bookingusecase.IsBookingNotFound(err):
			writeError(w, http.StatusNotFound, openapi.BOOKINGNOTFOUND, "booking not found")
		case bookingusecase.IsForbidden(err):
			writeError(w, http.StatusForbidden, openapi.FORBIDDEN, "cannot cancel another user's booking")
		default:
			writeInternalError(w)
		}
		return
	}

	response := struct {
		Booking openapi.Booking `json:"booking"`
	}{
		Booking: mapBooking(booking),
	}

	writeJSON(w, http.StatusOK, response)
}
