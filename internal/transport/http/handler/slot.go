package handler

import (
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
)

func (h *APIHandler) GetRoomsRoomIdSlotsList(w http.ResponseWriter, r *http.Request, roomId openapi.RoomIdPath, params openapi.GetRoomsRoomIdSlotsListParams) {
	writeNotImplemented(w)
}
