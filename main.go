package main

import (
	"fmt"
	"os"

	"dndwiz/character"
	"dndwiz/dice"
	root "dndwiz/tui"
)

func main() {
	c := character.NewCharacter()
	cfg := root.Config{
		Character: &c,
		// Rolls come from dice-roller-micro, with local dice as the backup.
		Roller: dice.NewDefault(os.Getenv("DNDWIZ_DICE_ADDR")),
	}

	p := root.NewProgram(&cfg)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
