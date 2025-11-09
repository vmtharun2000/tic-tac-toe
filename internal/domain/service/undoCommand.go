package service

import (
	"errors"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

// UndoCommand defines a command that can undo the last move.
type UndoCommand struct {
	gameService *GameService
}

func NewUndoCommand(gs *GameService) *UndoCommand {
	return &UndoCommand{gameService: gs}
}

// ExecuteUndo reverts the player's last move (only once per player).
func (cmd *UndoCommand) ExecuteUndo(g *entity.Game, playerID string) error {
	if g.Status != entity.InProgress {
		return errors.New("cannot undo: game not in progress")
	}

	if g.UndoUsed[playerID] {
		return errors.New("undo already used by this player")
	}

	if len(g.MoveHistory) == 0 {
		return errors.New("no moves to undo")
	}

	lastMove := g.MoveHistory[len(g.MoveHistory)-1]

	// Prevent undoing opponent’s move
	if lastMove.PlayerID != playerID {
		return errors.New("cannot undo opponent's move")
	}

	// Revert board cell
	g.Board[lastMove.Row][lastMove.Col] = ""

	// Remove last move from history
	g.MoveHistory = g.MoveHistory[:len(g.MoveHistory)-1]

	// Mark undo as used
	g.UndoUsed[playerID] = true

	// Reset winner/draw state if applicable
	g.Status = entity.InProgress
	g.WinnerID = ""

	// Set turn back to player who undid
	g.CurrentTurn = playerID

	return nil
}
