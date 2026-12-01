package domain

import "errors"

const searchDepth = 1

type MinimaxService struct{}

func NewMinimaxService() *MinimaxService {
	return &MinimaxService{}
}

func (s *MinimaxService) GetNextMove(board Board) (Board, error) {
	if s.IsGameOver(board) {
		return board, errors.New("game is already over")
	}

	bestBoard := board
	bestScore := 0
	moveFound := false

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			if board[row][column] != Empty {
				continue
			}

			candidate := board
			candidate[row][column] = PlayerO

			score := minimax(candidate, searchDepth-1, false)

			if !moveFound || score > bestScore {
				bestBoard = candidate
				bestScore = score
				moveFound = true
			}
		}
	}

	if !moveFound {
		return board, errors.New("no available moves")
	}

	return bestBoard, nil
}

func minimax(board Board, depth int, computerTurn bool) int {
	winner := getWinner(board)

	if winner == PlayerO {
		return 10 + depth
	}

	if winner == PlayerX {
		return -10 - depth
	}

	if isBoardFull(board) || depth == 0 {
		return evaluateBoard(board)
	}

	if computerTurn {
		return findBestScore(board, depth, PlayerO, true)
	}

	return findBestScore(board, depth, PlayerX, false)
}

func findBestScore(board Board, depth int, player Cell, maxmin bool) int { // max = true - find maximum, max = false - find minimum
	scoreFound := false
	bestScore := 0

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			if board[row][column] != Empty {
				continue
			}

			candidate := board
			candidate[row][column] = player
			score := minimax(candidate, depth-1, !maxmin)

			if !scoreFound || (maxmin && score > bestScore) || (!maxmin && score < bestScore) {
				bestScore = score
				scoreFound = true
			}
		}
	}

	return bestScore
}

func evaluateBoard(board Board) int {
	score := 0

	for index := 0; index < 3; index++ {
		score += evaluateLine(board[index][0], board[index][1], board[index][2])
		score += evaluateLine(board[0][index], board[1][index], board[2][index])
	}

	score += evaluateLine(board[0][0], board[1][1], board[2][2])
	score += evaluateLine(board[0][2], board[1][1], board[2][0])

	return score
}

func evaluateLine(first, second, third Cell) int {
	cells := [3]Cell{first, second, third}
	computerMarks := 0
	playerMarks := 0

	for _, cell := range cells {
		if cell == PlayerO {
			computerMarks++
		}

		if cell == PlayerX {
			playerMarks++
		}
	}

	if computerMarks > 0 && playerMarks > 0 {
		return 0
	}

	if computerMarks == 2 {
		return 4
	}

	if computerMarks == 1 {
		return 1
	}

	if playerMarks == 2 {
		return -4
	}

	if playerMarks == 1 {
		return -1
	}

	return 0
}
