package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	authusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/auth"
	bookingusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/booking"
	roomusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/room"
	scheduleusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/schedule"
	slotusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/slot"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type APIHandler struct {
	authService     *authusecase.Service
	bookingService  *bookingusecase.Service
	roomService     *roomusecase.Service
	scheduleService *scheduleusecase.Service
	slotService     *slotusecase.Service
}

func NewAPIHandler(
	authService *authusecase.Service,
	bookingService *bookingusecase.Service,
	roomService *roomusecase.Service,
	scheduleService *scheduleusecase.Service,
	slotService *slotusecase.Service,
) *APIHandler {
	return &APIHandler{
		authService:     authService,
		bookingService:  bookingService,
		roomService:     roomService,
		scheduleService: scheduleService,
		slotService:     slotService,
	}
}

func parseUUID(value string) openapi_types.UUID {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return openapi_types.UUID{}
	}

	return parsed
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code openapi.ErrorResponseErrorCode, message string) {
	var response openapi.ErrorResponse
	response.Error.Code = code
	response.Error.Message = message

	writeJSON(w, status, response)
}

func writeInternalError(w http.ResponseWriter) {
	var response openapi.InternalErrorResponse
	response.Error.Code = string(openapi.INTERNALERROR)
	response.Error.Message = "internal server error"

	writeJSON(w, http.StatusInternalServerError, response)
}

func writeNotImplemented(w http.ResponseWriter) {
	writeError(w, http.StatusNotImplemented, openapi.INTERNALERROR, "not implemented yet")
}

func ErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	var invalidParamErr *openapi.InvalidParamFormatError
	var requiredParamErr *openapi.RequiredParamError

	if errors.As(err, &invalidParamErr) || errors.As(err, &requiredParamErr) {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, err.Error())
		return
	}

	writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, err.Error())
}
