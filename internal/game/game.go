// Package game implements the bingo drum: which balls exist, which have been
// called and how the next one is drawn.
package game

import (
	"crypto/rand"
	"errors"
	"math/big"
	"slices"
)

const (
	MinBalls = 10
	MaxBalls = 200
)

var (
	ErrInvalid   = errors.New("game: invalid number of balls or theme")
	ErrFinished  = errors.New("game: all balls have been called")
	ErrBallsLeft = errors.New("game: there are balls left")
)

var themes = []string{"default", "christmas", "summer"}

// State is a snapshot of a game, in the format the browser expects.
type State struct {
	// Drum tells whether each ball has been called; ball n is at index n-1.
	Drum     []bool `json:"drum"`
	LastBall *int   `json:"lastBall"`
	DrumSize int    `json:"drumSize"`
	// IsGameActive tells whether there are balls left.
	IsGameActive bool `json:"isGameActive"`
	// IsFinished tells whether the host has ended the game, which leaves
	// time to check the cards after the last ball.
	IsFinished bool   `json:"isFinished"`
	Theme      string `json:"theme"`
}

// Game is a bingo drum. It is not safe for concurrent use.
type Game struct {
	drum      []bool
	remaining int
	lastBall  int // 0 until the first draw
	finished  bool
	theme     string
}

// New returns a game with all its balls still in the drum.
func New(balls int, theme string) (*Game, error) {
	if balls < MinBalls || balls > MaxBalls || !slices.Contains(themes, theme) {
		return nil, ErrInvalid
	}
	return &Game{drum: make([]bool, balls), remaining: balls, theme: theme}, nil
}

// Restart puts all the balls back in the drum.
func (g *Game) Restart() {
	clear(g.drum)
	g.remaining = len(g.drum)
	g.lastBall = 0
	g.finished = false
}

// Finish ends a game whose balls have all been called.
func (g *Game) Finish() error {
	if g.remaining > 0 {
		return ErrBallsLeft
	}
	g.finished = true
	return nil
}

// Draw calls a random ball among the remaining ones.
func (g *Game) Draw() (int, error) {
	if g.remaining == 0 {
		return 0, ErrFinished
	}
	// A cryptographic source, so draws cannot be predicted from earlier ones
	n, err := rand.Int(rand.Reader, big.NewInt(int64(g.remaining)))
	if err != nil {
		return 0, err
	}

	skip := int(n.Int64())
	for i, called := range g.drum {
		if called {
			continue
		}
		if skip == 0 {
			g.drum[i] = true
			g.remaining--
			g.lastBall = i + 1
			break
		}
		skip--
	}
	return g.lastBall, nil
}

// State returns a snapshot that later draws do not modify.
func (g *Game) State() State {
	state := State{
		Drum:         slices.Clone(g.drum),
		DrumSize:     len(g.drum),
		IsGameActive: g.remaining > 0,
		IsFinished:   g.finished,
		Theme:        g.theme,
	}
	if g.lastBall != 0 {
		state.LastBall = new(g.lastBall)
	}
	return state
}
