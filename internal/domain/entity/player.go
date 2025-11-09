package entity

import (
	"encoding/json"
	"fmt"
)

type PlayerType int

const (
	Human PlayerType = iota
	AI
	Remote
)

type Player struct {
	ID         string // unique identifier (useful for multiplayer)
	Name       string
	Symbol     string // "X" or "O"
	Type       PlayerType
	Difficulty string // "easy", "medium", "hard" (only for AI)
}

func (p *PlayerType) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		switch s {
		case "HUMAN":
			*p = Human
		case "AI":
			*p = AI
		default:
			return fmt.Errorf("invalid player type: %s", s)
		}
		return nil
	}

	var i int
	if err := json.Unmarshal(b, &i); err != nil {
		return err
	}

	*p = PlayerType(i)
	return nil
}
