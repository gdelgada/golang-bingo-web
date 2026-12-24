package rooms

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// These tests use real connections.

func startServer(t *testing.T, limits Limits) (*Hub, string) {
	t.Helper()
	hub := NewHub(limits)
	srv := httptest.NewServer(&Handler{
		Hub:       hub,
		ClientIP:  func(*http.Request) string { return "client" },
		PublicURL: func(*http.Request) string { return "http://192.168.1.5:8000" },
	})
	t.Cleanup(srv.Close)
	return hub, srv.URL
}

func testContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func dial(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.Dial(testContext(t), url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func exchange(t *testing.T, conn *websocket.Conn, req request) reply {
	t.Helper()
	if err := wsjson.Write(testContext(t), conn, req); err != nil {
		t.Fatal(err)
	}
	return receive(t, conn)
}

func receive(t *testing.T, conn *websocket.Conn) reply {
	t.Helper()
	var message reply
	if err := wsjson.Read(testContext(t), conn, &message); err != nil {
		t.Fatal(err)
	}
	return message
}

// closeStatus reads until the server ends the connection.
func closeStatus(t *testing.T, conn *websocket.Conn) websocket.StatusCode {
	t.Helper()
	ctx := testContext(t)
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			if ctx.Err() != nil {
				t.Fatal("the server did not close the connection")
			}
			return websocket.CloseStatus(err)
		}
	}
}

// waitEmpty waits until the hub has forgotten all its clients.
func waitEmpty(t *testing.T, h *Hub) {
	t.Helper()
	for range 500 {
		h.mu.Lock()
		clients, perIP := len(h.clients), len(h.clientsPer)
		h.mu.Unlock()
		if clients == 0 && perIP == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the hub still has clients")
}

func TestGameOverTheNetwork(t *testing.T) {
	hub, url := startServer(t, DefaultLimits)
	host := dial(t, url)
	room := exchange(t, host, request{Type: createRoom, DrumSize: 90, Theme: "summer"})
	if room.Type != roomCreated || room.PublicURL != "http://192.168.1.5:8000" {
		t.Fatalf("got %+v", room)
	}
	player := dial(t, url)
	if got := exchange(t, player, request{Type: joinRoom, RoomID: room.RoomID}); got.Type != joinedRoom || got.PublicURL != "" {
		t.Fatalf("got %+v", got)
	}
	ball := *exchange(t, host, request{Type: drawBall}).State.LastBall
	if got := *receive(t, player).State.LastBall; got != ball {
		t.Errorf("player got ball %d, host %d", got, ball)
	}

	host.CloseNow() // As if the network failed
	if got := receive(t, player); got.Type != hostAway {
		t.Fatalf("got %+v", got)
	}
	back := dial(t, url)
	got := exchange(t, back, request{Type: resumeRoom, RoomID: room.RoomID, HostToken: room.HostToken})
	if got.Type != roomResumed || *got.State.LastBall != ball {
		t.Fatalf("got %+v", got)
	}
	if got := receive(t, player); got.Type != hostBack {
		t.Fatalf("got %+v", got)
	}

	back.Close(websocket.StatusNormalClosure, "")
	player.Close(websocket.StatusNormalClosure, "")
	waitEmpty(t, hub)
}

func TestOtherSitesCannotConnect(t *testing.T) {
	hub, url := startServer(t, DefaultLimits)
	for origin, want := range map[string]int{
		url:                    http.StatusSwitchingProtocols,
		"https://evil.example": http.StatusForbidden,
		"null":                 http.StatusForbidden,
		url + ".evil.example":  http.StatusForbidden,
		"http://evil.example/" + strings.TrimPrefix(url, "http://"): http.StatusForbidden,
	} {
		conn, res, err := websocket.Dial(testContext(t), url, &websocket.DialOptions{
			HTTPHeader: http.Header{"Origin": {origin}},
		})
		if err == nil {
			conn.CloseNow()
		}
		if res == nil || res.StatusCode != want {
			t.Errorf("origin %q: got %v, want %d", origin, res, want)
		}
	}
	waitEmpty(t, hub)
}

func TestAbusiveClientsAreDisconnected(t *testing.T) {
	hub, url := startServer(t, DefaultLimits)
	ctx := testContext(t)

	t.Run("long message", func(t *testing.T) {
		conn := dial(t, url)
		conn.Write(ctx, websocket.MessageText, []byte(strings.Repeat("x", int(DefaultLimits.MessageBytes)+1)))
		if got := closeStatus(t, conn); got != websocket.StatusMessageTooBig {
			t.Errorf("closed with %v", got)
		}
	})
	t.Run("binary message", func(t *testing.T) {
		conn := dial(t, url)
		conn.Write(ctx, websocket.MessageBinary, []byte("{}"))
		if got := closeStatus(t, conn); got != websocket.StatusUnsupportedData {
			t.Errorf("closed with %v", got)
		}
	})
	t.Run("too many messages", func(t *testing.T) {
		conn := dial(t, url)
		// Twice the limit, so that it does not matter if a second goes by
		for range 2*DefaultLimits.MessagesPerSecond + 1 {
			if conn.Write(ctx, websocket.MessageText, []byte("{}")) != nil {
				break
			}
		}
		closeStatus(t, conn) // The code may be lost if the queue is full
	})
	waitEmpty(t, hub)
}

func TestTooManyConnections(t *testing.T) {
	limits := DefaultLimits
	limits.ConnectionsPerIP = 1
	_, url := startServer(t, limits)
	dial(t, url)
	conn, res, err := websocket.Dial(testContext(t), url, nil)
	if err == nil {
		conn.CloseNow()
	}
	if res == nil || res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("got %v", res)
	}
}

func TestShutdown(t *testing.T) {
	hub, url := startServer(t, DefaultLimits)
	conn := dial(t, url)
	exchange(t, conn, request{Type: createRoom, DrumSize: 90, Theme: "default"})

	status := make(chan websocket.StatusCode, 1)
	go func() {
		_, _, err := conn.Read(context.Background())
		status <- websocket.CloseStatus(err)
	}()
	if err := hub.Shutdown(testContext(t)); err != nil {
		t.Fatal(err)
	}
	if got := <-status; got != websocket.StatusGoingAway {
		t.Errorf("closed with %v", got)
	}
	if hub.enter(newClient("late", "")) {
		t.Error("accepted a client after closing")
	}
}
