// Command illusgen writes the Backbar pack's illustrations, one SVG file for
// each drawing in package illus, to brands/backbar/illustrations. Run it
// from the module's root after changing a drawing:
//
//	go run ./cmd/illusgen
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/backbar-dev/label/illus"
)

func main() {
	dir := filepath.Join("brands", "backbar", "illustrations")
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}
	for _, d := range illus.All() {
		if err := os.WriteFile(filepath.Join(dir, d.Name+".svg"), d.SVG, 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Printf("%d illustrations written to %s.\n", len(illus.All()), dir)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
