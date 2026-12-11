package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"robco/internal/hacking"
)

func main() {
	wordList := []string{
		"TERMS", "SPIES", "JOINT", "TRIES", "TRICK",
		"THIRD", "FRIES", "TANKS", "THICK", "TRIBE",
	}

	maxAttempts := 4

	game := hacking.NewGame(wordList, maxAttempts)

	fmt.Println("ROBCO INDUSTRIES (TM) TERMLINK PROTOCOL")
	fmt.Println("!!! WARNING: LOCKOUT IMMINENT !!!")
	fmt.Println()

	fmt.Print(game.GenerateTerminalOutput())
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for !game.IsOver() {
		fmt.Printf("> ")

		if !scanner.Scan() {
			break
		}

		guess := strings.TrimSpace(scanner.Text())
		if guess == "" {
			continue
		}

		likeness, won, lost := game.Guess(guess)

		if won {
			fmt.Println("> Exact match!")
			fmt.Println("> Please wait while system is accessed.")
			fmt.Println("\n*** ACCESS GRANTED ***")
			break
		} else if lost {
			fmt.Printf("> Entry denied.")
			fmt.Printf("\n> %d/%d correct.", likeness, len(guess))
			fmt.Println("\n!!! WARNING: LOCKOUT IMMINENT !!!")
			fmt.Println("*** TERMINAL LOCKED ***")
			break
		} else {
			fmt.Printf("> Entry denied.")
			fmt.Printf("\n> %d/%d correct.", likeness, len(guess))
			fmt.Printf("\n> %d ATTEMPTS LEFT: %s\n\n", game.AttemptsLeft(), strings.Repeat("█ ", game.AttemptsLeft()))
		}
	}
}
