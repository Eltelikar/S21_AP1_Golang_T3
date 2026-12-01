package web

import "github.com/google/uuid"

type Board [3][3]int8

type Session struct {
	ID    uuid.UUID `json:"id"`
	Board Board     `json:"board"`
}

type MoveRequest struct {
	Board Board `json:"board"`
}
