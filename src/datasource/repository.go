package datasource

import (
	"errors"

	domain "example.com/ap1-t03/domain"
	"github.com/google/uuid"
)

type SessionRepository struct {
	storage *Storage
}

func NewSessionRepository(storage *Storage) *SessionRepository {
	return &SessionRepository{
		storage: storage,
	}
}

func (r *SessionRepository) Save(session domain.Session) error {
	model := toDataSourceSession(session)
	r.storage.sessions.Store(model.ID, model)

	return nil
}

func (r *SessionRepository) Get(id uuid.UUID) (domain.Session, error) {
	value, found := r.storage.sessions.Load(id)
	if !found {
		return domain.Session{}, domain.ErrSessionNotFound
	}

	model, ok := value.(Session)
	if !ok {
		return domain.Session{}, errors.New("stored session has invalid type")
	}

	return toDomainSession(model), nil
}
