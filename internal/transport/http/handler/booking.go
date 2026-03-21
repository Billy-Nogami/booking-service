package handler

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
)

func (h *APIHandler) PostBookingsCreate(w http.ResponseWriter, r *http.Request) {
	writeNotImplemented(w)
}

func (h *APIHandler) GetBookingsList(w http.ResponseWriter, r *http.Request, params openapi.GetBookingsListParams) {
	writeNotImplemented(w)
}

func (h *APIHandler) GetBookingsMy(w http.ResponseWriter, r *http.Request) {
	writeNotImplemented(w)
}

func (h *APIHandler) PostBookingsBookingIdCancel(w http.ResponseWriter, r *http.Request, bookingId openapi.BookingIdPath) {
	writeNotImplemented(w)
}
