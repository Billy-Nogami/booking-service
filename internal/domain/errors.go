package domain

import "errors"

var (
	ErrUserExists      = errors.New("user already exists")
	ErrInvalidInput    = errors.New("invalid input")
	ErrRoomNotFound    = errors.New("room not found")
	ErrScheduleExists  = errors.New("schedule already exists")
	ErrSlotNotFound    = errors.New("slot not found")
	ErrSlotBooked      = errors.New("slot already booked")
	ErrBookingNotFound = errors.New("booking not found")
	ErrForbidden       = errors.New("forbidden")
	ErrUnauthorized    = errors.New("unauthorized")
)
