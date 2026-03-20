package domain

import "time"

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         BookingStatus
	ConferenceLink *string
	CreatedAt      time.Time
}
