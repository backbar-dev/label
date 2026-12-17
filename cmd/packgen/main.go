// Command packgen writes the brand.css of every version 2 pack in a pack
// module from its brand.yaml, with every colour derived in light and in
// dark. Run it from the module's root after changing a brand.yaml:
//
//	go run github.com/backbar-dev/label/cmd/packgen .
//
// A version 1 pack (no contract: 2 in brand.yaml) is left exactly as it
// is. A pack that holds illustrations/palette.yaml also gets
// illustrations/palette.css, the colours of its scenes by day and by night. A pack's own @font-face rules, which sit before the opening comment
// of brand.css, are kept.
//
// With -app, use the app's local brand.yaml and pack copy instead:
//
//	go run github.com/backbar-dev/label/cmd/packgen -app ./brand
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/tokens"
)

func main() {
	app := flag.Bool("app", false, "generate an app's brand directory")
	legacy := flag.Bool("legacy-signals", false, "preserve the older dashboard style with -app")
	flag.Parse()
	if flag.NArg() > 1 || (*legacy && !*app) || (*app && flag.NArg() != 1) {
		fail(fmt.Errorf("usage: packgen [module-directory] or packgen -app [-legacy-signals] brand-directory"))
	}
	if *app {
		if err := generateApp(flag.Arg(0), *legacy); err != nil {
			fail(err)
		}
		return
	}
	dir := "."
	if flag.NArg() == 1 {
		dir = flag.Arg(0)
	}
	names := contract.V2Packs(os.DirFS(dir))
	scenes := scenePacks(dir)
	if len(names) == 0 && len(scenes) == 0 {
		fmt.Println("No version 2 pack and no scene palette here; nothing was written.")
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
	for _, n := range scenes {
		dst := filepath.Join(dir, "brands", n, "illustrations")
		b, err := os.ReadFile(filepath.Join(dst, "palette.yaml"))
		if err != nil {
			fail(err)
		}
		pal, err := brands.ParseScenePalette(b)
		if err != nil {
			fail(fmt.Errorf("brands/%s/illustrations/palette.yaml: %w", n, err))
		}
		if err := os.WriteFile(filepath.Join(dst, "palette.css"), pal.CSS(), 0o644); err != nil {
			fail(err)
		}
		fmt.Printf("brands/%s/illustrations/palette.css written.\n", n)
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

// scenePacks lists the packs that hold a scene palette, a version 1 pack or a
// version 2 pack alike.
func scenePacks(dir string) []string {
	entries, _ := os.ReadDir(filepath.Join(dir, "brands"))
	var out []string
	for _, e := range entries {
		if _, err := os.Stat(filepath.Join(dir, "brands", e.Name(), "illustrations", "palette.yaml")); err == nil {
			out = append(out, e.Name())
		}
	}
	return out
}

func isKit(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	return err == nil && strings.Contains(string(b), "module github.com/backbar-dev/label\n")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
