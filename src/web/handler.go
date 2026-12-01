package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"example.com/ap1-t03/application"
	"example.com/ap1-t03/domain"
	"github.com/google/uuid"
)

type Handler struct {
	service SessionService
}

func NewHandler(service SessionService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	session, err := h.service.CreateSession()
	if err != nil {
		http.Error(w, "could not create session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(toWebSession(session)); err != nil {
		log.Printf("could not write session response: %v", err)
	}
}

func readMoveRequest(r *http.Request) (uuid.UUID, MoveRequest, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.Nil, MoveRequest{}, errors.New("invalid game UUID")
	}

	var request MoveRequest

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		return uuid.Nil, MoveRequest{}, errors.New("invalid JSON request")
	}

	return id, request, nil
}

func (h *Handler) MakeMove(w http.ResponseWriter, r *http.Request) {
	id, request, err := readMoveRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	board := toDomainBoard(request.Board)

	session, err := h.service.MakeMove(id, board)
	if err != nil {
		if errors.Is(err, application.ErrInvalidMove) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if errors.Is(err, domain.ErrSessionNotFound) {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}

		http.Error(w, "could not make move", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(toWebSession(session)); err != nil {
		log.Printf("could not write move response: %v", err)
	}
}
