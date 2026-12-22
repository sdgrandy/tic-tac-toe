package main

import "math/rand/v2"

// BestMove returns an optimal move for the given player, picking randomly
// among equally good ones. The board must have at least one empty cell.
func BestMove(b Board, player Mark) int {
	var best []int
	bestScore := -100
	for _, m := range b.Moves() {
		next := b
		next[m] = player
		score := -negamax(next, player.Opponent())
		if score > bestScore {
			bestScore, best = score, nil
		}
		if score == bestScore {
			best = append(best, m)
		}
	}
	return best[rand.IntN(len(best))]
}

// negamax scores the position for the player to move: positive is a win,
// negative a loss, 0 a draw. Quicker wins and slower losses score higher.
func negamax(b Board, player Mark) int {
	moves := b.Moves()
	if b.Winner() != Empty { // the opponent just completed a line
		return -(1 + len(moves))
	}
	if len(moves) == 0 {
		return 0
	}
	best := -100
	for _, m := range moves {
		next := b
		next[m] = player
		best = max(best, -negamax(next, player.Opponent()))
	}
	return best
}
