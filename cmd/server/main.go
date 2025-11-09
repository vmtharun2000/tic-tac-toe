package main

import (
	"log"
	"ultimate-tic-tac-toe/internal/application/service"
	domainService "ultimate-tic-tac-toe/internal/domain/service"
	"ultimate-tic-tac-toe/internal/infrastructure/adapterIn/http"
	memory "ultimate-tic-tac-toe/internal/infrastructure/adapterOut/inMemory"
)

func main() {
	// Initialize repo (
	repo := memory.NewInMemoryGameRepository()

	// Domain service
	gameService := domainService.NewGameService()

	// Application usecase
	usecase := service.NewGameUsecase(repo, gameService)

	// HTTP handler
	handler := http.NewGameHandler(usecase)

	// Router setup
	router := http.SetupRouter(handler)

	// Start the server
	log.Println("🚀 Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
