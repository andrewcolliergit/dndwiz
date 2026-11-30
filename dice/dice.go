// Package dice/dice.go
package dice

import (
	"math/rand/v2"
	"strconv"
)

type Die int

const (
	D6 Die = iota
	D8
	D10
	D12
	D20
)

var sides = [...]int{D6: 6, D8: 8, D10: 10, D12: 12, D20: 20}

// Sides returns the number of faces on the die, or 0 for an invalid die.
func (d Die) Sides() int {
	if d < 0 || int(d) >= len(sides) {
		return 0
	}
	return sides[d]
}

func (d Die) String() string {
	if d.Sides() == 0 {
		return "Invalid"
	}
	return "D" + strconv.Itoa(d.Sides())
}

// Roll returns a single roll of the die, or 0 for an invalid die.
func (d Die) Roll() int {
	if d.Sides() == 0 {
		return 0
	}
	return Roll(d.Sides())
}

// Roll returns a single die roll between 1 and sides, inclusive.
func Roll(sides int) int {
	return rand.IntN(sides) + 1
}

// RollAbilityScore rolls 4d6, drops the lowest die, and returns
// all four dice plus the final score.
func RollAbilityScore() (dice [4]int, score int) {
	lowest := 7
	for i := range dice {
		dice[i] = D6.Roll()
		score += dice[i]
		if dice[i] < lowest {
			lowest = dice[i]
		}
	}
	return dice, score - lowest
}

func RollAllAbilityScores() [6]int {
	var scores [6]int

	for i := range 6 {
		_, roll := RollAbilityScore()
		scores[i] = roll
	}
	return scores
}
