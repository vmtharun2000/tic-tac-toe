package aistrategy

import (
	"fmt"
	"math/rand"
	"ultimate-tic-tac-toe/internal/domain/entity"
	domainService "ultimate-tic-tac-toe/internal/domain/service"
)

func init() {
	RegisterStrategy("medium", &MediumAIStrategy{})
}

type MediumAIStrategy struct {
	GameService *domainService.GameService
}

func (m *MediumAIStrategy) GetMove(game *entity.Game) (int, int) {
	fmt.Println("MediumAIStrategy calculating move...")
	aiPlayer := getAIPlayer(game)
	opponent := domainService.GetOpponentByID(game, aiPlayer.ID)

	board := game.Board
	n := game.BoardSize

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if board[r][c] == "" {
				board[r][c] = aiPlayer.Symbol

				if m.GameService.CheckWinner(game) == aiPlayer.ID {
					board[r][c] = ""
					return r, c
				}
				board[r][c] = ""
			}
		}
	}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if board[r][c] == "" {
				board[r][c] = opponent.Symbol
				if m.GameService.CheckWinner(game) == opponent.ID {
					board[r][c] = ""
					return r, c
				}
				board[r][c] = ""
			}
		}
	}

	var emptyCells [][2]int
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if board[r][c] == "" {
				emptyCells = append(emptyCells, [2]int{r, c})
			}
		}
	}
	if len(emptyCells) == 0 {
		return -1, -1
	}

	chosen := emptyCells[rand.Intn(len(emptyCells))]
	return chosen[0], chosen[1]
}

func getAIPlayer(game *entity.Game) entity.Player {
	for _, p := range game.Players {
		if p.Type == entity.AI {
			return p
		}
	}
	return game.Players[0]
}
