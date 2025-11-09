package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"ultimate-tic-tac-toe/internal/application/portIn"
	"ultimate-tic-tac-toe/internal/domain/entity"

	"github.com/gorilla/websocket"
)

type MultiplayerServer struct {
	usecase  portIn.GameUsecase
	upgrader websocket.Upgrader
	clients  map[string]*websocket.Conn // PlayerID -> connection
	mu       sync.Mutex
}

func NewMultiplayerServer(usecase portIn.GameUsecase) *MultiplayerServer {
	return &MultiplayerServer{
		usecase: usecase,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		clients: make(map[string]*websocket.Conn),
	}
}

// Start HTTP server
func (s *MultiplayerServer) Start(addr string) error {
	http.HandleFunc("/ws", s.handleConnections)
	fmt.Println("WebSocket server started on", addr)
	return http.ListenAndServe(addr, nil)
}

// handleConnections upgrades HTTP to WebSocket
func (s *MultiplayerServer) handleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	var playerID string

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("ReadMessage error:", err)
			s.removeClient(playerID)
			break
		}

		var req WSRequest
		err = json.Unmarshal(msg, &req)
		if err != nil {
			fmt.Println("Invalid message:", err)
			continue
		}

		switch req.Type {
		case "join":
			playerID = req.PlayerID
			s.addClient(playerID, conn)
			fmt.Println("Player joined:", playerID)

		case "move":
			s.handleMove(req)

		default:
			fmt.Println("Unknown message type:", req.Type)
		}
	}
}

// WSRequest represents messages from clients
type WSRequest struct {
	Type     string `json:"type"` // "join" or "move"
	GameID   string `json:"gameId"`
	PlayerID string `json:"playerId"`
	Row      int    `json:"row,omitempty"`
	Col      int    `json:"col,omitempty"`
}

// addClient adds a player connection
func (s *MultiplayerServer) addClient(playerID string, conn *websocket.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[playerID] = conn
}

// removeClient removes a player connection
func (s *MultiplayerServer) removeClient(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, playerID)
}

// handleMove processes a move
func (s *MultiplayerServer) handleMove(req WSRequest) {
	move := entity.Move{
		PlayerID: req.PlayerID,
		Row:      req.Row,
		Col:      req.Col,
	}

	err := s.usecase.MakeMove(req.GameID, move)
	if err != nil {
		s.sendError(req.PlayerID, err.Error())
		return
	}

	// Broadcast updated game state to all players in the game
	game, _ := s.usecase.GetGame(req.GameID)
	s.broadcastGameState(game)
}

// sendError sends an error message to a single player
func (s *MultiplayerServer) sendError(playerID, msg string) {
	s.mu.Lock()
	conn, ok := s.clients[playerID]
	s.mu.Unlock()
	if ok {
		conn.WriteJSON(map[string]string{
			"type":  "error",
			"error": msg,
		})
	}
}

// broadcastGameState sends game state to all connected players
func (s *MultiplayerServer) broadcastGameState(game *entity.Game) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, p := range game.Players {
		conn, ok := s.clients[p.ID]
		if ok {
			conn.WriteJSON(map[string]interface{}{
				"type": "update",
				"game": game,
			})
		}
	}
}
