package game

import (
	"coup-backend/internal/shared"
	"fmt"

	"github.com/gofiber/contrib/websocket"
)

type Hub struct {
	// Registered games
	games   map[string]*Game
	players map[string]*Player
}

func NewHub() *Hub {
	return &Hub{
		games:   make(map[string]*Game),
		players: make(map[string]*Player),
	}
}

func (h *Hub) CreateGame() string {
	id := "89596658-2100-42bf-86e1-4b5fa5e3682f"
	game := NewGame(id)

	h.games[game.ID] = game

	return game.ID
}

func (h *Hub) GetGame(gameID string) (*Game, bool) {
	game, exists := h.games[gameID]
	return game, exists
}

func (h *Hub) CreatePlayer(name string, gameID string, conn *websocket.Conn) (*Player, error) {
	game, exists := h.GetGame(gameID)
	if !exists {
		return nil, fmt.Errorf("game %s not found", gameID)
	}
	if (game.Phase != shared.PhaseWaiting) || (len(game.Players) >= shared.MaxPlayersPerGame) {
		return nil, fmt.Errorf("cannot add player to game %s", gameID)
	}

	player := NewPlayer(name, game, conn)
	game.AddPlayer(player)

	h.players[player.ID] = player

	return player, nil
}
