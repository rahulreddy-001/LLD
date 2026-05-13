package entity

import "time"

type Ticket struct {
	ID          int
	VechileID   int
	VechileType string
	EntryTime   time.Time
	SlotID      int
	Status      string
}
