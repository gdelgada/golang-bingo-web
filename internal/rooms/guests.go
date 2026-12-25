package rooms

import (
	"crypto/rand"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	// maxNameLength must match the maxlength of playerName in index.html.
	maxNameLength  = 20
	maxGuestIDSize = 64
	// guestsDelay joins the changes of many players arriving at once in a
	// single message to the host.
	guestsDelay = 250 * time.Millisecond
)

// guest is someone who has joined a room, even if they are not there now.
type guest struct {
	// id is a secret of the player's browser, to recognize it when it comes
	// back. Never send it to anyone.
	id     string
	name   string // Empty if the player is anonymous
	online int    // Connections: a lost one may not have timed out yet
}

// guestInfo is what the host knows about a guest.
type guestInfo struct {
	Name   string `json:"name,omitempty"`
	Online bool   `json:"online"`
}

// cleanName makes a name written by a player safe to show in one line.
func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsGraphic(r): // Such as those that reverse the text
			return -1
		}
		return r
	}, name)
	name = strings.Join(strings.Fields(name), " ")
	if runes := []rune(name); len(runes) > maxNameLength {
		name = strings.TrimSpace(string(runes[:maxNameLength]))
	}
	return name
}

// welcome returns the guest with an id, who may be coming back, or adds it.
// The room remembers at most limit guests: the oldest absent one leaves room.
func (r *room) welcome(id, name string, limit int) *guest {
	if id == "" {
		id = rand.Text()
	}
	i := slices.IndexFunc(r.guests, func(g *guest) bool { return g.id == id })
	if i < 0 {
		if len(r.guests) >= limit {
			absent := slices.IndexFunc(r.guests, func(g *guest) bool { return g.online == 0 })
			r.guests = slices.Delete(r.guests, absent, absent+1)
		}
		i = len(r.guests)
		r.guests = append(r.guests, &guest{id: id})
	}
	g := r.guests[i]
	g.name = cleanName(name)
	g.online++
	return g
}

// sendGuests tells the host, if connected, who has joined.
func (r *room) sendGuests() {
	if r.host == nil {
		return
	}
	list := make([]guestInfo, len(r.guests))
	for i, g := range r.guests {
		list[i] = guestInfo{Name: g.name, Online: g.online > 0}
	}
	r.host.send(reply{Type: playerList, Players: list})
}

// sendGuestsSoon calls sendGuests after a short wait for more changes.
func (h *Hub) sendGuestsSoon(r *room) {
	if r.guestsTimer != nil {
		return
	}
	r.guestsTimer = time.AfterFunc(guestsDelay, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		r.guestsTimer = nil
		if h.rooms[r.id] == r {
			r.sendGuests()
		}
	})
}
