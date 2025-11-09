package entity

type GameStatus int

const (
	Waiting GameStatus = iota // waiting for players
	InProgress
	Finished
	Draw
)

type Game struct {
	ID          string
	BoardSize   int
	Board       [][]string // "X", "O", or "" for empty
	Players     []Player
	CurrentTurn string // PlayerID of current turn
	Status      GameStatus
	WinnerID    string // empty if no winner yet
	MoveHistory []Move
	UndoUsed    map[string]bool // NEW: track if a player used undo
}
