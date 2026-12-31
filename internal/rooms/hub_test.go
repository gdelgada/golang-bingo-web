package rooms

import (
	"encoding/json"
	"slices"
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

// take returns the oldest message waiting for a client, if there is one.
func take(t *testing.T, c *client) (reply, bool) {
	t.Helper()
	select {
	case data := <-c.queue:
		var message reply
		if err := json.Unmarshal(data, &message); err != nil {
			t.Fatal(err)
		}
		return message, true
	default:
		return reply{}, false
	}
}

// next is like take, but skips the lists of players, which come at any
// time and have their own tests, and there must be a message.
func next(t *testing.T, c *client) reply {
	t.Helper()
	for {
		message, ok := take(t, c)
		if !ok {
			t.Fatal("no message waiting")
		}
		if message.Type != playerList {
			return message
		}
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
	for {
		message, ok := take(t, c)
		if !ok {
			return
		}
		if message.Type != playerList {
			t.Fatalf("unexpected message: %+v", message)
		}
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

func TestHostFinishesTheGameWhenTheDrumIsEmpty(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	player := joinAs(t, h, "player", room.RoomID)
	for i := range 10 {
		send(h, host, request{Type: finishGame})
		expect(t, host, errorReply, errInvalidMessage)

		send(h, host, request{Type: drawBall})
		for _, c := range []*client{host, player} {
			got := expect(t, c, gameUpdate, "").State
			if got.IsGameActive != (i < 9) || got.IsFinished {
				t.Fatalf("after ball %d the game is %+v", i+1, got)
			}
		}
	}
	send(h, host, request{Type: drawBall})
	expect(t, host, errorReply, errGameFinished)

	send(h, host, request{Type: finishGame})
	for _, c := range []*client{host, player} {
		if got := expect(t, c, gameUpdate, "").State; !got.IsFinished || got.LastBall == nil {
			t.Errorf("the finished game is %+v", got)
		}
	}

	// Those who arrive later see it too
	late := connect(t, h, "late")
	send(h, late, request{Type: joinRoom, RoomID: room.RoomID})
	if !expect(t, late, joinedRoom, "").State.IsFinished {
		t.Error("not finished for a late player")
	}
	h.leave(host)
	back := connect(t, h, "host")
	send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
	if !expect(t, back, roomResumed, "").State.IsFinished {
		t.Error("not finished after resuming the room")
	}
}

func TestNewGameInTheSameRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host := connect(t, h, "host")
		send(h, host, request{Type: createRoom, DrumSize: 12, Theme: "summer"})
		room := expect(t, host, roomCreated, "")
		player := joinAs(t, h, "player", room.RoomID)

		// Both in the middle of a game and after its last ball
		for _, balls := range []int{5, 12} {
			send(h, host, request{Type: setAuto, Seconds: 3})
			expect(t, host, autoDraw, "")
			time.Sleep(time.Duration(balls) * 3 * time.Second)
			synctest.Wait()
			for range balls {
				expect(t, host, gameUpdate, "")
				expect(t, player, gameUpdate, "")
			}
			if balls == 12 {
				send(h, host, request{Type: finishGame})
				expect(t, host, gameUpdate, "")
				expect(t, player, gameUpdate, "")
			}

			send(h, host, request{Type: newGame})
			if got := expect(t, host, autoDraw, "").Seconds; got != 0 {
				t.Errorf("still drawing every %d seconds", got)
			}
			for _, c := range []*client{host, player} {
				got := expect(t, c, gameUpdate, "").State
				if got.LastBall != nil || slices.Contains(got.Drum, true) || !got.IsGameActive ||
					got.IsFinished || got.DrumSize != 12 || got.Theme != "summer" {
					t.Errorf("after %d balls, the new game is %+v", balls, got)
				}
			}
			time.Sleep(time.Hour)
			synctest.Wait()
			expectNothing(t, player)
		}

		// The code and the key of the host are still valid
		joinAs(t, h, "late", room.RoomID)
		h.leave(host)
		back := connect(t, h, "host")
		send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		expect(t, back, roomResumed, "")
	})
}

func TestOnlyTheHostControlsTheRoom(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, room := openRoom(t, h, "host")
	player := joinAs(t, h, "player", room.RoomID)
	stranger := connect(t, h, "stranger")

	for _, c := range []*client{player, stranger} {
		for _, kind := range []string{drawBall, setAuto, finishGame, newGame, closeRoom} {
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

func TestAutomaticDraws(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		wait := func(d time.Duration) {
			time.Sleep(d)
			synctest.Wait()
		}

		send(h, host, request{Type: setAuto, Seconds: 5})
		if got := expect(t, host, autoDraw, "").Seconds; got != 5 {
			t.Fatalf("interval of %d seconds, want 5", got)
		}
		wait(5*time.Second - time.Millisecond)
		expectNothing(t, player)
		wait(time.Millisecond)
		first := *expect(t, player, gameUpdate, "").State.LastBall
		if got := *expect(t, host, gameUpdate, "").State.LastBall; got != first {
			t.Errorf("host got ball %d, player %d", got, first)
		}
		wait(5 * time.Second)
		expect(t, host, gameUpdate, "")
		expect(t, player, gameUpdate, "")

		// A ball asked by the host starts the wait again
		wait(4 * time.Second)
		send(h, host, request{Type: drawBall})
		expect(t, host, gameUpdate, "")
		expect(t, player, gameUpdate, "")
		wait(4 * time.Second)
		expectNothing(t, player)

		// So does another interval
		send(h, host, request{Type: setAuto, Seconds: 20})
		expect(t, host, autoDraw, "")
		wait(19 * time.Second)
		expectNothing(t, player)
		wait(time.Second)
		expect(t, host, gameUpdate, "")
		expect(t, player, gameUpdate, "")

		send(h, host, request{Type: setAuto})
		expect(t, host, autoDraw, "")
		wait(time.Hour)
		expectNothing(t, host)
		expectNothing(t, player)
	})
}

func TestAutomaticDrawsWaitForTheHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		send(h, host, request{Type: setAuto, Seconds: 10})
		time.Sleep(9 * time.Second)
		h.leave(host)
		expect(t, player, hostAway, "")
		time.Sleep(time.Minute)
		synctest.Wait()
		expectNothing(t, player)

		back := connect(t, h, "host")
		send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		if got := expect(t, back, roomResumed, "").Seconds; got != 10 {
			t.Errorf("resumed with %d seconds, want 10", got)
		}
		expect(t, player, hostBack, "")
		time.Sleep(10 * time.Second)
		synctest.Wait()
		expect(t, player, gameUpdate, "")

		h.leave(back)
		expect(t, player, hostAway, "")
		time.Sleep(DefaultLimits.HostGrace)
		synctest.Wait()
		expect(t, player, roomClosed, "")
		time.Sleep(time.Hour)
		synctest.Wait()
		expectNothing(t, player)
	})
}

func TestAutomaticDrawsEndWithTheGame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, _ := openRoom(t, h, "host") // 10 balls
		send(h, host, request{Type: setAuto, Seconds: 3})
		expect(t, host, autoDraw, "")
		time.Sleep(time.Hour)
		synctest.Wait()
		for i := range 10 {
			if got := expect(t, host, gameUpdate, "").State.IsGameActive; got != (i < 9) {
				t.Fatalf("after ball %d the game is active: %v", i+1, got)
			}
		}
		expectNothing(t, host)
	})
}

func TestAutomaticDrawsStopWithTheRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinAs(t, h, "player", room.RoomID)
		send(h, host, request{Type: setAuto, Seconds: 3})
		send(h, host, request{Type: closeRoom})
		expect(t, player, roomClosed, "")
		time.Sleep(time.Hour)
		synctest.Wait()
		expectNothing(t, player)
	})
}

func TestAutomaticDrawsNeedAValidInterval(t *testing.T) {
	h := NewHub(DefaultLimits)
	host, _ := openRoom(t, h, "host")
	for _, seconds := range []int{-1, 1, minAutoSeconds - 1, maxAutoSeconds + 1, 1 << 40} {
		send(h, host, request{Type: setAuto, Seconds: seconds})
		expect(t, host, errorReply, errInvalidMessage)
	}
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
