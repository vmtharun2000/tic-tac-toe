package aistrategy

import "ultimate-tic-tac-toe/internal/domain/entity"

type AIPlayerStrategy interface {
	GetMove(game *entity.Game) (int, int)
}
