package main

import (
	"ultimate-tic-tac-toe/internal/application/service"
	domainService "ultimate-tic-tac-toe/internal/domain/service"
	cliAdapter "ultimate-tic-tac-toe/internal/infrastructure/adapterIn/cli"
	"ultimate-tic-tac-toe/internal/infrastructure/adapterOut/inMemory"
)

func main() {
	repo := inMemory.NewInMemoryGameRepository()
	// Initialize core domain service
	gameService := domainService.NewGameService()

	// Initialize usecase layer
	gameUsecase := service.NewGameUsecase(repo, gameService)

	// Initialize CLI adapter
	cli := cliAdapter.NewTerminalCLIAdapter(gameUsecase)
	cli.Start()
}
