package handler

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	slotusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/slot"
)

func (h *APIHandler) GetRoomsRoomIdSlotsList(w http.ResponseWriter, r *http.Request, roomId openapi.RoomIdPath, params openapi.GetRoomsRoomIdSlotsListParams) {
	slots, err := h.slotService.ListAvailable(r.Context(), slotusecase.ListAvailableInput{
		RoomID: roomId.String(),
		Date:   params.Date.Time,
	})
	if err != nil {
		switch {
		case slotusecase.IsInvalidInput(err):
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
		case slotusecase.IsRoomNotFound(err):
			writeError(w, http.StatusNotFound, openapi.ROOMNOTFOUND, "room not found")
		default:
			writeInternalError(w)
		}
		return
	}

	items := make([]openapi.Slot, 0, len(slots))
	for _, slot := range slots {
		items = append(items, mapSlot(slot))
	}

	response := struct {
		Slots []openapi.Slot `json:"slots"`
	}{
		Slots: items,
	}

	writeJSON(w, http.StatusOK, response)
}
