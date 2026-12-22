package main

import (
	"fmt"
	"strings"
)

// Mark is the content of a cell: X, O or Empty.
type Mark byte

const (
	Empty Mark = ' '
	X     Mark = 'X'
	O     Mark = 'O'
)

// Opponent returns the other player's mark.
func (m Mark) Opponent() Mark {
	if m == X {
		return O
	}
	return X
}

// Board holds the nine cells in row-major order.
type Board [9]Mark

var lines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // rows
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // columns
	{0, 4, 8}, {2, 4, 6}, // diagonals
}

func NewBoard() Board {
	var b Board
	for i := range b {
		b[i] = Empty
	}
	return b
}

// Winner returns the mark with three in a row, or Empty if there is none.
func (b Board) Winner() Mark {
	for _, l := range lines {
		if b[l[0]] != Empty && b[l[0]] == b[l[1]] && b[l[1]] == b[l[2]] {
			return b[l[0]]
		}
	}
	return Empty
}

// Moves returns the indexes of all empty cells.
func (b Board) Moves() []int {
	var moves []int
	for i, m := range b {
		if m == Empty {
			moves = append(moves, i)
		}
	}
	return moves
}

// String draws the board, showing the cell number (1-9) in empty cells.
func (b Board) String() string {
	var sb strings.Builder
	for i, m := range b {
		if m == Empty {
			m = Mark('1' + i)
		}
		fmt.Fprintf(&sb, " %c ", m)
		switch {
		case i%3 != 2:
			sb.WriteByte('|')
		case i != 8:
			sb.WriteString("\n---+---+---\n")
		}
	}
	return sb.String()
}
