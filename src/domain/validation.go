package domain

import (
	"errors"
	"fmt"
)

func (s *MinimaxService) ValidateBoard(previous, current Board) error {
	if s.IsGameOver(previous) {
		return errors.New("game is already over")
	}

	playerMoves := 0

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			previousCell := previous[row][column]
			currentCell := current[row][column]

			if !isValidCell(currentCell) {
				return fmt.Errorf(
					"cell (%d, %d) contains an invalid value",
					row,
					column,
				)
			}

			if previousCell != Empty {
				if currentCell != previousCell {
					return fmt.Errorf(
						"cell (%d, %d) cannot be changed",
						row,
						column,
					)
				}

				continue
			}

			if currentCell == PlayerO {
				return fmt.Errorf("player cannot add O to cell move in cell")
			}

			if currentCell == PlayerX {
				playerMoves++
			}
		}
	}

	if playerMoves != 1 {
		return errors.New("player must make exactly one move")
	}

	return nil
}

func isValidCell(cell Cell) bool {
	return cell == Empty || cell == PlayerX || cell == PlayerO
}
