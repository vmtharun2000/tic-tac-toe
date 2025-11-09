package inMemory

import (
	"errors"
	"sync"
	"ultimate-tic-tac-toe/internal/domain/entity"
)

type InMemoryGameRepository struct {
	data map[string]*entity.Game
	mu   sync.RWMutex
}

func NewInMemoryGameRepository() *InMemoryGameRepository {
	return &InMemoryGameRepository{
		data: make(map[string]*entity.Game),
	}
}

func (r *InMemoryGameRepository) Save(game *entity.Game) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[game.ID] = game
	return nil
}

func (r *InMemoryGameRepository) GetByID(id string) (*entity.Game, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	game, ok := r.data[id]
	if !ok {
		return nil, errors.New("game not found")
	}
	return game, nil
}

func (r *InMemoryGameRepository) List() []*entity.Game {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var games []*entity.Game
	for _, g := range r.data {
		games = append(games, g)
	}
	return games
}

func (r *InMemoryGameRepository) Update(game *entity.Game) error {
	return r.Save(game)
}
