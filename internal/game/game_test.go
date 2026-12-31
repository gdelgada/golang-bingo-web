package game

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestNewValidatesItsArguments(t *testing.T) {
	tests := []struct {
		balls int
		theme string
		valid bool
	}{
		{MinBalls, "default", true},
		{MaxBalls, "christmas", true},
		{90, "summer", true},
		{MinBalls - 1, "default", false},
		{MaxBalls + 1, "default", false},
		{-1, "default", false},
		{90, "", false},
		{90, "other", false},
	}
	for _, tt := range tests {
		if _, err := New(tt.balls, tt.theme); (err == nil) != tt.valid {
			t.Errorf("New(%d, %q) error = %v, want valid = %v", tt.balls, tt.theme, err, tt.valid)
		}
	}
}

func TestDrawCallsEveryBallOnce(t *testing.T) {
	g, err := New(MaxBalls, "default")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for range MaxBalls {
		if !g.State().IsGameActive {
			t.Fatal("game finished with balls left")
		}
		ball, err := g.Draw()
		if err != nil {
			t.Fatal(err)
		}
		if ball < 1 || ball > MaxBalls || seen[ball] {
			t.Fatalf("ball %d is out of range or repeated", ball)
		}
		seen[ball] = true

		state := g.State()
		if *state.LastBall != ball || !state.Drum[ball-1] {
			t.Fatalf("state does not show ball %d", ball)
		}
	}
	if g.State().IsGameActive {
		t.Error("game still active after calling every ball")
	}
	if _, err := g.Draw(); !errors.Is(err, ErrFinished) {
		t.Errorf("Draw() error = %v, want ErrFinished", err)
	}
}

func TestFinishNeedsAnEmptyDrum(t *testing.T) {
	g, _ := New(MinBalls, "default")
	for range MinBalls {
		if err := g.Finish(); !errors.Is(err, ErrBallsLeft) || g.State().IsFinished {
			t.Fatalf("Finish() error = %v with balls left, want ErrBallsLeft", err)
		}
		g.Draw()
	}
	if g.State().IsFinished {
		t.Error("the last ball finished the game")
	}
	for range 2 { // Repeating it does nothing
		if err := g.Finish(); err != nil || !g.State().IsFinished {
			t.Errorf("Finish() error = %v, finished = %v", err, g.State().IsFinished)
		}
	}
	g.Restart()
	if g.State().IsFinished {
		t.Error("the new game is already finished")
	}
}

func TestDrawIsUniform(t *testing.T) {
	const rounds = 20000
	counts := make([]int, MinBalls)
	for range rounds {
		g, _ := New(MinBalls, "default")
		ball, _ := g.Draw()
		counts[ball-1]++
	}
	// The expected count is 2000 with a deviation of 42: allow over 7 of them
	for i, count := range counts {
		if count < 1700 || count > 2300 {
			t.Errorf("ball %d drawn first %d times out of %d", i+1, count, rounds)
		}
	}
}

func TestStateIsASnapshot(t *testing.T) {
	g, _ := New(MinBalls, "summer")
	before := g.State()
	g.Draw()
	for _, called := range before.Drum {
		if called {
			t.Fatal("drawing modified an earlier state")
		}
	}

	got, _ := json.Marshal(before)
	want := `{"drum":[false,false,false,false,false,false,false,false,false,false],` +
		`"lastBall":null,"drumSize":10,"isGameActive":true,"isFinished":false,"theme":"summer"}`
	if string(got) != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}
