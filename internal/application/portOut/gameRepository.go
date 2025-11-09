package portOut

import "ultimate-tic-tac-toe/internal/domain/entity"

type GameRepository interface {
	Save(game *entity.Game) error
	GetByID(id string) (*entity.Game, error)
	List() []*entity.Game
	Update(game *entity.Game) error
}
