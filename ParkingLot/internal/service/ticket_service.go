package service

import (
	"plot/internal/dto"
	"plot/internal/repository"
)

type TicketService struct {
	repository  repository.Repository
	slotService SlotService
}

func NewTicketService(repo repository.Repository, slotService SlotService) TicketService {
	return TicketService{
		repository:  repo,
		slotService: slotService,
	}
}

func (ts *TicketService) RegisterEntry(entry dto.EntryRequestDTO) dto.EntryResponseDTO {
	slot, err := ts.slotService.AcquireSlot(entry.VechileType, entry.VechileID)
	if err != nil {
		return dto.EntryResponseDTO{
			Status:  "failure",
			Message: "error acquring slot",
		}
	}

	ticket, err := ts.repository.CreateTicket(slot, entry.VechileType, entry.VechileID)
	if err != nil {
		ts.slotService.ReleaseSlot(slot.ID)
		return dto.EntryResponseDTO{
			Status:  "failure",
			Message: "error creating ticket",
		}
	}

	return dto.EntryResponseDTO{
		Status: "success",
		Ticket: ticket,
	}
}

func (ts *TicketService) RegisterExit(dto.ExitRequestDTO) dto.ExitResponseDTO {
	// ts.billingService.Bill(id)
	// ts.paymentService.Pay(amount, mode, gatway)
	// ts.slotService.ReleaseSlot(slotID)
	return dto.ExitResponseDTO{}
}
