package repository

import (
	"plot/internal/dto"
	"plot/internal/entity"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{db: db}
}

func (r *Repository) CreateTicket(slot dto.Slot, vechileType entity.VechileType, vechileID string) (dto.Ticket, error) {
	return dto.Ticket{}, nil
}
