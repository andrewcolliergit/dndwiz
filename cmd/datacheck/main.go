// Command datacheck compares dndwiz's local rules data with the D&D API and
// prints every difference. It needs dnd-api running with the 2024 rules:
//
//	cd ../dnd-api && ZMQ_BIND='tcp://*:5557' DND_API_VERSION=2024 python3 dnd_service.py
//	go run ./cmd/datacheck
//
// Differences marked as expected are printed but don't fail the check. It
// exits with status 1 for unexpected differences, 2 if the API can't be
// reached.
package main

import (
	"fmt"
	"os"

	"dndwiz/datacheck"
	"dndwiz/dndapi"
)

func main() {
	addr := os.Getenv("DNDWIZ_API_ADDR")
	if addr == "" {
		addr = dndapi.DefaultAddr
	}
	fmt.Fprintf(os.Stderr, "Comparing local data with the D&D API at %s (the first run can take a minute)...\n", addr)

	mismatches, err := datacheck.Check(dndapi.New(addr))
	for _, m := range mismatches {
		fmt.Println(m)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	bad := datacheck.Unexpected(mismatches)
	fmt.Printf("\n%d differences: %d unexpected, %d expected.\n", len(mismatches), len(bad), len(mismatches)-len(bad))
	if len(bad) > 0 {
		os.Exit(1)
	}
	fmt.Println("Local data matches the D&D API, apart from the expected differences.")
}
