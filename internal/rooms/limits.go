package rooms

import "time"

// Limits protect the server from abuse and bound the memory it uses.
type Limits struct {
	Connections      int
	ConnectionsPerIP int
	Rooms            int
	RoomsPerIP       int
	PlayersPerRoom   int

	// MessageBytes is the size of the longest accepted message.
	MessageBytes int64
	// MessagesPerSecond is how many messages a connection may send.
	MessagesPerSecond int

	// FailedJoins is how many wrong room codes a connection may send.
	FailedJoins int
	// FailedJoinsPerIP is how many of them an address may send per minute.
	FailedJoinsPerIP int

	// HostGrace is how long a room waits for its host to come back.
	HostGrace time.Duration
}

// DefaultLimits are generous for a group of friends or a bingo hall.
var DefaultLimits = Limits{
	Connections:       2000,
	ConnectionsPerIP:  100,
	Rooms:             500,
	RoomsPerIP:        10,
	PlayersPerRoom:    200,
	MessageBytes:      4096,
	MessagesPerSecond: 20,
	FailedJoins:       5,
	FailedJoinsPerIP:  30,
	HostGrace:         10 * time.Minute,
}

const failedJoinWindow = time.Minute

// Seconds between automatic draws. A shorter time would not let players hear
// the number and look for it. They must match autoSeconds in index.html.
const (
	minAutoSeconds = 3
	maxAutoSeconds = 120
)

// failedJoins counts the wrong codes sent from each address in a time window.
type failedJoins map[string]*failedJoinCount

type failedJoinCount struct {
	count   int
	resetAt time.Time
}

func (f failedJoins) recent(ip string) int {
	if entry := f[ip]; entry != nil && time.Now().Before(entry.resetAt) {
		return entry.count
	}
	return 0
}

func (f failedJoins) add(ip string) {
	now := time.Now()
	if entry := f[ip]; entry != nil && now.Before(entry.resetAt) {
		entry.count++
		return
	}
	for key, entry := range f {
		if !now.Before(entry.resetAt) {
			delete(f, key)
		}
	}
	f[ip] = &failedJoinCount{count: 1, resetAt: now.Add(failedJoinWindow)}
}
