package rooms

import (
	"encoding/json"

	"github.com/gdelgada/golang-bingo-web/internal/game"
)

// Messages sent by the browser.
const (
	createRoom = "CREATE_ROOM"
	joinRoom   = "JOIN_ROOM"
	resumeRoom = "RESUME_ROOM"
	drawBall   = "DRAW_BALL"
	setAuto    = "SET_AUTO_DRAW"
	finishGame = "FINISH_GAME"
	newGame    = "NEW_GAME"
	closeRoom  = "CLOSE_ROOM"
	ping       = "PING" // Browsers cannot send WebSocket pings
)

// Messages sent by the server.
const (
	roomCreated = "ROOM_CREATED"
	roomResumed = "ROOM_RESUMED"
	joinedRoom  = "JOINED_ROOM"
	gameUpdate  = "GAME_UPDATE"
	autoDraw    = "AUTO_DRAW"
	playerList  = "PLAYERS" // Only for the host
	hostAway    = "HOST_AWAY"
	hostBack    = "HOST_BACK"
	roomClosed  = "ROOM_CLOSED"
	errorReply  = "ERROR"
	pong        = "PONG"
)

// Codes of the ERROR message. The browser translates them.
const (
	errInvalidMessage  = "INVALID_MESSAGE"
	errInvalidGame     = "INVALID_GAME"
	errAlreadyInRoom   = "ALREADY_IN_ROOM"
	errServerFull      = "SERVER_FULL"
	errTooManyRooms    = "TOO_MANY_ROOMS"
	errTooManyAttempts = "TOO_MANY_ATTEMPTS"
	errRoomNotFound    = "ROOM_NOT_FOUND"
	errRoomFull        = "ROOM_FULL"
	errNotHost         = "NOT_HOST"
	errGameFinished    = "GAME_FINISHED"
)

type request struct {
	Type      string `json:"type"`
	RoomID    string `json:"roomId"`
	HostToken string `json:"hostToken"`
	PlayerID  string `json:"playerId"`
	Name      string `json:"name"`
	DrumSize  int    `json:"drumSize"`
	Theme     string `json:"theme"`
	// Seconds between automatic draws, or 0 to stop them.
	Seconds int `json:"seconds"`
}

type reply struct {
	Type   string `json:"type"`
	RoomID string `json:"roomId,omitempty"`
	// HostToken lets the host resume the room. Never send it to players.
	HostToken string `json:"hostToken,omitempty"`
	// PublicURL is where players can open the page, if it is not where the
	// host did. Only the host needs it, to show the QR code.
	PublicURL string `json:"publicUrl,omitempty"`
	HostAway  bool   `json:"hostAway,omitempty"`
	// Seconds between automatic draws. Only the host needs it.
	Seconds int         `json:"seconds,omitempty"`
	State   *game.State `json:"state,omitempty"`
	Players []guestInfo `json:"players,omitempty"`
	Code    string      `json:"code,omitempty"`
}

func (r reply) encode() []byte {
	data, err := json.Marshal(r)
	if err != nil {
		panic(err) // Impossible: every field can be encoded
	}
	return data
}
