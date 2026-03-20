package domain

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []Weekday
	StartTime  string
	EndTime    string
}
