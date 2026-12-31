// Package rooms runs shared bingo games. The server owns each game: the host
// asks for the next ball and every connected browser receives the result.
package rooms

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/gdelgada/golang-bingo-web/internal/game"
)

// Hub holds every room and connection in memory.
type Hub struct {
	limits Limits

	mu         sync.Mutex // Guards everything below, rooms and clients included
	rooms      map[string]*room
	clients    map[*client]struct{}
	clientsPer map[string]int // By IP address
	roomsPer   map[string]int // By IP address of the creator
	failed     failedJoins
	closing    bool

	running sync.WaitGroup // Connections being served
}

type room struct {
	id        string
	token     string
	creatorIP string
	game      *game.Game
	host      *client // nil while the host is away
	players   map[*client]*guest
	guests    []*guest    // Everyone who has joined, in order
	expiry    *time.Timer // Closes the room; set only while the host is away

	autoDraw time.Duration // Time between automatic draws, or 0
	nextDraw *time.Timer   // Set only while they are running

	guestsTimer *time.Timer // Set only while the host has old data
}

// NewHub returns a hub without rooms.
func NewHub(limits Limits) *Hub {
	return &Hub{
		limits:     limits,
		rooms:      map[string]*room{},
		clients:    map[*client]struct{}{},
		clientsPer: map[string]int{},
		roomsPer:   map[string]int{},
		failed:     failedJoins{},
	}
}

// enter registers a client, unless a limit has been reached.
func (h *Hub) enter(c *client) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closing || len(h.clients) >= h.limits.Connections ||
		h.clientsPer[c.ip] >= h.limits.ConnectionsPerIP {
		return false
	}
	h.clients[c] = struct{}{}
	h.clientsPer[c.ip]++
	h.running.Add(1)
	return true
}

// leave forgets a client whose connection has ended.
func (h *Hub) leave(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
	decrease(h.clientsPer, c.ip)
	h.running.Done()

	r := c.room
	if r == nil {
		return
	}
	c.room = nil
	if r.host != c {
		r.players[c].online--
		delete(r.players, c)
		h.sendGuestsSoon(r)
		return
	}
	r.host = nil
	h.scheduleDraw(r)
	r.toPlayers(reply{Type: hostAway})
	h.expireLater(r)
}

// expireLater closes a room if its host does not come back in time.
func (h *Hub) expireLater(r *room) {
	var timer *time.Timer
	timer = time.AfterFunc(h.limits.HostGrace, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		// The host may have come back while this was waiting for the lock
		if r.expiry == timer {
			h.close(r)
		}
	})
	r.expiry = timer
}

func (h *Hub) close(r *room) {
	if r.expiry != nil {
		r.expiry.Stop()
		r.expiry = nil
	}
	r.stopDraws()
	message := reply{Type: roomClosed}
	r.toPlayers(message)
	for player := range r.players {
		player.room = nil
	}
	if r.host != nil {
		r.host.send(message)
		r.host.room = nil
	}
	delete(h.rooms, r.id)
	decrease(h.roomsPer, r.creatorIP)
}

// handle processes one message of a client.
func (h *Hub) handle(c *client, data []byte) {
	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		c.sendError(errInvalidMessage)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	switch req.Type {
	case createRoom:
		h.create(c, req)
	case joinRoom:
		h.join(c, req)
	case resumeRoom:
		h.resume(c, req)
	case drawBall:
		h.draw(c)
	case setAuto:
		h.setAutoDraw(c, req)
	case finishGame:
		h.finish(c)
	case newGame:
		h.restart(c)
	case closeRoom:
		if c.isHost() {
			h.close(c.room)
		} else {
			c.sendError(errNotHost)
		}
	case ping:
		c.send(reply{Type: pong})
	default:
		c.sendError(errInvalidMessage)
	}
}

func (h *Hub) create(c *client, req request) {
	switch {
	case c.room != nil:
		c.sendError(errAlreadyInRoom)
		return
	case len(h.rooms) >= h.limits.Rooms:
		c.sendError(errServerFull)
		return
	case h.roomsPer[c.ip] >= h.limits.RoomsPerIP:
		c.sendError(errTooManyRooms)
		return
	}
	g, err := game.New(req.DrumSize, req.Theme)
	if err != nil {
		c.sendError(errInvalidGame)
		return
	}

	id := newCode()
	for h.rooms[id] != nil {
		id = newCode()
	}
	r := &room{
		id:        id,
		token:     rand.Text(),
		creatorIP: c.ip,
		game:      g,
		host:      c,
		players:   map[*client]*guest{},
	}
	h.rooms[id] = r
	h.roomsPer[c.ip]++
	c.room = r

	state := g.State()
	c.send(reply{
		Type:      roomCreated,
		RoomID:    id,
		HostToken: r.token,
		PublicURL: c.publicURL,
		State:     &state,
	})
}

func (h *Hub) join(c *client, req request) {
	if len(req.PlayerID) > maxGuestIDSize {
		c.sendError(errInvalidMessage)
		return
	}
	r := h.find(c, req.RoomID, nil)
	if r == nil {
		return
	}
	if len(r.players) >= h.limits.PlayersPerRoom {
		c.sendError(errRoomFull)
		return
	}
	r.players[c] = r.welcome(req.PlayerID, req.Name, h.limits.PlayersPerRoom)
	c.room = r
	h.sendGuestsSoon(r)
	state := r.game.State()
	c.send(reply{Type: joinedRoom, RoomID: r.id, HostAway: r.host == nil, State: &state})
}

func (h *Hub) resume(c *client, req request) {
	r := h.find(c, req.RoomID, func(r *room) bool {
		return subtle.ConstantTimeCompare([]byte(r.token), []byte(req.HostToken)) == 1
	})
	if r == nil {
		return
	}
	if r.expiry != nil {
		r.expiry.Stop()
		r.expiry = nil
	}
	if old := r.host; old != nil {
		// The same host opened another tab, or its old connection is dead
		// but has not timed out yet
		old.room = nil
		old.close(statusReplaced, "Host connected from another page")
	} else {
		r.toPlayers(reply{Type: hostBack})
	}
	r.host = c
	c.room = r
	state := r.game.State()
	c.send(reply{
		Type:      roomResumed,
		RoomID:    r.id,
		PublicURL: c.publicURL,
		Seconds:   int(r.autoDraw / time.Second),
		State:     &state,
	})
	r.sendGuests()
	h.scheduleDraw(r)
}

// find returns the room with a code, or reports the error to the client and
// returns nil. A room that is not allowed looks the same as a missing one.
func (h *Hub) find(c *client, code string, allowed func(*room) bool) *room {
	if c.room != nil {
		c.sendError(errAlreadyInRoom)
		return nil
	}
	if h.failed.recent(c.ip) >= h.limits.FailedJoinsPerIP {
		c.sendError(errTooManyAttempts)
		return nil
	}
	r := h.rooms[normalizeCode(code)]
	if r != nil && (allowed == nil || allowed(r)) {
		return r
	}

	h.failed.add(c.ip)
	c.sendError(errRoomNotFound)
	c.failedJoins++
	if c.failedJoins >= h.limits.FailedJoins {
		c.close(websocket.StatusPolicyViolation, "Too many attempts")
	}
	return nil
}

func (h *Hub) draw(c *client) {
	if !c.isHost() {
		c.sendError(errNotHost)
		return
	}
	if !c.room.game.State().IsGameActive {
		c.sendError(errGameFinished)
		return
	}
	h.drawIn(c.room)
}

// drawIn draws a ball in a room whose drum is not empty.
func (h *Hub) drawIn(r *room) {
	if _, err := r.game.Draw(); err != nil {
		panic(err) // The random source of the system never fails
	}
	r.toEveryone()
	h.scheduleDraw(r)
}

// finish ends a game without balls left, once the host has checked the cards.
func (h *Hub) finish(c *client) {
	if !c.isHost() {
		c.sendError(errNotHost)
		return
	}
	if err := c.room.game.Finish(); err != nil {
		c.sendError(errInvalidMessage) // The page only offers it at the end
		return
	}
	c.room.toEveryone()
}

// restart starts another game in the same room, with the same players.
func (h *Hub) restart(c *client) {
	if !c.isHost() {
		c.sendError(errNotHost)
		return
	}
	r := c.room
	// Players need time to get their next cards
	r.autoDraw = 0
	r.stopDraws()
	c.send(reply{Type: autoDraw})
	r.game.Restart()
	r.toEveryone()
}

func (h *Hub) setAutoDraw(c *client, req request) {
	if !c.isHost() {
		c.sendError(errNotHost)
		return
	}
	if req.Seconds != 0 && (req.Seconds < minAutoSeconds || req.Seconds > maxAutoSeconds) {
		c.sendError(errInvalidMessage)
		return
	}
	c.room.autoDraw = time.Duration(req.Seconds) * time.Second
	c.send(reply{Type: autoDraw, Seconds: req.Seconds})
	h.scheduleDraw(c.room)
}

// scheduleDraw starts the wait for the next automatic draw again. There is
// none while the host is away, since nobody could stop it to check a card.
func (h *Hub) scheduleDraw(r *room) {
	r.stopDraws()
	if r.autoDraw == 0 || r.host == nil || !r.game.State().IsGameActive {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(r.autoDraw, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		// It may have been stopped while this was waiting for the lock
		if r.nextDraw == timer {
			h.drawIn(r)
		}
	})
	r.nextDraw = timer
}

func (r *room) stopDraws() {
	if r.nextDraw != nil {
		r.nextDraw.Stop()
		r.nextDraw = nil
	}
}

// toEveryone sends the game to the host, who must be connected, and players.
func (r *room) toEveryone() {
	state := r.game.State()
	message := reply{Type: gameUpdate, State: &state}
	r.host.send(message)
	r.toPlayers(message)
}

func (r *room) toPlayers(message reply) {
	data := message.encode()
	for player := range r.players {
		player.sendEncoded(data)
	}
}

func decrease(counts map[string]int, key string) {
	if counts[key]--; counts[key] <= 0 {
		delete(counts, key)
	}
}
