package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/appbrand"
)

// An app owns its configuration, artwork and pack copy. Label supplies
// the stylesheet, local type and licences. Only fonts/pack is reserved
// for generated files that disappear when the selection changes.
func generateApp(dir string, legacy bool) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	gen := appbrand.Generate
	if legacy {
		gen = appbrand.GenerateLegacySignals
	}
	out, err := gen(root.FS())
	if err != nil {
		return err
	}
	// Keep the original filenames in the app, including for preloads.
	for file, src := range map[string]string{
		"atkinson-hyperlegible-next.woff2":   "AtkinsonHyperlegibleNext-Variable.woff2",
		"unbounded.woff2":                    "Unbounded-Variable.woff2",
		"OFL-atkinson-hyperlegible-next.txt": "OFL-atkinson-hyperlegible-next.txt",
		"OFL-unbounded.txt":                  "OFL-unbounded.txt",
	} {
		b, err := fs.ReadFile(brands.Files(), "brands/fonts/"+src)
		if err != nil {
			return err
		}
		out.Files["fonts/"+file] = b
	}
	// Check every destination before writing. A symlink can lead back
	// into the app's source files even inside this root.
	files := slices.Sorted(maps.Keys(out.Files))
	for _, p := range append([]string{"fonts", "fonts/pack", "brand.css"}, files...) {
		info, err := root.Lstat(filepath.FromSlash(p))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		dir := p == "fonts" || p == "fonts/pack"
		if dir != info.IsDir() || (!dir && !info.Mode().IsRegular()) {
			return fmt.Errorf("unexpected app brand destination: %s", p)
		}
	}
	obsolete, err := prepareAppFonts(root, files)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := writeAppFile(root, f, out.Files[f]); err != nil {
			return err
		}
	}
	if err := writeAppFile(root, "brand.css", out.CSS); err != nil {
		return err
	}
	for _, f := range obsolete {
		if err := root.Remove(filepath.FromSlash(f)); err != nil {
			return err
		}
	}
	for _, n := range out.Notes {
		fmt.Fprintln(os.Stderr, "brand.css: "+n)
	}
	return nil
}

// prepareAppFonts reconciles existing spellings and returns only the old
// pack assets that can be removed once the new stylesheet is in place.
func prepareAppFonts(root *os.Root, files []string) ([]string, error) {
	old, err := fs.ReadDir(root.FS(), "fonts/pack")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	existing := map[string]bool{}
	for _, entry := range old {
		name := entry.Name()
		key := "fonts/pack/" + name
		if !entry.Type().IsRegular() || !fontAsset(name) {
			return nil, fmt.Errorf("unexpected file in the generated font directory: %s", key)
		}
		existing[key] = true
	}
	// A case-only change can name the same file. Rename it before
	// writing, so later cleanup cannot unlink the new face. Use the
	// directory's actual spellings even if both names resolve.
	var obsolete []string
	for _, entry := range old {
		name := "fonts/pack/" + entry.Name()
		if slices.Contains(files, name) {
			continue
		}
		i := slices.IndexFunc(files, func(dst string) bool { return !existing[dst] && strings.EqualFold(name, dst) })
		if i < 0 {
			obsolete = append(obsolete, name)
			continue
		}
		dst := files[i]
		if err := root.Rename(filepath.FromSlash(name), filepath.FromSlash(dst)); err != nil {
			return nil, err
		}
		existing[dst] = true
	}
	return obsolete, nil
}

func writeAppFile(root *os.Root, file string, b []byte) error {
	file = filepath.FromSlash(file)
	prev, err := root.ReadFile(file)
	if err == nil && bytes.Equal(b, prev) {
		return nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := root.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	// Replace this name only. Truncating in place would also change
	// other hard links to the old contents.
	next := file + ".packgen-tmp"
	f, err := root.OpenFile(next, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = root.Rename(next, file)
	}
	if err != nil {
		root.Remove(next)
	}
	return err
}

func fontAsset(name string) bool {
	return strings.HasSuffix(name, ".woff2") ||
		(strings.HasSuffix(name, ".txt") && (strings.HasPrefix(name, "OFL-") || strings.HasPrefix(name, "LICENSE-")))
}
