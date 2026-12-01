package domain

type GameService interface {
	GetNextMove(board Board) (Board, error)
	ValidateBoard(previous, current Board) error
	IsGameOver(board Board) bool
}
