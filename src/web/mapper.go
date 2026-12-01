package web

import "example.com/ap1-t03/domain"

func toDomainBoard(board Board) domain.Board {
	var result domain.Board

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			result[row][column] = domain.Cell(board[row][column])
		}
	}

	return result
}

func toWebSession(session domain.Session) Session {
	var board Board

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			board[row][column] = int8(session.Board[row][column])
		}
	}

	return Session{
		ID:    session.ID,
		Board: board,
	}
}
