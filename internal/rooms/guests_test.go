package rooms

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// expectGuests waits for the changes to reach the host and checks the last
// list. Absent guests end with a "-".
func expectGuests(t *testing.T, host *client, want ...string) {
	t.Helper()
	time.Sleep(guestsDelay)
	synctest.Wait()
	var list *reply
	for {
		message, ok := take(t, host)
		if !ok {
			break
		}
		if message.Type == playerList {
			list = &message
		}
	}
	if list == nil {
		t.Fatal("the host got no list")
	}
	got := []string{}
	for _, g := range list.Players {
		name := g.Name
		if !g.Online {
			name += "-"
		}
		got = append(got, name)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the host sees %q, want %q", got, want)
	}
}

func joinWith(t *testing.T, h *Hub, room, id, name string) *client {
	t.Helper()
	player := connect(t, h, "player")
	send(h, player, request{Type: joinRoom, RoomID: room, PlayerID: id, Name: name})
	expect(t, player, joinedRoom, "")
	return player
}

func TestHostSeesEveryoneWhoJoined(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		ana := joinWith(t, h, room.RoomID, "id-ana", "  Ana ")
		anonymous := joinWith(t, h, room.RoomID, "id-2", "")
		// Two people can choose the same name, and old pages send no id
		joinWith(t, h, room.RoomID, "id-3", "Ana")
		joinWith(t, h, room.RoomID, "", "")
		joinWith(t, h, room.RoomID, "", "")
		expectGuests(t, host, "Ana", "", "Ana", "", "")

		h.leave(ana)
		expectGuests(t, host, "Ana-", "", "Ana", "", "")

		// Back with another name, before the old connection times out
		old := joinWith(t, h, room.RoomID, "id-ana", "Ana María")
		joinWith(t, h, room.RoomID, "id-ana", "Ana María")
		h.leave(old)
		expectGuests(t, host, "Ana María", "", "Ana", "", "")

		send(h, host, request{Type: newGame})
		h.leave(host)
		h.leave(anonymous)
		back := connect(t, h, "host")
		send(h, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
		expectGuests(t, back, "Ana María", "-", "Ana", "", "")
	})
}

func TestOnlyTheHostSeesThePlayers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		player := joinWith(t, h, room.RoomID, "secret-1", "Ana")
		joinWith(t, h, room.RoomID, "secret-2", "Luis")
		send(h, host, request{Type: drawBall})
		time.Sleep(time.Minute)
		synctest.Wait()
		for range len(player.queue) {
			if data := string(<-player.queue); strings.Contains(data, "Luis") {
				t.Errorf("a player got %s", data)
			}
		}
		for range len(host.queue) {
			if data := string(<-host.queue); strings.Contains(data, "secret") {
				t.Errorf("the host got the id of a player: %s", data)
			}
		}
	})
}

func TestManyPlayersAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limits := DefaultLimits
		limits.PlayersPerRoom = 50
		h := NewHub(limits)
		host, room := openRoom(t, h, "host")
		var players []*client
		var want []string
		for i := range 50 {
			name := fmt.Sprint("Player ", i)
			players = append(players, joinWith(t, h, room.RoomID, name, name))
			want = append(want, name)
		}
		if got := len(host.queue); got != 0 {
			t.Errorf("%d messages for the host before the wait", got)
		}
		expectGuests(t, host, want...)

		// The room forgets the oldest absent player, never one who is there
		h.leave(players[1])
		h.leave(players[3])
		joinWith(t, h, room.RoomID, "new", "New")
		want = append(slices.Delete(want, 1, 2), "New")
		want[2] += "-"
		expectGuests(t, host, want...)
		if host.isClosed() {
			t.Error("the host was disconnected")
		}
	})
}

func TestPlayersAfterTheRoomCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHub(DefaultLimits)
		host, room := openRoom(t, h, "host")
		joinWith(t, h, room.RoomID, "id", "Ana")
		send(h, host, request{Type: closeRoom})
		expect(t, host, roomClosed, "")
		time.Sleep(time.Minute)
		synctest.Wait()
		if len(host.queue) > 0 {
			t.Errorf("unexpected message: %s", <-host.queue)
		}
	})
}

func TestPlayerIDTooLong(t *testing.T) {
	h := NewHub(DefaultLimits)
	_, room := openRoom(t, h, "host")
	player := connect(t, h, "player")
	send(h, player, request{Type: joinRoom, RoomID: room.RoomID, PlayerID: strings.Repeat("a", 65)})
	expect(t, player, errorReply, errInvalidMessage)
}

func TestCleanName(t *testing.T) {
	for name, want := range map[string]string{
		"":                         "",
		" \t\n ":                   "",
		"  Ana \n  María ":         "Ana María",
		"José 🎉":                   "José 🎉",
		"\u202eanA\u0000\u200b":    "anA",
		"<b>Ana</b>":               "<b>Ana</b>", // The page never reads it as HTML
		strings.Repeat("ñ", 21):    strings.Repeat("ñ", 20),
		"1234567890123456789 Ana1": "1234567890123456789",
	} {
		if got := cleanName(name); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", name, got, want)
		}
	}
}
