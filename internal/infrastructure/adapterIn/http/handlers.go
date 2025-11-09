package http

import (
	"net/http"
	"strings"
	"ultimate-tic-tac-toe/internal/application/portIn"
	"ultimate-tic-tac-toe/internal/domain/entity"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	usecase portIn.GameUsecase
}

func NewGameHandler(usecase portIn.GameUsecase) *GameHandler {
	return &GameHandler{usecase: usecase}
}

// POST /games
func (h *GameHandler) CreateGame(c *gin.Context) {
	var req struct {
		BoardSize int           `json:"boardSize"`
		Player1   entity.Player `json:"player1"`
		Player2   entity.Player `json:"player2"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Basic validation
	if req.BoardSize <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "boardSize must be > 0"})
		return
	}
	if strings.TrimSpace(req.Player1.Name) == "" || strings.TrimSpace(req.Player2.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "both players must have a name"})
		return
	}

	// Normalize / fill defaults but do not overwrite explicit user choices
	normalizePlayer(&req.Player1, "X")
	normalizePlayer(&req.Player2, "O")

	// Ensure symbols are not identical
	if req.Player1.Symbol == req.Player2.Symbol {
		c.JSON(http.StatusBadRequest, gin.H{"error": "players must have different symbols"})
		return
	}

	game, err := h.usecase.CreateGame(req.BoardSize, req.Player1, req.Player2)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, game)
}

// POST /games/:id/move
func (h *GameHandler) MakeMove(c *gin.Context) {
	gameID := c.Param("id")

	var req struct {
		Row      int    `json:"row"`
		Col      int    `json:"col"`
		PlayerID string `json:"playerId"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	move := entity.Move{
		PlayerID: req.PlayerID,
		Row:      req.Row,
		Col:      req.Col,
	}

	if err := h.usecase.MakeMove(gameID, move); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Move applied successfully"})
}

// POST /games/:id/undo
func (h *GameHandler) UndoMove(c *gin.Context) {
	gameID := c.Param("id")

	var req struct {
		Player entity.Player `json:"player"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	game, err := h.usecase.GetGame(gameID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	}

	if err := h.usecase.UndoMove(game, req.Player); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Undo successful"})
}

// GET /games/:id
func (h *GameHandler) GetGame(c *gin.Context) {
	gameID := c.Param("id")

	game, err := h.usecase.GetGame(gameID)
	if err != nil || game == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	}

	c.JSON(http.StatusOK, game)
}

// GET /games
func (h *GameHandler) ListGames(c *gin.Context) {
	games := h.usecase.ListGames()
	c.JSON(http.StatusOK, games)
}

// normalizePlayer sets sensible defaults while preserving user-provided values
func normalizePlayer(p *entity.Player, defaultSymbol string) {
	// generate ID if missing
	if strings.TrimSpace(p.ID) == "" {
		p.ID = "player-" + uuid.NewString()
	}

	// default symbol if missing (preserve user choice otherwise)
	if strings.TrimSpace(p.Symbol) == "" {
		p.Symbol = defaultSymbol
	}

	// default difficulty for AI players (preserve user choice)
	if p.Type == entity.AI && strings.TrimSpace(p.Difficulty) == "" {
		p.Difficulty = "medium"
	}
}

// TriggerAIMove triggers the AI to compute and apply its move for the current turn.
// POST /games/:id/ai  (or /games/:id/ai-move)
func (h *GameHandler) TriggerAIMove(c *gin.Context) {
	gameID := c.Param("id")

	// 1) Load current game
	game, err := h.usecase.GetGame(gameID)
	if err != nil || game == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	}

	// 2) Determine which player should act now (CurrentTurn in your DTO)
	currentTurn := game.CurrentTurn
	if currentTurn == "" {
		// Fallback: try lower-case field names if needed
		// (the usecase or repo may return different shapes; adapt if necessary)
		c.JSON(http.StatusBadRequest, gin.H{"error": "current turn not set"})
		return
	}

	// 3) Find the player object corresponding to CurrentTurn
	var currentPlayer entity.Player
	found := false
	for _, p := range game.Players {
		if p.ID == currentTurn {
			currentPlayer = p
			found = true
			break
		}
	}
	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current player not found in game players"})
		return
	}

	// 4) Ensure current player is AI — otherwise nothing to trigger
	if currentPlayer.Type != entity.AI {
		c.JSON(http.StatusBadRequest, gin.H{"error": "current player is not AI"})
		return
	}

	// 5) Ask usecase/domain to compute AI move (signature expected: GetAIMove(gameID, player) -> (row, col, error))
	row, col, err := h.usecase.GetAIMove(gameID, currentPlayer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 6) Apply the AI move via the existing MakeMove usecase
	move := entity.Move{
		PlayerID: currentPlayer.ID,
		Row:      row,
		Col:      col,
	}

	if err := h.usecase.MakeMove(gameID, move); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 7) Return the applied move coordinates (and optionally the updated game if you want)
	c.JSON(http.StatusOK, gin.H{
		"message": "AI move applied",
		"row":     row,
		"col":     col,
	})
}
