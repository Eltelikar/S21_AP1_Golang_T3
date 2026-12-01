package datasource

type SessionService struct {
	repository Repository
}

func NewSessionService(repository Repository) *SessionService {
	return &SessionService{
		repository: repository,
	}
}
