package service

import "plot/internal/repository"

type Services struct {
	TicketService TicketService
	SlotService   SlotService
}

func CreateServices(repository repository.Repository) Services {
	slotService := NewSlotService(repository)

	return Services{
		TicketService: NewTicketService(repository, slotService),
		SlotService:   slotService,
	}
}
