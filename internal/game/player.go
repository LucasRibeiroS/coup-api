package game

import (
	"coup-backend/internal/shared"
	"fmt"
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
)

// Player é o intermediário entre a conexão WebSocket e o Jogo.
type Player struct {
	ID           string
	Name         string
	Game         *Game
	Hand         []shared.Character `json:"hand"`     // Cartas na mão
	Revealed     []shared.Character `json:"revealed"` // Cartas "mortas"
	Coins        int
	Alive        bool
	WsConn       *websocket.Conn
	MessagesChan chan shared.Message
	Mutex        sync.Mutex
}

// State representation of a player for other players
type PublicPlayer struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Revealed []shared.Character `json:"revealed"`
	Coins    int                `json:"coins"`
	Alive    bool               `json:"alive"`
}

func NewPlayer(name string, game *Game, conn *websocket.Conn) *Player {
	id := uuid.New().String()

	player := &Player{
		ID:           id,
		Name:         name + id[:4],
		Game:         game,
		Coins:        shared.StartingCoins,
		Hand:         []shared.Character{},
		Revealed:     []shared.Character{},
		Alive:        true,
		WsConn:       conn,
		MessagesChan: make(chan shared.Message),
		Mutex:        sync.Mutex{},
	}

	return player
}

/**
 * Player inner methods for managing state, actions, and interactions
 */

func (p *Player) AddCoins(amount int) {
	p.Coins += amount
}

func (p *Player) DeductCoins(amount int) {
	p.Coins -= amount
}

func (p *Player) LoseInfluence(card shared.Character) (shared.Character, error) {
	if !p.Alive {
		return "", fmt.Errorf("Player %s is not alive", p.Name)
	}

	// Check if card exists in hand and remove it
	for i, c := range p.Hand {
		if c == card {
			// Remove from hand
			p.Hand = append(p.Hand[:i], p.Hand[i+1:]...)
			// Add to revealed
			p.Revealed = append(p.Revealed, card)

			// Check if player is out of the game
			if len(p.Hand) == 0 {
				p.Alive = false
			}

			return card, nil
		}
	}

	return "", fmt.Errorf("Player %s does not have card %s", p.Name, card)
}

/**
 * Player WebSocket communication methods
 */

func (p *Player) HandleWs() {
	go p.sendMessagesToClient()
	p.receiveMessagesFromClient()
}

func (p *Player) sendMessagesToClient() {
	defer p.WsConn.Close()

	for {
		message, ok := <-p.MessagesChan
		if !ok {
			// Channel was closed
			break
		}

		if err := p.WsConn.WriteJSON(message); err != nil {
			// Não imprima mais "nil *Conn"
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error on player %s: %v", p.ID, err)
			}
			return
		}
	}

	for message := range p.MessagesChan {
		if err := p.WsConn.WriteJSON(message); err != nil {
			// Não imprima mais "nil *Conn"
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error on player %s: %v", p.ID, err)
			}
			return
		}
	}

	// Channel was closed, close the WebSocket connection
	p.WsConn.WriteMessage(websocket.CloseMessage, []byte{})
}

func (p *Player) receiveMessagesFromClient() {
	defer p.WsConn.Close()

	for {
		var msg shared.Message
		if err := p.WsConn.ReadJSON(&msg); err != nil {
			// Não imprima mais "nil *Conn", verifique o erro de forma mais limpa
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Erro de WebSocket (readPump): %v", err)
			}
			continue
		}
		p.Game.HandleMessageFromClient(p.ID, msg)
	}
}
