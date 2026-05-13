package entity

import "time"

type Receipt struct {
	ID          int
	VechileID   string
	VechileType string
	EntryTime   time.Time
	ExitTime    time.Time
	TicketID    int
	PaymentID   string
}
