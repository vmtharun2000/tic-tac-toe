package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"ultimate-tic-tac-toe/internal/application/portIn"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

// TerminalCLIAdapter wraps the CLI for the usecase
type TerminalCLIAdapter struct {
	usecase portIn.GameUsecase
	reader  *bufio.Reader
}

// NewTerminalCLIAdapter creates CLI adapter instance
func NewTerminalCLIAdapter(usecase portIn.GameUsecase) *TerminalCLIAdapter {
	return &TerminalCLIAdapter{
		usecase: usecase,
		reader:  bufio.NewReader(os.Stdin),
	}
}

// Start launches the CLI loop
func (cli *TerminalCLIAdapter) Start() {
	fmt.Println("🧠 Ultimate Tic Tac Toe CLI")
	play := true

	for play {
		boardSize := cli.promptBoardSize()
		existingSymbols := make(map[string]bool)

		// Ask game mode
		fmt.Println("Select Game Mode:")
		fmt.Println("1. Human vs Human")
		fmt.Println("2. Human vs AI")
		var mode string
		for {
			fmt.Print("Enter choice (1/2): ")
			mode, _ = cli.reader.ReadString('\n')
			mode = strings.TrimSpace(mode)
			if mode == "1" || mode == "2" {
				break
			}
			fmt.Println("Invalid choice. Try again.")
		}

		var player1, player2 entity.Player
		player1 = cli.promptPlayer("Player 1", existingSymbols)

		if mode == "1" {
			player2 = cli.promptPlayer("Player 2", existingSymbols)
		} else if mode == "2" {
			// Human vs AI
			aiSymbol := "O"
			if player1.Symbol == "O" {
				aiSymbol = "X"
			}

			var difficulty string
			for {
				fmt.Print("Select AI difficulty (easy/medium/hard): ")
				difficulty, _ = cli.reader.ReadString('\n')
				difficulty = strings.ToLower(strings.TrimSpace(difficulty))
				if difficulty == "easy" || difficulty == "medium" || difficulty == "hard" {
					break
				}
				fmt.Println("Invalid choice. Try again.")
			}

			player2 = entity.Player{
				ID:         generatePlayerID(),
				Name:       "AI",
				Symbol:     aiSymbol,
				Type:       entity.AI,
				Difficulty: difficulty,
			}
			existingSymbols[aiSymbol] = true
		}

		game, err := cli.usecase.CreateGame(boardSize, player1, player2)
		if err != nil {
			fmt.Println("Error creating game:", err)
			continue
		}

		fmt.Printf("Game started! GameID: %s\n", game.ID)
		cli.runGame(game)
		play = cli.promptPlayAgain()
	}

	fmt.Println("Thanks for playing! See you next time!")
}

// runGame executes moves until game finishes
func (cli *TerminalCLIAdapter) runGame(game *entity.Game) {
	for game.Status == entity.InProgress {
		cli.displayBoard(game)
		currentPlayer := cli.getCurrentPlayer(game)
		fmt.Printf("%s's turn (%s)\n", currentPlayer.Name, currentPlayer.Symbol)

		if currentPlayer.Type == entity.Human {
			for {
				fmt.Print("Enter move (row col) eg. 1 1: ")
				input, _ := cli.reader.ReadString('\n')
				input = strings.TrimSpace(input)

				parts := strings.Fields(input)
				if len(parts) != 2 {
					fmt.Println("Invalid input format. Example: 2 3")
					continue
				}

				row, errR := strconv.Atoi(parts[0])
				col, errC := strconv.Atoi(parts[1])
				if errR != nil || errC != nil {
					fmt.Println("Coordinates must be numbers.")
					continue
				}

				move := entity.Move{
					PlayerID: currentPlayer.ID,
					Row:      row - 1,
					Col:      col - 1,
				}

				err := cli.usecase.MakeMove(game.ID, move)
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				cli.displayBoard(game)

				fmt.Print("Do you want to undo your move? (y/n): ")
				undoInput, _ := cli.reader.ReadString('\n')
				undoInput = strings.ToLower(strings.TrimSpace(undoInput))

				if undoInput == "y" {
					err := cli.usecase.UndoMove(game, currentPlayer)
					if err != nil {
						fmt.Println("Undo failed:", err)
					} else {
						fmt.Println("✅ Move undone successfully!")
						cli.displayBoard(game)
					}
					// Re-try same player turn again
					continue
				}

				break
			}
		} else if currentPlayer.Type == entity.AI {
			fmt.Println("AI is thinking...")
			time.Sleep(3 * time.Second)

			// Get AI move from strategy
			row, col, err := cli.usecase.GetAIMove(game.ID, currentPlayer)
			if err != nil {
				fmt.Println("Error generating AI move:", err)
				continue
			}
			move := entity.Move{
				PlayerID: currentPlayer.ID,
				Row:      row,
				Col:      col,
			}
			_ = cli.usecase.MakeMove(game.ID, move)
			fmt.Printf("AI moves to: %d %d\n", row+1, col+1)
		}
	}
	cli.displayBoard(game)
	cli.announceResult(game)
}

// Utility helpers -----------------------------------------------------

func (cli *TerminalCLIAdapter) getCurrentPlayer(game *entity.Game) entity.Player {
	for _, p := range game.Players {
		if p.ID == game.CurrentTurn {
			return p
		}
	}
	return game.Players[0]
}

func (cli *TerminalCLIAdapter) displayBoard(game *entity.Game) {
	fmt.Println()
	fmt.Println("Current Board:")
	for i := 0; i < game.BoardSize; i++ {
		for j := 0; j < game.BoardSize; j++ {
			cell := game.Board[i][j]
			if cell == "" {
				cell = " "
			}
			fmt.Printf("| %s ", cell)
		}
		fmt.Println("|")
	}
	fmt.Println()
}

func (cli *TerminalCLIAdapter) announceResult(game *entity.Game) {
	if game.WinnerID != "" {
		player := cli.getPlayerByID(game, game.WinnerID)
		fmt.Printf("🎉 %s wins! 🎉\n", player.Name)
	} else {
		fmt.Println("🤝 It's a draw!")
	}
}

func (cli *TerminalCLIAdapter) getPlayerByID(game *entity.Game, playerID string) entity.Player {
	for _, p := range game.Players {
		if p.ID == playerID {
			return p
		}
	}
	return game.Players[0]
}

func (cli *TerminalCLIAdapter) promptBoardSize() int {
	for {
		fmt.Print("Enter board size (3-10): ")
		input, _ := cli.reader.ReadString('\n')
		input = strings.TrimSpace(input)
		size, err := strconv.Atoi(input)
		if err == nil && size >= 3 && size <= 10 {
			return size
		}
		fmt.Println("Invalid input, try again.")
	}
}

func (cli *TerminalCLIAdapter) promptPlayer(name string, existingSymbols map[string]bool) entity.Player {
	fmt.Printf("%s Name: ", name)
	playerName, _ := cli.reader.ReadString('\n')
	playerName = strings.TrimSpace(playerName)
	if playerName == "" {
		playerName = name
	}

	var symbol string
	for {
		fmt.Printf("%s Symbol (1-2 chars, any symbol): ", name)
		symbolInput, _ := cli.reader.ReadString('\n')
		symbolInput = strings.ToUpper(strings.TrimSpace(symbolInput))

		if symbolInput == "" {
			fmt.Println("Symbol cannot be empty. Try again.")
			continue
		}
		if len(symbolInput) > 2 {
			fmt.Println("Symbol too long. Use 1-2 characters.")
			continue
		}
		if existingSymbols[symbolInput] {
			fmt.Println("Symbol already taken. Choose another.")
			continue
		}

		symbol = symbolInput
		break
	}

	existingSymbols[symbol] = true

	return entity.Player{
		ID:     generatePlayerID(),
		Name:   playerName,
		Symbol: symbol,
		Type:   entity.Human,
	}
}

func (cli *TerminalCLIAdapter) promptPlayAgain() bool {
	for {
		fmt.Print("Play again? (y/n): ")
		input, _ := cli.reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		switch input {
		case "y":
			return true
		case "n":
			return false
		}
		fmt.Println("Invalid input. Enter y or n.")
	}
}

func generatePlayerID() string {
	return fmt.Sprintf("player-%d", time.Now().UnixNano())
}
