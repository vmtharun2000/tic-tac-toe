package service

import (
	"errors"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

// GameService handles core game logic: moves, turns, winner checking
type GameService struct{}

// NewGameService creates a new instance of GameService
func NewGameService() *GameService {
	return &GameService{}
}

// CreateGame initializes a new game with given board size and players
func (s *GameService) CreateGame(id string, boardSize int, players []entity.Player) (*entity.Game, error) {
	if len(players) != 2 {
		return nil, errors.New("currently only 2 players supported")
	}

	board := make([][]string, boardSize)
	for i := range board {
		board[i] = make([]string, boardSize)
		for j := range board[i] {
			board[i][j] = "" // empty cell
		}
	}

	game := &entity.Game{
		ID:          id,
		BoardSize:   boardSize,
		Board:       board,
		Players:     players,
		CurrentTurn: players[0].ID, // first player starts
		Status:      entity.InProgress,
		UndoUsed:    map[string]bool{players[0].ID: false, players[1].ID: false},
	}

	return game, nil
}

// MakeMove executes a move for a player
func (s *GameService) MakeMove(g *entity.Game, move entity.Move) error {
	if g.Status != entity.InProgress {
		return errors.New("game is not in progress")
	}

	if move.PlayerID != g.CurrentTurn {
		return errors.New("not this player's turn")
	}

	if move.Row < 0 || move.Row >= g.BoardSize || move.Col < 0 || move.Col >= g.BoardSize {
		return errors.New("move out of bounds")
	}

	if g.Board[move.Row][move.Col] != "" {
		return errors.New("cell already occupied")
	}

	g.Board[move.Row][move.Col] = s.getPlayerSymbol(g, move.PlayerID)
	g.MoveHistory = append(g.MoveHistory, move)

	// Check winner
	winner := s.checkWinner(g)
	if winner != "" {
		g.WinnerID = winner
		g.Status = entity.Finished
		return nil
	}

	// Check draw
	if s.IsBoardFull(g) {
		g.Status = entity.Finished
		return nil
	}

	// Switch turn
	g.CurrentTurn = s.getOpponentID(g, move.PlayerID)
	return nil
}

// getPlayerSymbol returns the symbol of the player
func (s *GameService) getPlayerSymbol(g *entity.Game, playerID string) string {
	for _, p := range g.Players {
		if p.ID == playerID {
			return p.Symbol
		}
	}
	return ""
}

// getOpponentID returns the PlayerID of the other player
func (s *GameService) getOpponentID(g *entity.Game, playerID string) string {
	for _, p := range g.Players {
		if p.ID != playerID {
			return p.ID
		}
	}
	return ""
}

func (s *GameService) CheckWinner(g *entity.Game) string {
	return s.checkWinner(g)
}

// checkWinner checks if there is a winner and returns the PlayerID, empty if none
func (s *GameService) checkWinner(g *entity.Game) string {
	b := g.Board
	n := g.BoardSize

	// check rows
	for r := 0; r < n; r++ {
		if b[r][0] != "" {
			win := true
			for c := 1; c < n; c++ {
				if b[r][c] != b[r][0] {
					win = false
					break
				}
			}
			if win {
				return s.getPlayerIDBySymbol(g, b[r][0])
			}
		}
	}

	// check columns
	for c := 0; c < n; c++ {
		if b[0][c] != "" {
			win := true
			for r := 1; r < n; r++ {
				if b[r][c] != b[0][c] {
					win = false
					break
				}
			}
			if win {
				return s.getPlayerIDBySymbol(g, b[0][c])
			}
		}
	}

	// check diagonal
	if b[0][0] != "" {
		win := true
		for i := 1; i < n; i++ {
			if b[i][i] != b[0][0] {
				win = false
				break
			}
		}
		if win {
			return s.getPlayerIDBySymbol(g, b[0][0])
		}
	}

	// check anti-diagonal
	if b[0][n-1] != "" {
		win := true
		for i := 1; i < n; i++ {
			if b[i][n-1-i] != b[0][n-1] {
				win = false
				break
			}
		}
		if win {
			return s.getPlayerIDBySymbol(g, b[0][n-1])
		}
	}

	return ""
}

// isBoardFull checks if the board is full
func (s *GameService) IsBoardFull(g *entity.Game) bool {
	for r := 0; r < g.BoardSize; r++ {
		for c := 0; c < g.BoardSize; c++ {
			if g.Board[r][c] == "" {
				return false
			}
		}
	}
	return true
}

// getPlayerIDBySymbol returns the PlayerID by symbol
func (s *GameService) getPlayerIDBySymbol(g *entity.Game, symbol string) string {
	for _, p := range g.Players {
		if p.Symbol == symbol {
			return p.ID
		}
	}
	return ""
}

func (s *GameService) UndoMove(g *entity.Game, player entity.Player) error {
	if len(g.MoveHistory) == 0 {
		return errors.New("no moves to undo")
	}

	lastMove := g.MoveHistory[len(g.MoveHistory)-1]
	if lastMove.PlayerID != player.ID {
		return errors.New("you can only undo your last move")
	}

	// Clear the cell
	g.Board[lastMove.Row][lastMove.Col] = ""

	// Remove last move
	g.MoveHistory = g.MoveHistory[:len(g.MoveHistory)-1]

	// Reset status if finished (allow undo after win/draw)
	if g.Status == entity.Finished {
		g.Status = entity.InProgress
		g.WinnerID = ""
	}

	// Give turn back to the same player
	g.CurrentTurn = player.ID
	return nil
}
