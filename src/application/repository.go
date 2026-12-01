package application

import (
	"example.com/ap1-t03/domain"
	"github.com/google/uuid"
)

type Repository interface {
	Save(session domain.Session) error
	Get(id uuid.UUID) (domain.Session, error)
}
