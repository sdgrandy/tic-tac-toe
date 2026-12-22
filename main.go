// Command tictactoe is a terminal tic-tac-toe game for one or two players.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// game reads player input; its methods return ok=false when the player quits
// or the input ends.
type game struct {
	in *bufio.Scanner
}

// ask prompts until the answer is one of the valid options.
func (g *game) ask(prompt string, valid ...string) (answer string, ok bool) {
	for {
		fmt.Print(prompt)
		if !g.in.Scan() {
			fmt.Println()
			return "", false
		}
		answer = strings.ToLower(strings.TrimSpace(g.in.Text()))
		if answer == "q" {
			return "", false
		}
		for _, v := range valid {
			if answer == v {
				return answer, true
			}
		}
		fmt.Printf("Please enter one of: %s (or q to quit)\n", strings.Join(valid, ", "))
	}
}

// play runs one round. The computer plays the given mark; Empty means two humans.
func (g *game) play(computer Mark) (winner Mark, ok bool) {
	b := NewBoard()
	for turn := X; ; turn = turn.Opponent() {
		var move int
		if turn == computer {
			move = BestMove(b, turn)
			fmt.Printf("\nComputer (%c) plays %d\n", turn, move+1)
		} else {
			fmt.Printf("\n%v\n\n", b)
			var free []string
			for _, m := range b.Moves() {
				free = append(free, fmt.Sprint(m+1))
			}
			answer, ok := g.ask(fmt.Sprintf("Player %c, your move: ", turn), free...)
			if !ok {
				return Empty, false
			}
			move = int(answer[0] - '1')
		}
		b[move] = turn

		winner = b.Winner()
		if winner != Empty || len(b.Moves()) == 0 {
			fmt.Printf("\n%v\n\n", b)
			return winner, true
		}
	}
}

func (g *game) run() {
	fmt.Println("=== Tic-Tac-Toe === (q quits at any time)")
	mode, ok := g.ask("Players, 1 (vs computer) or 2? ", "1", "2")
	if !ok {
		return
	}
	computer := Empty
	if mode == "1" {
		side, ok := g.ask("Play as x (goes first) or o? ", "x", "o")
		if !ok {
			return
		}
		computer = O
		if side == "o" {
			computer = X
		}
	}

	score := map[Mark]int{}
	for {
		winner, ok := g.play(computer)
		if !ok {
			return
		}
		switch winner {
		case Empty:
			fmt.Println("It's a draw!")
		case computer:
			fmt.Println("Computer wins!")
		default:
			fmt.Printf("Player %c wins!\n", winner)
		}
		score[winner]++
		fmt.Printf("Score: X %d, O %d, draws %d\n", score[X], score[O], score[Empty])

		if again, ok := g.ask("Play again (y/n)? ", "y", "n"); !ok || again == "n" {
			return
		}
	}
}

func main() {
	g := &game{in: bufio.NewScanner(os.Stdin)}
	g.run()
	fmt.Println("Thanks for playing!")
}
