package shared

// Game phases
type GamePhase string

const (
	PhaseWaiting  GamePhase = "WAITING_FOR_PLAYERS"   // before game starts
	PhaseAction   GamePhase = "WAITING_FOR_ACTION"    // awaiting for current player's action
	PhaseReaction GamePhase = "WAITING_FOR_REACTIONS" // after an action, awaiting for reactions
	PhaseGameOver GamePhase = "GAME_OVER"
)

// Characters (Cards)
type Character string

const (
	CardDuke       Character = "DUKE"
	CardAssassin   Character = "ASSASSIN"
	CardCaptain    Character = "CAPTAIN"
	CardAmbassador Character = "AMBASSADOR"
	CardContessa   Character = "CONTESSA"
)

// Actions
type Action string

const (
	ActionIncome      Action = "INCOME"
	ActionForeignAid  Action = "FOREIGN_AID"
	ActionCoup        Action = "COUP"
	ActionTax         Action = "TAX"
	ActionAssassinate Action = "ASSASSINATE"
	ActionSteal       Action = "STEAL"
	ActionExchange    Action = "EXCHANGE"
)

// Counter actions
type CounterAction string

const (
	BlockForeignAid  CounterAction = "BLOCK_FOREIGN_AID"
	BlockAssassinate CounterAction = "BLOCK_ASSASSINATE"
	BlockSteal       CounterAction = "BLOCK_STEAL"
)

// WebSocket message types
type MessageType string

const (
	MessageTypeGameState      MessageType = "GAME_STATE"
	MessageTypeActionPrompt   MessageType = "ACTION_PROMPT"
	MessageTypeReactionPrompt MessageType = "REACTION_PROMPT"
	MessageTypeActionResult   MessageType = "ACTION_RESULT"
	MessageTypeInfo           MessageType = "INFO"
	MessageTypeError          MessageType = "ERROR"
)

type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}
