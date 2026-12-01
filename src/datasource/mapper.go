package datasource

import domain "example.com/ap1-t03/domain"

func toDomainSession(model Session) domain.Session {
	return domain.Session{
		ID:    model.ID,
		Board: toDomainBoard(model.Board),
	}
}

func toDataSourceSession(session domain.Session) Session {
	return Session{
		ID:    session.ID,
		Board: toDataSourceBoard(session.Board),
	}
}

func toDomainBoard(board Board) domain.Board {
	var result domain.Board

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			result[row][column] = domain.Cell(board[row][column])
		}
	}

	return result
}

func toDataSourceBoard(board domain.Board) Board {
	var result Board

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			result[row][column] = Cell(board[row][column])
		}
	}

	return result
}
