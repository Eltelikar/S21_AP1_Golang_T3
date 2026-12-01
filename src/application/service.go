package application

import (
	"errors"
	"fmt"

	"example.com/ap1-t03/domain"
	"github.com/google/uuid"
)

type SessionService struct {
	repository  Repository
	gameService domain.GameService
}

var ErrInvalidMove = errors.New("invalid move")

func NewSessionService(repository Repository, gameService domain.GameService) *SessionService {
	return &SessionService{
		repository:  repository,
		gameService: gameService,
	}
}

func (s *SessionService) CreateSession() (domain.Session, error) {
	session := domain.Session{
		ID: uuid.New(),
	}

	if err := s.repository.Save(session); err != nil {
		return domain.Session{}, err
	}

	return session, nil
}

func (s *SessionService) MakeMove(id uuid.UUID, currentBoard domain.Board) (domain.Session, error) {
	session, err := s.repository.Get(id)
	if err != nil {
		return domain.Session{}, err
	}

	err = s.gameService.ValidateBoard(session.Board, currentBoard)
	if err != nil {
		return domain.Session{}, fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	session.Board = currentBoard

	if !s.gameService.IsGameOver(session.Board) {
		nextBoard, err := s.gameService.GetNextMove(session.Board)
		if err != nil {
			return domain.Session{}, err
		}

		session.Board = nextBoard
	}

	err = s.repository.Save(session)
	if err != nil {
		return domain.Session{}, err
	}

	return session, nil
}
