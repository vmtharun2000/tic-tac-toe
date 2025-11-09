package aistrategy

import (
	"fmt"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

func init() {
	RegisterStrategy("easy", &EasyAIStrategy{})
}

type EasyAIStrategy struct{}

func (e *EasyAIStrategy) GetMove(game *entity.Game) (int, int) {
	fmt.Println("EasyAIStrategy selecting move...")
	for i := 0; i < game.BoardSize; i++ {
		for j := 0; j < game.BoardSize; j++ {
			if game.Board[i][j] == "" {
				return i, j
			}
		}
	}
	return 0, 0
}
