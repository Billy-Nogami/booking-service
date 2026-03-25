package handler

import (
	"encoding/json"
	"net/http"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/domain"
	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
	roomusecase "github.com/avito-internships/test-backend-1-Billy-Nogami/internal/usecase/room"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func (h *APIHandler) PostRoomsCreate(w http.ResponseWriter, r *http.Request) {
	var request openapi.PostRoomsCreateJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request body")
		return
	}

	room, err := h.roomService.Create(r.Context(), roomusecase.CreateInput{
		Name:        request.Name,
		Description: request.Description,
		Capacity:    request.Capacity,
	})
	if err != nil {
		if roomusecase.IsInvalidInput(err) {
			writeError(w, http.StatusBadRequest, openapi.INVALIDREQUEST, "invalid request")
			return
		}

		writeInternalError(w)
		return
	}

	response := struct {
		Room openapi.Room `json:"room"`
	}{
		Room: mapRoom(room),
	}

	writeJSON(w, http.StatusCreated, response)
}

func (h *APIHandler) GetRoomsList(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomService.List(r.Context())
	if err != nil {
		writeInternalError(w)
		return
	}

	items := make([]openapi.Room, 0, len(rooms))
	for _, room := range rooms {
		items = append(items, mapRoom(room))
	}

	response := struct {
		Rooms []openapi.Room `json:"rooms"`
	}{
		Rooms: items,
	}

	writeJSON(w, http.StatusOK, response)
}

func mapRoom(room domain.Room) openapi.Room {
	return openapi.Room{
		Id:          parseUUID(room.ID),
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   &room.CreatedAt,
	}
}

func mapUser(user domain.User) openapi.User {
	return openapi.User{
		Id:        parseUUID(user.ID),
		Email:     openapi_types.Email(user.Email),
		Role:      openapi.UserRole(user.Role),
		CreatedAt: &user.CreatedAt,
	}
}

func mapSchedule(schedule domain.Schedule) openapi.Schedule {
	daysOfWeek := make([]int, 0, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		daysOfWeek = append(daysOfWeek, int(day))
	}

	id := parseUUID(schedule.ID)

	return openapi.Schedule{
		Id:         &id,
		RoomId:     parseUUID(schedule.RoomID),
		DaysOfWeek: daysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}

func mapSlot(slot domain.Slot) openapi.Slot {
	return openapi.Slot{
		Id:     parseUUID(slot.ID),
		RoomId: parseUUID(slot.RoomID),
		Start:  slot.StartTime.UTC(),
		End:    slot.EndTime.UTC(),
	}
}

func mapBooking(booking domain.Booking) openapi.Booking {
	return openapi.Booking{
		Id:             parseUUID(booking.ID),
		SlotId:         parseUUID(booking.SlotID),
		UserId:         parseUUID(booking.UserID),
		Status:         openapi.BookingStatus(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      &booking.CreatedAt,
	}
}
