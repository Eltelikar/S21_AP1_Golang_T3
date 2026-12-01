package web

import (
	"example.com/ap1-t03/domain"
	"github.com/google/uuid"
)

type SessionService interface {
	CreateSession() (domain.Session, error)
	MakeMove(id uuid.UUID, board domain.Board) (domain.Session, error)
}
