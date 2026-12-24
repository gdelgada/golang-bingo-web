package rooms

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	// statusReplaced tells the browser not to reconnect: another page of the
	// same host has taken over. Codes from 4000 are for applications.
	statusReplaced websocket.StatusCode = 4000

	queueSize    = 16
	writeTimeout = 10 * time.Second
	pingInterval = 30 * time.Second
)

// client is a browser connected to the hub.
type client struct {
	ip        string
	publicURL string

	// Guarded by Hub.mu
	room        *room // nil outside a room
	failedJoins int

	queue chan []byte // Messages waiting to be written

	closeOnce   sync.Once
	closed      chan struct{} // Closed to end the connection
	closeCode   websocket.StatusCode
	closeReason string
}

func newClient(ip, publicURL string) *client {
	return &client{
		ip:        ip,
		publicURL: publicURL,
		queue:     make(chan []byte, queueSize),
		closed:    make(chan struct{}),
	}
}

func (c *client) isHost() bool {
	return c.room != nil && c.room.host == c
}

func (c *client) send(message reply) {
	c.sendEncoded(message.encode())
}

func (c *client) sendError(code string) {
	c.send(reply{Type: errorReply, Code: code})
}

// sendEncoded never blocks: a client that does not keep up is disconnected so
// that it cannot delay the others.
func (c *client) sendEncoded(data []byte) {
	select {
	case c.queue <- data:
	default:
		c.close(websocket.StatusPolicyViolation, "Too slow")
	}
}

// close ends the connection after writing the messages already queued.
func (c *client) close(code websocket.StatusCode, reason string) {
	c.closeOnce.Do(func() {
		c.closeCode, c.closeReason = code, reason
		close(c.closed)
	})
}

// Handler serves the WebSocket connections of a hub.
type Handler struct {
	Hub *Hub
	// ClientIP returns the address that the limits per IP apply to.
	ClientIP func(*http.Request) string
	// PublicURL returns where players can open the page, or "" if it is the
	// same address the request was sent to.
	PublicURL func(*http.Request) string
}

func (s *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c := newClient(s.ClientIP(r), s.PublicURL(r))
	if !s.Hub.enter(c) {
		http.Error(w, "Too many connections", http.StatusServiceUnavailable)
		return
	}
	defer s.Hub.leave(c)

	// Accept rejects the pages of other sites by comparing Origin and Host
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has already replied
	}
	defer conn.CloseNow()
	conn.SetReadLimit(s.Hub.limits.MessageBytes)

	ctx, cancel := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	workers.Go(func() { c.write(ctx, conn) })
	workers.Go(func() { keepAlive(ctx, conn) })
	s.Hub.read(ctx, c, conn)
	cancel()
	workers.Wait()
}

// read handles messages until the connection ends.
func (h *Hub) read(ctx context.Context, c *client, conn *websocket.Conn) {
	var windowStart time.Time
	inWindow := 0
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		select {
		case <-c.closed:
			continue // Ignore what was sent before noticing the close
		default:
		}

		if now := time.Now(); now.Sub(windowStart) >= time.Second {
			windowStart, inWindow = now, 0
		}
		inWindow++
		switch {
		case inWindow > h.limits.MessagesPerSecond:
			c.close(websocket.StatusPolicyViolation, "Too many messages")
		case kind != websocket.MessageText:
			c.close(websocket.StatusUnsupportedData, "Text messages only")
		default:
			h.handle(c, data)
		}
	}
}

// write sends the queued messages until the client is closed.
func (c *client) write(ctx context.Context, conn *websocket.Conn) {
	defer conn.CloseNow() // Also ends read
	for {
		select {
		case data := <-c.queue:
			if write(ctx, conn, data) != nil {
				return
			}
		case <-c.closed:
			for {
				select {
				case data := <-c.queue:
					if write(ctx, conn, data) != nil {
						return
					}
				default:
					conn.Close(c.closeCode, c.closeReason)
					return
				}
			}
		case <-ctx.Done():
			return
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, data)
}

// keepAlive detects dead connections and keeps proxies from closing idle ones.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				conn.CloseNow()
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// Shutdown closes every connection and waits for them to end.
func (h *Hub) Shutdown(ctx context.Context) error {
	h.mu.Lock()
	h.closing = true
	for c := range h.clients {
		c.close(websocket.StatusGoingAway, "Server is restarting")
	}
	for _, r := range h.rooms {
		r.stopDraws()
		if r.expiry != nil {
			r.expiry.Stop()
		}
	}
	h.mu.Unlock()

	done := make(chan struct{})
	go func() {
		h.running.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
