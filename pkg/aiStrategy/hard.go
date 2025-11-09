package aistrategy

import (
	"math"
	"math/rand"
	"ultimate-tic-tac-toe/internal/domain/entity"
	"ultimate-tic-tac-toe/internal/domain/service"
)

func init() {
	RegisterStrategy("hard", &HardAIStrategy{})
}

type HardAIStrategy struct {
	GameService *service.GameService
}

func (ai *HardAIStrategy) GetMove(g *entity.Game) (int, int) {
	n := g.BoardSize
	bestScore := math.MinInt
	var bestMove [2]int

	var aiPlayer entity.Player
	for _, p := range g.Players {
		if p.Type == entity.AI {
			aiPlayer = p
			break
		}
	}

	maxDepth := 6
	if n == 3 {
		maxDepth = 9
	}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if g.Board[r][c] == "" {
				g.Board[r][c] = aiPlayer.Symbol
				score := ai.minimax(g, 1, false, math.MinInt, math.MaxInt, aiPlayer, maxDepth)
				g.Board[r][c] = ""
				if score > bestScore || (score == bestScore && rand.Intn(2) == 0) {
					bestScore = score
					bestMove = [2]int{r, c}
				}
			}
		}
	}

	return bestMove[0], bestMove[1]
}

func (ai *HardAIStrategy) minimax(g *entity.Game, depth int, isMax bool, alpha, beta int, aiPlayer entity.Player, maxDepth int) int {
	opponent := getOpponentPlayerByEntityPlayer(g, aiPlayer)

	winnerID := ai.GameService.CheckWinner(g)
	if winnerID != "" {
		if winnerID == aiPlayer.ID {
			return 1000 - depth
		}
		return -1000 + depth
	}
	if ai.GameService.IsBoardFull(g) {
		return 0
	}

	if depth >= maxDepth {
		return ai.evaluateBoard(g, aiPlayer, opponent)
	}

	if isMax {
		maxEval := math.MinInt
		for r := 0; r < g.BoardSize; r++ {
			for c := 0; c < g.BoardSize; c++ {
				if g.Board[r][c] == "" {
					g.Board[r][c] = aiPlayer.Symbol
					eval := ai.minimax(g, depth+1, false, alpha, beta, aiPlayer, maxDepth)
					g.Board[r][c] = ""
					maxEval = int(math.Max(float64(maxEval), float64(eval)))
					alpha = int(math.Max(float64(alpha), float64(maxEval)))
					if beta <= alpha {
						return maxEval
					}
				}
			}
		}
		return maxEval
	} else {
		minEval := math.MaxInt
		for r := 0; r < g.BoardSize; r++ {
			for c := 0; c < g.BoardSize; c++ {
				if g.Board[r][c] == "" {
					g.Board[r][c] = opponent.Symbol
					eval := ai.minimax(g, depth+1, true, alpha, beta, aiPlayer, maxDepth)
					g.Board[r][c] = ""
					minEval = int(math.Min(float64(minEval), float64(eval)))
					beta = int(math.Min(float64(beta), float64(minEval)))
					if beta <= alpha {
						return minEval
					}
				}
			}
		}
		return minEval
	}
}

func (ai *HardAIStrategy) evaluateBoard(g *entity.Game, aiPlayer, opponent entity.Player) int {
	score := 0

	lines := getLines(g)
	for _, line := range lines {
		aiCount := 0
		opCount := 0
		emptyCount := 0
		for _, cell := range line {
			switch cell {
			case aiPlayer.Symbol:
				aiCount++
			case opponent.Symbol:
				opCount++
			default:
				emptyCount++
			}
		}

		if aiCount > 0 && opCount == 0 {

			score += int(math.Pow(10, float64(aiCount)))
		} else if opCount > 0 && aiCount == 0 {

			score -= int(math.Pow(10, float64(opCount)))
		}
	}
	return score
}

func getLines(g *entity.Game) [][]string {
	n := g.BoardSize
	lines := [][]string{}

	for r := 0; r < n; r++ {
		row := make([]string, n)
		copy(row, g.Board[r])
		lines = append(lines, row)
	}

	for c := 0; c < n; c++ {
		col := make([]string, n)
		for r := 0; r < n; r++ {
			col[r] = g.Board[r][c]
		}
		lines = append(lines, col)
	}

	diag := make([]string, n)
	for i := 0; i < n; i++ {
		diag[i] = g.Board[i][i]
	}
	lines = append(lines, diag)

	anti := make([]string, n)
	for i := 0; i < n; i++ {
		anti[i] = g.Board[i][n-1-i]
	}
	lines = append(lines, anti)

	return lines
}

func getOpponentPlayerByEntityPlayer(g *entity.Game, player entity.Player) entity.Player {
	for _, p := range g.Players {
		if p.ID != player.ID {
			return p
		}
	}
	return g.Players[0]
}
