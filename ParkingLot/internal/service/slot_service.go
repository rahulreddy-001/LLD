package service

import (
	"plot/internal/dto"
	"plot/internal/entity"
	"plot/internal/repository"
)

type SlotService struct {
	repository repository.Repository
}

func NewSlotService(repo repository.Repository) SlotService {
	return SlotService{
		repository: repo,
	}
}

func (ss *SlotService) AcquireSlot(vechileType entity.VechileType, vechileID string) (dto.Slot, error) {
	return dto.Slot{}, nil
}

func (ss *SlotService) ReleaseSlot(id int) error {
	return nil
}
