package dto

type ExitRequestDTO struct {
	TicketID int `json:"ticket_id"`
}

type ExitResponseDTO struct {
	Status  string  `json:"status"` // success / failed
	Message string  `json:"message"`
	Receipt Receipt `json:"receipt"`
}

type Receipt struct {
	ID          int    `json:"id"`
	TicketID    int    `json:"ticket_id"`
	VechileID   string `json:"vechile_id"`
	VechileType string `json:"vechile_type"`
	EntryTime   string `json:"entry_time"`
	ExitTime    string `json:"exit_time"`
	PaymentID   string `json:"payment_id"`
}
