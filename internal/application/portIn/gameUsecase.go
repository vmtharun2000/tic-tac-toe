package portIn

import "ultimate-tic-tac-toe/internal/domain/entity"

// GameUsecase defines the actions the application can perform
type GameUsecase interface {
	CreateGame(boardSize int, player1 entity.Player, player2 entity.Player) (*entity.Game, error)
	MakeMove(gameID string, move entity.Move) error
	GetGame(gameID string) (*entity.Game, error)
	ListGames() []*entity.Game
	GetAIMove(gameID string, player entity.Player) (int, int, error)
	UndoMove(game *entity.Game, player entity.Player) error
}
