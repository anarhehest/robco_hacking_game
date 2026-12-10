package hacking

import (
	"fmt"
	"math/rand"
	"strings"
)

type Game struct {
	wordList    []string
	secretWord  string
	attempts    int
	maxAttempts int
	isOver      bool
	won         bool
}

func NewGame(wordList []string, maxAttempts int) *Game {
	secret := wordList[rand.Intn(len(wordList))]
	return &Game{
		wordList:    wordList,
		secretWord:  strings.ToUpper(secret),
		attempts:    maxAttempts,
		maxAttempts: maxAttempts,
	}
}

func (g *Game) Guess(input string) (likeness int, won bool, lost bool) {
	if g.isOver {
		return 0, g.won, true
	}

	input = strings.ToUpper(input)
	likeness = 0
	for i := 0; i < len(g.secretWord) && i < len(input); i++ {
		if g.secretWord[i] == input[i] {
			likeness++
		}
	}

	g.attempts--

	if likeness == len(g.secretWord) {
		g.won = true
		g.isOver = true
		return likeness, true, false
	}

	if g.attempts <= 0 {
		g.isOver = true
		return likeness, false, true
	}

	return likeness, false, false
}

func (g *Game) AttemptsLeft() int {
	return g.attempts
}

func (g *Game) IsOver() bool {
	return g.isOver
}

func (g *Game) GenerateTerminalOutput() string {
	const rows = 17
	const cols = 12
	const startAddress = 0xF964

	const rightStartAddr = startAddress + rows*cols

	symbols := "!@#$%^&*()_+-=[]{}|;':\",./<>?"

	totalSize := rows * cols * 2
	grid := make([]byte, totalSize)
	used := make([]bool, totalSize)

	for i := range grid {
		grid[i] = symbols[rand.Intn(len(symbols))]
	}

	for _, word := range g.wordList {
		wordLen := len(word)
		placed := false
		retries := 0

		for !placed && retries < 1000 {
			retries++

			row := rand.Intn(rows)
			col := rand.Intn(2)

			maxStart := cols - wordLen
			start := rand.Intn(maxStart + 1)

			baseIndex := row*cols*2 + col*cols + start

			overlap := false
			for i := 0; i < wordLen; i++ {
				if used[baseIndex+i] {
					overlap = true
					break
				}
			}

			if !overlap {
				for i := 0; i < wordLen; i++ {
					grid[baseIndex+i] = word[i]
					used[baseIndex+i] = true
				}
				placed = true
			}
		}
	}

	var sb strings.Builder

	for i := 0; i < rows; i++ {
		leftAddr := startAddress + i*cols
		rightAddr := rightStartAddr + i*cols

		leftRowStart := i * cols * 2
		rightRowStart := leftRowStart + cols

		leftStr := string(grid[leftRowStart : leftRowStart+cols])
		rightStr := string(grid[rightRowStart : rightRowStart+cols])

		sb.WriteString(fmt.Sprintf("0x%04X: %s  0x%04X: %s\n", leftAddr, leftStr, rightAddr, rightStr))
	}

	return sb.String()
}
