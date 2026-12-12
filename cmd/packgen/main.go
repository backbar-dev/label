// Command packgen writes the brand.css of every version 2 pack in a pack
// module from its brand.yaml, with every colour derived in light and in
// dark. Run it from the module's root after changing a brand.yaml:
//
//	go run github.com/backbar-dev/label/cmd/packgen .
//
// A version 1 pack (no contract: 2 in brand.yaml) is left exactly as it
// is. A pack's own @font-face rules, which sit before the opening comment
// of brand.css, are kept.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/tokens"
)

func main() {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	names := contract.V2Packs(os.DirFS(dir))
	if len(names) == 0 {
		fmt.Println("No version 2 pack here; nothing was written.")
		return
	}
	for _, n := range names {
		p := filepath.Join(dir, "brands", n)
		b, err := os.ReadFile(filepath.Join(p, "brand.yaml"))
		if err != nil {
			fail(err)
		}
		v, err := brands.ParseV2(b)
		if err != nil {
			fail(fmt.Errorf("brands/%s/brand.yaml: %w", n, err))
		}
		keep := ""
		if old, err := os.ReadFile(filepath.Join(p, "brand.css")); err == nil {
			if i := strings.Index(string(old), "/*"); i > 0 {
				keep = string(old[:i])
			}
		}
		if err := os.WriteFile(filepath.Join(p, "brand.css"), append([]byte(keep), contract.SiteCSS(v)...), 0o644); err != nil {
			fail(err)
		}
		fmt.Printf("brands/%s/brand.css written.\n", n)
		if r := contract.DriftReport(v); r != "" {
			fmt.Printf("Drift from the targets in brands/%s/brand.yaml (OKLab distance x100; over %.0f is reported; nothing here fails):\n%s", n, tokens.DriftThreshold, r)
		}
	}
	problems := contract.Module(os.DirFS(dir))
	if isKit(dir) {
		problems = nil // the kit's own packs are checked by its tests
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}

func isKit(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	return err == nil && strings.Contains(string(b), "module github.com/backbar-dev/label\n")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
