package main

import (
	"fmt"
	"os"

	"dndwiz/character"
	"dndwiz/dice"
	"dndwiz/dndapi"
	"dndwiz/pdfexport"
	"dndwiz/timestamp"
	root "dndwiz/tui"
)

func main() {
	c := character.NewCharacter()
	cfg := root.Config{
		Character: &c,
		// Rolls come from dice-roller-micro, with local dice as the backup.
		Roller: dice.NewDefault(os.Getenv("DNDWIZ_DICE_ADDR")),
		// Export PDF goes through pdf-out; there's no local backup.
		Exporter:  pdfexport.New(os.Getenv("DNDWIZ_PDF_ADDR")),
		ExportDir: os.Getenv("DNDWIZ_EXPORT_DIR"),
		// Rules text from dnd-api, fetched in the background; screens fall
		// back to the local model until it arrives.
		Library: dndapi.New(os.Getenv("DNDWIZ_API_ADDR")),
		// Dates on exported PDFs come from timestamp-micro, with the local
		// clock as the backup.
		Clock: timestamp.New(os.Getenv("DNDWIZ_TIME_ADDR")),
	}

	p := root.NewProgram(&cfg)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
