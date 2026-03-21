package handler

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	scheduleusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/schedule"
)

func (h *APIHandler) PostRoomsRoomIdScheduleCreate(w http.ResponseWriter, r *http.Request, roomId openapi.RoomIdPath) {
	var request openapi.PostRoomsRoomIdScheduleCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	if request.RoomId != roomId {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "roomId in path and body must match")
		return
	}

	schedule, err := h.scheduleService.Create(r.Context(), scheduleusecase.CreateInput{
		RoomID:     roomId.String(),
		DaysOfWeek: request.DaysOfWeek,
		StartTime:  request.StartTime,
		EndTime:    request.EndTime,
	})
	if err != nil {
		switch {
		case scheduleusecase.IsInvalidInput(err):
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
		case scheduleusecase.IsRoomNotFound(err):
			writeError(w, http.StatusNotFound, openapi.ROOMNOTFOUND, "room not found")
		case scheduleusecase.IsScheduleExists(err):
			writeError(w, http.StatusConflict, openapi.SCHEDULEEXISTS, "schedule for this room already exists and cannot be changed")
		default:
			writeInternalError(w)
		}
		return
	}

	response := struct {
		Schedule openapi.Schedule `json:"schedule"`
	}{
		Schedule: mapSchedule(schedule),
	}

	writeJSON(w, http.StatusCreated, response)
}
