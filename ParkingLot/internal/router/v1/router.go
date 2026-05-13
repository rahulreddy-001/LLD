package v1

import (
	"encoding/json"
	"net/http"
	"plot/internal/dto"
	"plot/internal/repository"
	"plot/internal/service"
)

type Handler struct {
	services   service.Services
	repository repository.Repository
}

func NewHandler(services service.Services, repo repository.Repository) Handler {
	return Handler{
		services:   services,
		repository: repo,
	}
}

func (h *Handler) Register(root *http.ServeMux) {
	v1Handler := http.NewServeMux()

	v1Handler.HandleFunc("POST /enter", func(w http.ResponseWriter, r *http.Request) {
		entryDTO := dto.EntryRequestDTO{}
		response := h.services.TicketService.RegisterEntry(entryDTO)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

	})

	v1Handler.HandleFunc("POST /exit", func(w http.ResponseWriter, r *http.Request) {
		entryDTO := dto.ExitRequestDTO{}
		response := h.services.TicketService.RegisterExit(entryDTO)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	root.Handle("/v1/", http.StripPrefix("/v1", v1Handler))
}
