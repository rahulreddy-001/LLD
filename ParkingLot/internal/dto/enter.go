package dto

import (
	"plot/internal/entity"
)

type EntryRequestDTO struct {
	VechileType entity.VechileType `json:"vechile_type"`
	VechileID   string             `json:"vechile_id"`
}

type EntryResponseDTO struct {
	Status  string `json:"status"` // success / failed
	Message string `json:"message"`
	Ticket  Ticket `json:"ticket"`
}

type Ticket struct {
	ID          int    `json:"id"`
	VechileID   string `json:"vechile_id"`
	VechileType string `json:"vechile_type"`
	Slot        string `json:"slot"`
	Status      string `json:"status"`
	EntryTime   string `json:"entry_time"`
}
