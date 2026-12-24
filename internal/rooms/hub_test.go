package rooms

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// These tests use clients without a network connection, so that they control
// the clock and the order of events.

func connect(t *testing.T, h *Hub, ip string) *client {
	t.Helper()
	c := newClient(ip, "")
	if !h.enter(c) {
		t.Fatalf("client from %s was not accepted", ip)
	}
	return c
}

func (c *client) isClosed() bool {
	select {
	case <-c.closed:
		return true
	default:
		return false
	}
}

func send(h *Hub, c *client, req request) {
	data, _ := json.Marshal(req)
	h.handle(c, data)
}

// next returns the oldest message waiting for a client.
func next(t *testing.T, c *client) reply {
	t.Helper()
	select {
	case data := <-c.queue:
		var message reply
		if err := json.Unmarshal(data, &message); err != nil {
			t.Fatal(err)
		}
		return message
	default:
		t.Fatal("no message waiting")
		return reply{}
	}
}

func expect(t *testing.T, c *client, kind, code string) reply {
	t.Helper()
	message := next(t, c)
	if message.Type != kind || message.Code != code {
		t.Fatalf("got %s %s, want %s %s", message.Type, message.Code, kind, code)
	}
	return message
}

func expectNothing(t *testing.T, c *client) {
	t.Helper()
	select {
	case data := <-c.queue:
		t.Fatalf("unexpected message: %s", data)
	default:
	}
}

func openRoom(t *testing.T, h *Hub, ip string) (*client, reply) {
	t.Helper()
	host := connect(t, h, ip)
	send(h, host, request{Type: createRoom, DrumSize: 10, Theme: "default"})
	return host, expect(t, host, roomCreated, "")
}

func joinAs(t *testing.T, h *Hub, ip, room string) *client {
	t.Helper()
	player := connect(t, h, ip)
	send(h, player, request{Type: joinRoom, RoomID: room})
	expect(t, player, joinedRoom, "")
	return player
}

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		code := newCode()
		if len(code) != codeLength || strings.Trim(code, codeSymbols) != "" {
			t.Fatalf("invalid code %q", code)
		}
		if seen[code] {
			t.Fatalf("repeated code %q", code)
		}
		seen[code] = true
	}
}

func TestEveryoneSeesTheSameGame(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	early := joinAs(t, h, "early", " "+strings.ToLower(room.RoomID)+" ")

	send(h, host, request{Type: drawBall})
	want := expect(t, host, gameUpdate, "").State
	if want.LastBall == nil || !want.Drum[*want.LastBall-1] {
		t.Fatalf("no ball in %+v", want)
	}
	if got := expect(t, early, gameUpdate, "").State; *got.LastBall != *want.LastBall {
		t.Errorf("player got ball %d, host %d", *got.LastBall, *want.LastBall)
	}

	late := connect(t, h, "late")
	send(h, late, request{Type: joinRoom, RoomID: room.RoomID})
	if got := expect(t, late, joinedRoom, "").State; *got.LastBall != *want.LastBall {
		t.Errorf("late player got ball %d, want %d", *got.LastBall, *want.LastBall)
	}
}

func TestGameEndsWhenTheDrumIsEmpty(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, _ := openRoom(t, h, "host")
	for i := range 10 {
		send(h, host, request{Type: drawBall})
		if got := expect(t, host, gameUpdate, "").State.IsGameActive; got != (i < 9) {
			t.Fatalf("after ball %d the game is active: %v", i+1, got)
		}
	}
	send(h, host, request{Type: drawBall})
	expect(t, host, errorReply, errGameFinished)
}

func TestOnlyTheHostControlsTheRoom(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	player := joinAs(t, h, "player", room.RoomID)
	stranger := connect(t, h, "stranger")

	for _, c := range []*client{player, stranger} {
		for _, kind := range []string{drawBall, closeRoom} {
			send(h, c, request{Type: kind})
			expect(t, c, errorReply, errNotHost)
		}
	}
	expectNothing(t, host)
	if len(h.rooms) != 1 {
		t.Error("the room was closed")
	}
}

func TestPlayersNeverReceiveTheHostToken(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	if len(room.HostToken) < 26 { // 130 bits
		t.Errorf("weak token %q", room.HostToken)
	}
	player := connect(t, h, "player")
	send(h, player, request{Type: joinRoom, RoomID: room.RoomID})
	send(h, host, request{Type: drawBall})
	h.leave(host)
	back := connect(t, h, "host")
	send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
	send(h, back, request{Type: closeRoom})

	for _, want := range []string{joinedRoom, gameUpdate, hostAway, hostBack, roomClosed} {
		if message := expect(t, player, want, ""); message.HostToken != "" {
			t.Errorf("%s includes the token", want)
		}
	}
}

func TestInvalidMessages(t *testing.T) {
	h := NewHub(DefaultLimits)
	c := connect(t, h, "client")
	for _, tt := range []struct{ data, code string }{
		{"not json", errInvalidMessage},
		{"[]", errInvalidMessage},
		{"null", errInvalidMessage},
		{`{"type":"OTHER"}`, errInvalidMessage},
		{`{"type":"CREATE_ROOM","drumSize":10.5,"theme":"default"}`, errInvalidMessage},
		{`{"type":"CREATE_ROOM","drumSize":"90","theme":"default"}`, errInvalidMessage},
		{`{"type":"CREATE_ROOM"}`, errInvalidGame},
		{`{"type":"CREATE_ROOM","drumSize":9,"theme":"default"}`, errInvalidGame},
		{`{"type":"CREATE_ROOM","drumSize":1000000,"theme":"default"}`, errInvalidGame},
		{`{"type":"CREATE_ROOM","drumSize":90,"theme":"<script>"}`, errInvalidGame},
	} {
		h.handle(c, []byte(tt.data))
		if message := next(t, c); message.Code != tt.code {
			t.Errorf("%s: got %s, want %s", tt.data, message.Code, tt.code)
		}
	}
	if len(h.rooms) != 0 {
		t.Error("a room was created")
	}
}

func TestPing(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, _ := openRoom(t, h, "host")
	for _, c := range []*client{host, connect(t, h, "stranger")} {
		send(h, c, request{Type: ping})
		expect(t, c, pong, "")
	}
}

func TestOneRoomPerConnection(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	player := joinAs(t, h, "player", room.RoomID)
	for _, c := range []*client{host, player} {
		send(h, c, request{Type: createRoom, DrumSize: 10, Theme: "default"})
		expect(t, c, errorReply, errAlreadyInRoom)
		send(h, c, request{Type: joinRoom, RoomID: room.RoomID})
		expect(t, c, errorReply, errAlreadyInRoom)
	}
}

func TestLimits(t *testing.T) {
	limits := DefaultLimits
	limits.Connections, limits.ConnectionsPerIP = 6, 3
	limits.Rooms, limits.RoomsPerIP, limits.PlayersPerRoom = 3, 2, 1
	h := NewHub(limits)

	_, room := openRoom(t, h, "a")
	openRoom(t, h, "a")
	third := connect(t, h, "a")
	send(h, third, request{Type: createRoom, DrumSize: 10, Theme: "default"})
	expect(t, third, errorReply, errTooManyRooms)
	if h.enter(newClient("a", "")) {
		t.Error("accepted too many connections from an address")
	}

	b, _ := openRoom(t, h, "b")
	c := connect(t, h, "c")
	send(h, c, request{Type: createRoom, DrumSize: 10, Theme: "default"})
	expect(t, c, errorReply, errServerFull)

	joinAs(t, h, "b", room.RoomID)
	send(h, c, request{Type: joinRoom, RoomID: room.RoomID})
	expect(t, c, errorReply, errRoomFull)
	if h.enter(newClient("d", "")) {
		t.Error("accepted too many connections")
	}

	// Everything is released again
	send(h, b, request{Type: closeRoom})
	expect(t, b, roomClosed, "")
	send(h, c, request{Type: createRoom, DrumSize: 10, Theme: "default"})
	expect(t, c, roomCreated, "")
	h.leave(third)
	connect(t, h, "a")
}

func TestLeavingARoomDoesNotReleaseItsQuota(t *testing.T) {
	limits := DefaultLimits
	limits.RoomsPerIP = 2
	h := NewHub(limits)
	for range 2 {
		host, _ := openRoom(t, h, "attacker")
		h.leave(host)
	}
	c := connect(t, h, "attacker")
	send(h, c, request{Type: createRoom, DrumSize: 10, Theme: "default"})
	expect(t, c, errorReply, errTooManyRooms)
}

func TestGuessingCodes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		_, room := openRoom(t, h, "host")

		for range DefaultLimits.FailedJoinsPerIP / DefaultLimits.FailedJoins {
			c := connect(t, h, "attacker")
			for i := range DefaultLimits.FailedJoins {
				// A wrong token must count, and look like a missing room
				req := request{Type: joinRoom, RoomID: "000000"}
				if i%2 == 1 {
					req = request{Type: resumeRoom, RoomID: room.RoomID, HostToken: "wrong"}
				}
				send(h, c, req)
				expect(t, c, errorReply, errRoomNotFound)
			}
			if !c.isClosed() {
				t.Fatal("connection still open after too many attempts")
			}
			h.leave(c)
		}

		c := connect(t, h, "attacker")
		send(h, c, request{Type: joinRoom, RoomID: room.RoomID})
		expect(t, c, errorReply, errTooManyAttempts)
		joinAs(t, h, "player", room.RoomID) // Others are not affected

		time.Sleep(failedJoinWindow)
		send(h, c, request{Type: joinRoom, RoomID: room.RoomID})
		expect(t, c, joinedRoom, "")
	})
}

func TestHostComesBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		send(h, host, request{Type: drawBall})
		want := expect(t, player, gameUpdate, "").State

		h.leave(host)
		expect(t, player, hostAway, "")
		late := connect(t, h, "late")
		send(h, late, request{Type: joinRoom, RoomID: room.RoomID})
		if !expect(t, late, joinedRoom, "").HostAway {
			t.Error("a new player does not know that the host is away")
		}

		time.Sleep(DefaultLimits.HostGrace - time.Second)
		back := connect(t, h, "other address")
		send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		if got := expect(t, back, roomResumed, "").State; *got.LastBall != *want.LastBall {
			t.Errorf("resumed with ball %d, want %d", *got.LastBall, *want.LastBall)
		}
		expect(t, player, hostBack, "")

		time.Sleep(2 * DefaultLimits.HostGrace)
		send(h, back, request{Type: drawBall})
		expect(t, back, gameUpdate, "")
		expect(t, player, gameUpdate, "")
	})
}

func TestRoomClosesWithoutItsHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		h.leave(host)
		expect(t, player, hostAway, "")

		time.Sleep(DefaultLimits.HostGrace - time.Second)
		synctest.Wait()
		expectNothing(t, player)
		time.Sleep(time.Second)
		synctest.Wait()
		expect(t, player, roomClosed, "")

		back := connect(t, h, "host")
		send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		expect(t, back, errorReply, errRoomNotFound)
		if len(h.rooms) != 0 || len(h.roomsPer) != 0 {
			t.Errorf("rooms left: %v %v", h.rooms, h.roomsPer)
		}
		openRoom(t, h, "player 2")
		send(h, player, request{Type: createRoom, DrumSize: 10, Theme: "default"})
		expect(t, player, roomCreated, "") // Free to use another room
	})
}

func TestHostOpensAnotherPage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		old, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		tab := connect(t, h, "host")
		send(h, tab, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		expect(t, tab, roomResumed, "")

		if !old.isClosed() || old.closeCode != statusReplaced {
			t.Error("the old page is still connected")
		}
		send(h, old, request{Type: drawBall})
		expect(t, old, errorReply, errNotHost)

		h.leave(old) // Must not count as the host leaving
		time.Sleep(2 * DefaultLimits.HostGrace)
		synctest.Wait()
		expectNothing(t, player)
		send(h, tab, request{Type: drawBall})
		expect(t, player, gameUpdate, "")
	})
}

func TestSlowPlayerIsDisconnected(t *testing.T) {
	h := NewHub(DefaultLimits)
	host := connect(t, h, "host")
	send(h, host, request{Type: createRoom, DrumSize: 90, Theme: "default"})
	room := expect(t, host, roomCreated, "")
	slow := joinAs(t, h, "slow", room.RoomID)
	fast := joinAs(t, h, "fast", room.RoomID)

	for i := range queueSize + 1 {
		if slow.isClosed() {
			t.Fatalf("disconnected with only %d messages waiting", i)
		}
		send(h, host, request{Type: drawBall})
		expect(t, host, gameUpdate, "")
		expect(t, fast, gameUpdate, "")
	}
	if !slow.isClosed() {
		t.Error("the slow player is still connected")
	}
	if fast.isClosed() || host.isClosed() {
		t.Error("another client was disconnected")
	}
}
