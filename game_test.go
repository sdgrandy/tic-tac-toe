package main

import "testing"

func parse(s string) Board {
	var b Board
	for i := range b {
		b[i] = Mark(s[i])
	}
	return b
}

func TestWinner(t *testing.T) {
	for _, l := range lines {
		b := NewBoard()
		for _, i := range l {
			b[i] = O
		}
		if got := b.Winner(); got != O {
			t.Errorf("line %v: got %q, want O", l, got)
		}
	}
	for _, s := range []string{"         ", "XOXXOOOXX"} {
		if got := parse(s).Winner(); got != Empty {
			t.Errorf("%q: got winner %q, want none", s, got)
		}
	}
}

func TestBestMove(t *testing.T) {
	tests := []struct {
		name, board string
		want        int
	}{
		{"wins now rather than blocking", "XX OO    ", 2},
		{"blocks", "XX  O    ", 2},
	}
	for _, tt := range tests {
		player := X
		if tt.name == "blocks" {
			player = O
		}
		if got := BestMove(parse(tt.board), player); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// The computer must never lose, whatever the opponent plays.
func TestComputerNeverLoses(t *testing.T) {
	var explore func(b Board, turn, computer Mark)
	explore = func(b Board, turn, computer Mark) {
		if w := b.Winner(); w != Empty {
			if w != computer {
				t.Fatalf("computer (%c) lost:\n%v", computer, b)
			}
			return
		}
		moves := b.Moves()
		if len(moves) == 0 {
			return
		}
		if turn == computer {
			moves = []int{BestMove(b, turn)}
		}
		for _, m := range moves {
			next := b
			next[m] = turn
			explore(next, turn.Opponent(), computer)
		}
	}
	explore(NewBoard(), X, X)
	explore(NewBoard(), X, O)
}
