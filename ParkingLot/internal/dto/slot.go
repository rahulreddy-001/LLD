package dto

import "fmt"

type Slot struct {
	ID      int
	FloorID int
	SlotID  int
}

func (s Slot) String() string {
	return fmt.Sprintf("ID: %d, FLOOR: %d, SLOT: %d", s.ID, s.FloorID, s.SlotID)
}
