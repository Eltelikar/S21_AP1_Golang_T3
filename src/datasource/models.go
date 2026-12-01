package datasource

import "github.com/google/uuid"

type Cell int8

const (
	Empty   Cell = 0
	PlayerX Cell = 1
	PlayerO Cell = -1
)

type Board [3][3]Cell

type Session struct {
	ID    uuid.UUID
	Board Board
}
