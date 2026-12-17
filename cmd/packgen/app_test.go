package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/appbrand"
)

func TestAppGeneration(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		dst := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	const palette = "palette: 2a9d8f-e9c46a-f4a261-e76f51-264653\n"
	write("brand.yaml", []byte(palette))
	write("logo.svg", []byte("app artwork"))
	if err := generateApp(dir, false); err != nil {
		t.Fatal(err)
	}
	old := read("brand.css")
	for _, f := range []string{"unbounded.woff2", "OFL-unbounded.txt", "atkinson-hyperlegible-next.woff2", "OFL-atkinson-hyperlegible-next.txt"} {
		if len(read("fonts/"+f)) == 0 {
			t.Errorf("missing %s", f)
		}
	}
	// Changing the reference before refreshing the copy must leave the
	// last working output intact.
	write("brand.yaml", []byte("pack:\n  name: chartroom\n  module: github.com/backbar-dev/label\n  version: v0.5.0\n"))
	if err := generateApp(dir, false); err == nil || !bytes.Equal(old, read("brand.css")) {
		t.Fatal("missing copy replaced the working stylesheet")
	}
	pack, err := fs.Sub(brands.Files(), "brands/chartroom")
	if err != nil {
		t.Fatal(err)
	}
	src := appbrand.Source{Sum: "h1:fixture", Pack: "chartroom", Module: appbrand.KitModule, Version: "v0.5.0", Files: map[string]string{}}
	if err := fs.WalkDir(pack, ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := fs.ReadFile(pack, name)
		if err != nil {
			return err
		}
		src.Files[name] = appbrand.SHA256(b)
		write("pack/"+name, b)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	write("pack/SOURCE", src.Bytes())
	if err := generateApp(dir, false); err != nil {
		t.Fatal(err)
	}
	next := read("brand.css")
	if bytes.Equal(old, next) || !strings.Contains(string(next), "IBM Plex Sans") {
		t.Fatal("pack choice had no effect")
	}
	if !bytes.HasPrefix(read("fonts/pack/IBMPlexSans-Variable.woff2"), []byte("wOF2")) {
		t.Fatal("missing local face")
	}
	// A former pack spelt the filename differently. On a
	// case-insensitive disk, removing that old name after writing
	// the new one would remove the current file too.
	const face = "IBMPlexSans-Variable.woff2"
	fonts := filepath.Join(dir, "fonts", "pack")
	lower := strings.ToLower(face)
	if err := os.Rename(filepath.Join(fonts, face), filepath.Join(fonts, lower)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := generateApp(dir, false); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(fonts)
		if err != nil {
			t.Fatal(err)
		}
		exact := false
		for _, e := range entries {
			if e.Name() == lower {
				t.Error("stale spelling remains")
			}
			if e.Name() == face {
				exact = true
			}
		}
		if !exact {
			t.Fatal("lost the renamed font")
		}
	}
	if string(read("logo.svg")) != "app artwork" {
		t.Fatal("app artwork changed")
	}
	if err := generateApp(dir, false); err != nil || !bytes.Equal(next, read("brand.css")) {
		t.Fatalf("unstable second generation: %v", err)
	}
	write("brand.yaml", []byte(palette))
	write("fonts/pack/notes.md", []byte("mine"))
	if err := generateApp(dir, false); err == nil || !bytes.Equal(next, read("brand.css")) || string(read("fonts/pack/notes.md")) != "mine" {
		t.Fatal("unexpected file was ignored or lost")
	}
	if err := os.Remove(filepath.Join(dir, "fonts/pack/notes.md")); err != nil {
		t.Fatal(err)
	}
	if err := generateApp(dir, false); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(old, read("brand.css")) {
		t.Error("palette did not come back")
	}
	if _, err := os.Stat(filepath.Join(dir, "fonts/pack/IBMPlexSans-Variable.woff2")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stale face: %v", err)
	}
}

// A linked output can point back into the app's own inputs, even when
// the path stays within the brand directory.
func TestAppLinkedOutput(t *testing.T) {
	for _, tc := range []struct{ link, target string }{
		{"brand.css", "brand.yaml"},
		{"fonts", "private"},
		{"fonts/pack", "../private"},
		{"fonts/unbounded.woff2", "../brand.yaml"},
	} {
		t.Run(tc.link, func(t *testing.T) {
			dir := t.TempDir()
			for _, sub := range []string{"private", filepath.Dir(tc.link)} {
				if err := os.MkdirAll(filepath.Join(dir, sub), 0755); err != nil {
					t.Fatal(err)
				}
			}
			const palette = "palette: 2a9d8f-e9c46a-f4a261-e76f51-264653\n"
			path := filepath.Join(dir, "brand.yaml")
			if err := os.WriteFile(path, []byte(palette), 0644); err != nil {
				t.Fatal(err)
			}
			sentinel := filepath.Join(dir, "private", "keep.woff2")
			if err := os.WriteFile(sentinel, []byte("mine"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.FromSlash(tc.target), filepath.Join(dir, tc.link)); err != nil {
				t.Skipf("cannot create a symlink: %v", err)
			}
			if err := generateApp(dir, false); err == nil {
				t.Error("accepted a linked output")
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != palette {
				t.Error("overwrote the app configuration")
			}
			if b, err := os.ReadFile(sentinel); err != nil || string(b) != "mine" {
				t.Error("lost an app file")
			}
			if _, err := os.Lstat(filepath.Join(dir, "fonts", "atkinson-hyperlegible-next.woff2")); !errors.Is(err, fs.ErrNotExist) {
				t.Error("wrote part of the output before checking destinations")
			}
		})
	}
}

// Projects can share a cached file via a hard link. Generating a new
// stylesheet for one app must leave the other copy intact.
func TestAppReplacesOwnFile(t *testing.T) {
	dir := t.TempDir()
	css := filepath.Join(dir, "brand.css")
	other := filepath.Join(dir, "previous.css")
	if err := os.WriteFile(filepath.Join(dir, "brand.yaml"), []byte("palette: 2a9d8f-e9c46a-f4a261-e76f51-264653\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("previous"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(other, css); err != nil {
		t.Skipf("cannot hard link: %v", err)
	}
	if err := generateApp(dir, false); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(other); err != nil || string(b) != "previous" {
		t.Error("changed a second copy")
	}
	if b, err := os.ReadFile(css); err != nil || string(b) == "previous" {
		t.Error("failed to replace the app's stylesheet")
	}
}
