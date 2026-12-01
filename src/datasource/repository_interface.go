package datasource

import "github.com/google/uuid"

type Repository interface {
	Save(session Session) error
	Get(id uuid.UUID) (Session, error)
}
