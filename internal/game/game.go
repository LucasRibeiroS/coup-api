package game

import (
	"coup-backend/internal/shared"
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"time"
)

type Game struct {
	ID                 string
	Deck               []shared.Character
	Players            map[string]*Player
	Phase              shared.GamePhase
	PlayersOrder       []string
	CurrentPlayerIndex int
	Mutex              sync.Mutex
}

type PublicGame struct {
	ID              string           `json:"id"`
	Phase           shared.GamePhase `json:"phase"`
	Players         []PublicPlayer   `json:"players"`
	CurrentPlayerId string           `json:"current_player_id"`
	DeckSize        int              `json:"deck_size"`
}

func NewGame(id string) *Game {
	return &Game{
		ID:                 id,
		Deck:               []shared.Character{},
		Players:            make(map[string]*Player),
		Phase:              shared.PhaseWaiting,
		PlayersOrder:       []string{},
		CurrentPlayerIndex: 0,
		Mutex:              sync.Mutex{},
	}
}

/**
 * Game inner methods for managing state, rules, player and deck
 */
func (g *Game) AddPlayer(player *Player) error {
	if g.Phase != shared.PhaseWaiting {
		return fmt.Errorf("Game %s is not waiting for players", g.ID)
	}
	if len(g.Players) >= shared.MaxPlayersPerGame {
		return fmt.Errorf("Game %s is full", g.ID)
	}
	g.Players[player.ID] = player
	return nil
}

func (g *Game) Start() error {
	if g.Phase != shared.PhaseWaiting || len(g.Players) < shared.MinPlayersToStart {
		return fmt.Errorf("Game %s cannot be started", g.ID)
	}

	g.setupDeck()
	g.setupPlayers()

	g.Phase = shared.PhaseAction

	g.broadcastGameState()

	// Additional logic to deal cards, initialize game state, etc.
	return nil
}

func (g *Game) setupPlayers() {
	// Build deterministic turn order first
	g.PlayersOrder = make([]string, 0, len(g.Players))
	for playerID := range g.Players {
		g.PlayersOrder = append(g.PlayersOrder, playerID)
	}
	// Simple sort by string comparison of IDs
	slices.Sort(g.PlayersOrder)

	// Reset hands and deal 2 cards to each player in the sorted order
	for _, playerID := range g.PlayersOrder {
		// Ensure player's hand is empty before dealing
		g.Players[playerID].Hand = g.Players[playerID].Hand[:0]

		for i := 0; i < 2; i++ {
			card, err := g.drawCard()
			if err != nil {
				fmt.Printf("error drawing card for player %s: %v\n", playerID, err)
				continue
			}
			g.Players[playerID].Hand = append(g.Players[playerID].Hand, card)
		}
	}

	g.CurrentPlayerIndex = 0
}

func (g *Game) setupDeck() {
	cards := []shared.Character{"DUKE", "ASSASSIN", "CAPTAIN", "AMBASSADOR", "CONTESSA"}

	// If there're 3 players, use only 2 of each card
	// If there're 4-5 players, use 3 of each card
	// If there're 6 players, use 4 of each card
	numSets := 3
	if len(g.Players) == 3 {
		numSets = 2
	} else if len(g.Players) == 6 {
		numSets = 4
	}

	for _, card := range cards {
		for i := 0; i < numSets; i++ { // numSets of each card
			g.Deck = append(g.Deck, card)
		}
	}

	// Shuffle the deck
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
}

func (g *Game) drawCard() (shared.Character, error) {
	if len(g.Deck) == 0 {
		return "", fmt.Errorf("deck is empty")
	}
	card := g.Deck[0]
	g.Deck = g.Deck[1:]
	return card, nil
}

func (g *Game) exchangeCard(oldCard shared.Character) (shared.Character, error) {
	newCard, err := g.drawCard()
	if err != nil {
		return "", err
	}

	g.Deck = append(g.Deck, oldCard)

	return newCard, nil
}

func (g *Game) advanceTurnAndPhase() {
	if g.Phase == shared.PhaseAction {
		g.Phase = shared.PhaseReaction
		g.CurrentPlayerIndex = (g.CurrentPlayerIndex + 1) % len(g.PlayersOrder)
	} else if g.Phase == shared.PhaseReaction {
		g.Phase = shared.PhaseAction
	}
}

/**
 * Characters actions and effects
 */
func (g *Game) PerformCharacterAction(character shared.Character, playerID string, targetID *string) error {
	if g.CurrentPlayerIndex >= len(g.PlayersOrder) {
		return fmt.Errorf("Invalid game state: current player index out of bounds")
	}
	if g.PlayersOrder[g.CurrentPlayerIndex] != playerID {
		return fmt.Errorf("It's not your turn to act")
	}

	if g.Phase != shared.PhaseAction {
		return fmt.Errorf("Actions can only be performed during the action phase")
	}

	switch character {
	case shared.CardDuke:
		return g.Tax(playerID)
	case shared.CardAssassin:
		// TargetID should be provided in a real implementation
		return fmt.Errorf("Assassinate action requires a target")
	case shared.CardCaptain:
		// TargetID should be provided in a real implementation
		return fmt.Errorf("Steal action requires a target")
	case shared.CardAmbassador:
		return g.Exchange(playerID)
	default:
		return fmt.Errorf("Invalid character action: %s", character)
	}
}

func (g *Game) ResolveCharacterAction(playerID string, character shared.Character, success bool) error {
	return nil
}

func (g *Game) ChallengeCharacterAction(challengerID string, challengedID string, character shared.Character) error {
	return nil
}

func (g *Game) BlockCharacterAction(blockerID string, character shared.Character) error {
	return nil
}

/**
 * Invidual cards effects (tax, assassinate, steal, etc.)
 */
func (g *Game) Tax(playerID string) error {
	g.Players[playerID].AddCoins(3)
	return nil
}

func (g *Game) Assassinate(playerID string, targetID string) error {
	return nil
}

func (g *Game) Steal(playerID string, targetID string) error {
	return nil
}

func (g *Game) Exchange(playerID string) error {
	return nil
}

/**
 * Game message handling and state broadcasting
 */

func (g *Game) HandleMessageFromClient(playerID string, msg shared.Message) {
	g.Mutex.Lock()
	defer g.Mutex.Unlock()

	// Handle different message types and update game state accordingly
	switch msg.Type {
	case shared.MessageTypeActionPrompt:
		// Direct type assertion and conversion
		payloadMap, ok := msg.Payload.(map[string]interface{})
		if !ok {
			g.Players[playerID].MessagesChan <- shared.Message{
				Type:    shared.MessageTypeError,
				Payload: "Invalid action payload",
			}
			return
		}

		characterStr, _ := payloadMap["character"].(string)
		character := shared.Character(characterStr)
		targetID, _ := payloadMap["target_player_id"].(*string)

		err := g.PerformCharacterAction(character, playerID, targetID)
		if err != nil {
			g.Players[playerID].MessagesChan <- shared.Message{
				Type:    shared.MessageTypeError,
				Payload: err.Error(),
			}
			return
		}

		g.advanceTurnAndPhase()

	case shared.MessageTypeReactionPrompt:
		if g.Phase != shared.PhaseReaction {
			g.Players[playerID].MessagesChan <- shared.Message{
				Type:    shared.MessageTypeError,
				Payload: "Reactions can only be performed during the reaction phase",
			}
			return
		}

	case shared.MessageTypeGameState:
	case shared.MessageTypeActionResult:
	case shared.MessageTypeInfo:
	case shared.MessageTypeError:
	default:
		g.Players[playerID].MessagesChan <- shared.Message{
			Type:    shared.MessageTypeError,
			Payload: "Invalid game message type",
		}
		return
	}

	g.broadcastGameState()
}

func (g *Game) broadcastGameState() {
	publicPlayers := make([]PublicPlayer, 0, len(g.Players))

	for _, player := range g.Players {
		player.Mutex.Lock()
		publicPlayers = append(publicPlayers, PublicPlayer{
			ID:       player.ID,
			Name:     player.Name,
			Revealed: player.Revealed,
			Coins:    player.Coins,
			Alive:    player.Alive,
		})
		player.Mutex.Unlock()
	}

	for _, player := range g.Players {
		player.MessagesChan <- shared.Message{
			Type: shared.MessageTypeGameState,
			Payload: PublicGame{
				ID:              g.ID,
				Phase:           g.Phase,
				CurrentPlayerId: g.PlayersOrder[g.CurrentPlayerIndex],
				Players:         publicPlayers,
				DeckSize:        len(g.Deck),
			},
		}
	}
}
