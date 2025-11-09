package http

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *GameHandler) *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	api := router.Group("/games")
	{
		api.POST("", handler.CreateGame)
		api.POST("/:id/move", handler.MakeMove)
		api.POST("/:id/undo", handler.UndoMove)

		// AI trigger endpoints (both map to the same handler)
		api.POST("/:id/ai", handler.TriggerAIMove)
		api.POST("/:id/ai-move", handler.TriggerAIMove)

		api.GET("", handler.ListGames)
		api.GET("/:id", handler.GetGame)
	}

	return router
}
