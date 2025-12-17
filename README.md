# Coup API

A real-time multiplayer implementation of the popular bluffing card game **Coup**, built with Go and WebSockets. This project serves as a learning exercise for Go programming and real-time communication patterns.

## 🎮 About Coup

Coup is a strategic card game of deception and bluffing where players compete to be the last one standing by using character abilities, gathering coins, and eliminating opponents' influences. Players must use strategy, bluffing, and deduction to outmaneuver their rivals.

## 🚀 Features

- **Real-time Multiplayer**: WebSocket-based communication for instant game updates
- **Game Management**: Create and join multiple game rooms
- **Player System**: Support for 2-6 players per game
- **Turn-based Gameplay**: Structured game phases (Waiting, Action, Reaction, Game Over)
- **Character Cards**: All five Coup characters (Duke, Assassin, Captain, Ambassador, Contessa)
- **Game Actions**: Full implementation of game mechanics including:
  - Basic actions (Income, Foreign Aid, Coup)
  - Character actions (Tax, Assassinate, Steal, Exchange)
  - Counter actions and challenges

## 🛠️ Tech Stack

- **Language**: Go 1.23.2
- **Web Framework**: [Fiber v2](https://github.com/gofiber/fiber) - Fast HTTP framework
- **WebSockets**: [Fiber WebSocket](https://github.com/gofiber/contrib/websocket) - Real-time bidirectional communication
- **Game Logic**: Custom implementation with concurrent-safe operations

## 📁 Project Structure

```
coup-api/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── game/
│   │   ├── game.go          # Core game logic and state management
│   │   ├── hub.go           # Game hub for managing multiple game instances
│   │   └── player.go        # Player model and actions
│   ├── server/
│   │   └── http.go          # HTTP/WebSocket server setup
│   └── shared/
│       ├── constants.go     # Game constants and configuration
│       └── types.go         # Shared types and enums
├── go.mod                   # Go module definition
└── readme.MD                # This file
```

## 🏃 Getting Started

### Prerequisites

- Go 1.23.2 or higher
- Basic understanding of WebSocket clients (or use the frontend companion project)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd coup-api
```

2. Install dependencies:
```bash
go mod download
```

3. Run the server:
```bash
go run cmd/main.go
```

The server will start on the default port (typically `:8080`).

## 📡 API Endpoints

### HTTP Endpoints

#### Create Game
```http
POST /games
```
**Response:**
```json
{
  "gameId": "uuid-string"
}
```

#### Start Game
```http
POST /games/:gameId/start
```
**Response:**
```json
{
  "status": "Game started"
}
```

### WebSocket Connection

#### Join Game
```
ws://localhost:3000/ws/:gameId?username=YourName
```

Connect to this endpoint with a WebSocket client to join a game. The username query parameter is required.

## 🎯 Game Constants

- **Starting Coins**: 2
- **Min Players**: 2
- **Max Players**: 6
- **Reaction Timeout**: 5 seconds

## 🎴 Character Abilities

- **Duke**: Tax (take 3 coins), Block Foreign Aid
- **Assassin**: Assassinate (pay 3 coins to eliminate an influence)
- **Captain**: Steal (take 2 coins from another player), Block Steal
- **Ambassador**: Exchange (swap cards with the deck)
- **Contessa**: Block Assassination

## 🔄 Game Flow

1. **Waiting Phase**: Players join the game lobby
2. **Action Phase**: Current player chooses an action
3. **Reaction Phase**: Other players can challenge or block
4. **Game Over**: Last player with influence(s) wins

## 🧩 Learning Objectives

This project demonstrates:

- **Concurrent Programming**: Safe handling of multiple game states and player connections
- **WebSocket Communication**: Real-time bidirectional messaging
- **Game State Management**: Turn-based logic with validation
- **Go Project Structure**: Clean architecture with internal packages
- **Error Handling**: Robust error handling patterns in Go

## 🔧 Development

### Key Dependencies

```go
github.com/gofiber/fiber/v2        // Web framework
github.com/gofiber/contrib/websocket // WebSocket support
```

### Running in Development

```bash
# Run with auto-reload (using air or similar)
go run cmd/main.go
```

## 📝 TODO / Future Enhancements

- [ ] Add persistent storage (database)
- [ ] Implement game history and statistics
- [ ] Add authentication and user accounts
- [ ] Implement spectator mode
- [ ] Add AI players for single-player mode
- [ ] Enhance logging and monitoring
- [ ] Add unit and integration tests
- [ ] Docker containerization

## 📚 Resources

- [Coup Game Rules](https://www.ultraboardgames.com/coup/game-rules.php)
- [Go Documentation](https://go.dev/doc/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [WebSocket Protocol](https://datatracker.ietf.org/doc/html/rfc6455)

## 📄 License

This is a learning project. Coup is a game by Indie Boards & Cards.

## 🤝 Contributing

This is a personal learning project, but suggestions and feedback are welcome!

---

**Happy Coding! 🎲**
