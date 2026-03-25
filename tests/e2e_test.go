package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-Billy-Nogami/internal/transport/http/openapi"
)

func TestE2EBookingFlow(t *testing.T) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("E2E_BASE_URL")), "/")
	if baseURL == "" {
		t.Skip("set E2E_BASE_URL to run e2e test against a live service")
	}

	client := &http.Client{Timeout: 10 * time.Second}
	adminToken := e2eDummyLogin(t, client, baseURL, "admin")
	userToken := e2eDummyLogin(t, client, baseURL, "user")

	roomName := fmt.Sprintf("e2e-room-%d", time.Now().UTC().UnixNano())
	roomResp := e2eCreateRoom(t, client, baseURL, adminToken, openapi.PostRoomsCreateJSONRequestBody{
		Name: roomName,
	})

	targetDate := nextWeekday(time.Now().UTC().Add(24*time.Hour), time.Wednesday)
	scheduleResp := e2eCreateSchedule(t, client, baseURL, adminToken, roomResp.Room.Id.String(), targetDate)
	if scheduleResp.Schedule.RoomId.String() != roomResp.Room.Id.String() {
		t.Fatalf("expected schedule room id %s, got %s", roomResp.Room.Id.String(), scheduleResp.Schedule.RoomId.String())
	}

	slotsResp := e2eListSlots(t, client, baseURL, userToken, roomResp.Room.Id.String(), targetDate)
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected at least one available slot")
	}

	bookingResp := e2eCreateBooking(t, client, baseURL, userToken, openapi.PostBookingsCreateJSONRequestBody{
		SlotId:               slotsResp.Slots[0].Id,
		CreateConferenceLink: boolPtr(true),
	})
	if bookingResp.Booking.Status != openapi.Active {
		t.Fatalf("expected booking status active, got %s", bookingResp.Booking.Status)
	}
	if bookingResp.Booking.ConferenceLink == nil || *bookingResp.Booking.ConferenceLink == "" {
		t.Fatal("expected conference link to be set")
	}

	e2eExpectStatus(t, client, http.MethodPost, baseURL+"/bookings/create", userToken, openapi.PostBookingsCreateJSONRequestBody{
		SlotId: slotsResp.Slots[0].Id,
	}, http.StatusConflict)

	myBookingsResp := e2eGetMyBookings(t, client, baseURL, userToken)
	if !containsBooking(myBookingsResp.Bookings, bookingResp.Booking.Id.String()) {
		t.Fatalf("expected booking %s in my bookings", bookingResp.Booking.Id.String())
	}

	allBookingsResp := e2eGetBookingsList(t, client, baseURL, adminToken)
	if allBookingsResp.Pagination.Total < 1 {
		t.Fatalf("expected total >= 1, got %d", allBookingsResp.Pagination.Total)
	}
	if !containsBooking(allBookingsResp.Bookings, bookingResp.Booking.Id.String()) {
		t.Fatalf("expected booking %s in admin list", bookingResp.Booking.Id.String())
	}

	cancelResp := e2eCancelBooking(t, client, baseURL, userToken, bookingResp.Booking.Id.String())
	if cancelResp.Booking.Status != openapi.Cancelled {
		t.Fatalf("expected booking status cancelled, got %s", cancelResp.Booking.Status)
	}

	cancelResp = e2eCancelBooking(t, client, baseURL, userToken, bookingResp.Booking.Id.String())
	if cancelResp.Booking.Status != openapi.Cancelled {
		t.Fatalf("expected idempotent cancel to stay cancelled, got %s", cancelResp.Booking.Status)
	}
}

func e2eDummyLogin(t *testing.T, client *http.Client, baseURL, role string) string {
	t.Helper()

	resp := e2eDoJSON[openapi.Token](t, client, http.MethodPost, baseURL+"/dummyLogin", "", map[string]string{
		"role": role,
	}, http.StatusOK)

	if resp.Token == "" {
		t.Fatalf("expected token for role %s", role)
	}

	return resp.Token
}

func e2eCreateRoom(t *testing.T, client *http.Client, baseURL, token string, body openapi.PostRoomsCreateJSONRequestBody) struct {
	Room openapi.Room `json:"room"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Room openapi.Room `json:"room"`
	}](t, client, http.MethodPost, baseURL+"/rooms/create", token, body, http.StatusCreated)
}

func e2eCreateSchedule(t *testing.T, client *http.Client, baseURL, token, roomID string, date time.Time) struct {
	Schedule openapi.Schedule `json:"schedule"`
} {
	t.Helper()

	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	return e2eDoJSON[struct {
		Schedule openapi.Schedule `json:"schedule"`
	}](t, client, http.MethodPost, fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID), token, openapi.PostRoomsRoomIdScheduleCreateJSONRequestBody{
		RoomId:     mustUUID(t, roomID),
		DaysOfWeek: []int{weekday},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, http.StatusCreated)
}

func e2eListSlots(t *testing.T, client *http.Client, baseURL, token, roomID string, date time.Time) struct {
	Slots []openapi.Slot `json:"slots"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Slots []openapi.Slot `json:"slots"`
	}](t, client, http.MethodGet, fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, date.Format("2006-01-02")), token, nil, http.StatusOK)
}

func e2eCreateBooking(t *testing.T, client *http.Client, baseURL, token string, body openapi.PostBookingsCreateJSONRequestBody) struct {
	Booking openapi.Booking `json:"booking"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Booking openapi.Booking `json:"booking"`
	}](t, client, http.MethodPost, baseURL+"/bookings/create", token, body, http.StatusCreated)
}

func e2eGetMyBookings(t *testing.T, client *http.Client, baseURL, token string) struct {
	Bookings []openapi.Booking `json:"bookings"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Bookings []openapi.Booking `json:"bookings"`
	}](t, client, http.MethodGet, baseURL+"/bookings/my", token, nil, http.StatusOK)
}

func e2eGetBookingsList(t *testing.T, client *http.Client, baseURL, token string) struct {
	Bookings   []openapi.Booking  `json:"bookings"`
	Pagination openapi.Pagination `json:"pagination"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Bookings   []openapi.Booking  `json:"bookings"`
		Pagination openapi.Pagination `json:"pagination"`
	}](t, client, http.MethodGet, baseURL+"/bookings/list?page=1&pageSize=20", token, nil, http.StatusOK)
}

func e2eCancelBooking(t *testing.T, client *http.Client, baseURL, token, bookingID string) struct {
	Booking openapi.Booking `json:"booking"`
} {
	t.Helper()
	return e2eDoJSON[struct {
		Booking openapi.Booking `json:"booking"`
	}](t, client, http.MethodPost, fmt.Sprintf("%s/bookings/%s/cancel", baseURL, bookingID), token, struct{}{}, http.StatusOK)
}

func e2eExpectStatus(t *testing.T, client *http.Client, method, url, token string, body any, expectedStatus int) {
	t.Helper()

	req := newJSONRequest(t, method, url, token, body)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request %s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d for %s %s, got %d", expectedStatus, method, url, resp.StatusCode)
	}
}

func e2eDoJSON[T any](t *testing.T, client *http.Client, method, url, token string, body any, expectedStatus int) T {
	t.Helper()

	req := newJSONRequest(t, method, url, token, body)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request %s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		var zero T
		t.Fatalf("expected status %d for %s %s, got %d", expectedStatus, method, url, resp.StatusCode)
		return zero
	}

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response for %s %s: %v", method, url, err)
	}

	return result
}

func newJSONRequest(t *testing.T, method, url, token string, body any) *http.Request {
	t.Helper()

	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body for %s %s: %v", method, url, err)
		}
	}

	req, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("build request %s %s: %v", method, url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	return req
}

func nextWeekday(from time.Time, weekday time.Weekday) time.Time {
	date := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	for !sameWeekday(date, weekday) {
		date = date.AddDate(0, 0, 1)
	}
	return date
}

func sameWeekday(date time.Time, weekday time.Weekday) bool {
	return date.UTC().Weekday() == weekday
}

func containsBooking(bookings []openapi.Booking, bookingID string) bool {
	for _, booking := range bookings {
		if booking.Id.String() == bookingID {
			return true
		}
	}
	return false
}

func mustUUID(t *testing.T, value string) openapi.RoomIdPath {
	t.Helper()

	var id openapi.RoomIdPath
	if err := id.UnmarshalText([]byte(value)); err != nil {
		t.Fatalf("parse uuid %q: %v", value, err)
	}

	return id
}

func boolPtr(value bool) *bool {
	return &value
}
