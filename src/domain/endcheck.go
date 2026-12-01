package domain

func (s *MinimaxService) IsGameOver(board Board) bool {
	return getWinner(board) != Empty || isBoardFull(board)
}

func getWinner(board Board) Cell {
	for index := 0; index < 3; index++ {
		if board[index][0] != Empty &&
			board[index][0] == board[index][1] &&
			board[index][1] == board[index][2] {
			return board[index][0]
		}

		if board[0][index] != Empty &&
			board[0][index] == board[1][index] &&
			board[1][index] == board[2][index] {
			return board[0][index]
		}
	}

	if board[0][0] != Empty &&
		board[0][0] == board[1][1] &&
		board[1][1] == board[2][2] {
		return board[0][0]
	}

	if board[0][2] != Empty &&
		board[0][2] == board[1][1] &&
		board[1][1] == board[2][0] {
		return board[0][2]
	}

	return Empty
}

func isBoardFull(board Board) bool {
	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			if board[row][column] == Empty {
				return false
			}
		}
	}

	return true
}
