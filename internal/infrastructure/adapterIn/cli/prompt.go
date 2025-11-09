package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

// PromptPlayerInfo prompts the player for Name and Symbol
func PromptPlayerInfo(playerNum int, existingSymbols map[string]bool) entity.Player {
	reader := bufio.NewReader(os.Stdin)

	// Player Name
	fmt.Printf("Player %d Name: ", playerNum)
	nameInput, _ := reader.ReadString('\n')
	name := strings.TrimSpace(nameInput)
	if name == "" {
		name = fmt.Sprintf("Player%d", playerNum)
	}

	// Player Symbol
	var symbol string
	for {
		fmt.Printf("Player %d Symbol: ", playerNum)
		symbolInput, _ := reader.ReadString('\n')
		symbol = strings.TrimSpace(symbolInput)
		symbol = strings.ToUpper(symbol) // optional, normalize

		if symbol == "" {
			fmt.Println("Symbol cannot be empty. Try again.")
			continue
		}

		if len(symbol) > 2 {
			fmt.Println("Symbol too long. Use 1-2 characters.")
			continue
		}

		if existingSymbols[symbol] {
			fmt.Println("Symbol already taken by other player. Choose another.")
			continue
		}

		// valid
		break
	}

	// Register symbol so next player cannot pick same
	existingSymbols[symbol] = true

	player := entity.Player{
		ID:     fmt.Sprintf("P%d", playerNum),
		Name:   name,
		Symbol: symbol,
		Type:   entity.Human,
	}

	return player
}
