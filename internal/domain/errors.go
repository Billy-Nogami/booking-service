package domain

import "errors"

var (
	ErrInvalidInput   = errors.New("invalid input")
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("schedule already exists")
	ErrUnauthorized   = errors.New("unauthorized")
)
