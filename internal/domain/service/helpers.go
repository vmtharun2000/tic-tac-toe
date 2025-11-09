package service

import "ultimate-tic-tac-toe/internal/domain/entity"

// GetOpponentByID returns the Player object of the opponent given a player ID
func GetOpponentByID(g *entity.Game, playerID string) entity.Player {
	for _, p := range g.Players {
		if p.ID != playerID {
			return p
		}
	}
	// fallback, should never happen if there are 2 players
	return g.Players[0]
}
