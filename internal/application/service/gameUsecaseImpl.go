package service

import (
	"errors"
	"fmt"
	"time"
	"ultimate-tic-tac-toe/internal/application/portIn"
	"ultimate-tic-tac-toe/internal/application/portOut"
	"ultimate-tic-tac-toe/internal/domain/entity"
	domainService "ultimate-tic-tac-toe/internal/domain/service"
	aistrategy "ultimate-tic-tac-toe/pkg/aiStrategy"
)

type gameUsecaseImpl struct {
	gameService *domainService.GameService
	repo        portOut.GameRepository
}

func NewGameUsecase(repo portOut.GameRepository, service *domainService.GameService) portIn.GameUsecase {
	return &gameUsecaseImpl{
		gameService: service,
		repo:        repo,
	}
}

func (u *gameUsecaseImpl) CreateGame(boardSize int, player1, player2 entity.Player) (*entity.Game, error) {
	generateGameID := func() string {
		return fmt.Sprintf("game-%d", time.Now().UnixNano())
	}

	game, err := u.gameService.CreateGame(generateGameID(), boardSize, []entity.Player{player1, player2})
	if err != nil {
		return nil, err
	}

	if err := u.repo.Save(game); err != nil {
		return nil, err
	}

	return game, nil
}

func (u *gameUsecaseImpl) MakeMove(gameID string, move entity.Move) error {
	game, err := u.repo.GetByID(gameID)
	if err != nil {
		return errors.New("game not found")
	}

	if err := u.gameService.MakeMove(game, move); err != nil {
		return err
	}

	return u.repo.Save(game)
}

func (u *gameUsecaseImpl) GetGame(gameID string) (*entity.Game, error) {
	return u.repo.GetByID(gameID)
}

func (u *gameUsecaseImpl) ListGames() []*entity.Game {
	return u.repo.List()
}

func (u *gameUsecaseImpl) GetAIMove(gameID string, player entity.Player) (int, int, error) {
	game, err := u.repo.GetByID(gameID)
	if err != nil {
		return 0, 0, errors.New("game not found")
	}

	strategy, _ := aistrategy.GetStrategy(player.Difficulty)
	row, col := strategy.GetMove(game)
	return row, col, nil
}

func (u *gameUsecaseImpl) UndoMove(game *entity.Game, player entity.Player) error {
	if err := u.gameService.UndoMove(game, player); err != nil {
		return err
	}

	return u.repo.Save(game)
}
