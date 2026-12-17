package appbrand

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// Record the two live renderers separately. Gas 4bcd986 and Monitor 4f70d2b
// wrote these digests from Label aed0f4e with the same fixture reference.
// Each digest includes every file name, font, licence and artwork byte.
func TestAppOutput(t *testing.T) {
	for _, c := range []struct {
		name   string
		legacy bool
		want   string
	}{
		{"chartroom", false, "bd2bf55d3ceab24f77daf9cd5100eb997325ed8dbfb22b073757935d909eaf96"},
		{"helm", true, "da3ccc8e5eaab4f73e4916238f8c2b7913f8cc5407ab61ac131e25f815355747"},
	} {
		t.Run(c.name, func(t *testing.T) {
			raw := packYAML(c.name)
			ref := PackRef{c.name, KitModule, "v0.2.0"}
			local := stamped(t, kitPack(t, c.name), ref)
			i, err := Load(appFiles(raw, local))
			if err != nil {
				t.Fatal(err)
			}
			gen := Generate
			if c.legacy {
				gen = GenerateLegacySignals
			}
			got, err := gen(appFiles(raw, local))
			if err != nil {
				t.Fatal(err)
			}
			if i.HeadingFont() == "" || len(got.Files[i.HeadingFont()]) == 0 {
				t.Errorf("missing heading font %q", i.HeadingFont())
			}
			if !c.legacy && (i.BodyFont() == "" || len(got.Files[i.BodyFont()]) == 0) {
				t.Errorf("missing body font %q", i.BodyFont())
			}
			h := sha256.New()
			fmt.Fprintf(h, "css=%s\n", SHA256(got.CSS))
			for _, f := range slices.Sorted(maps.Keys(got.Files)) {
				fmt.Fprintf(h, "%s=%s\n", f, SHA256(got.Files[f]))
			}
			if sum := fmt.Sprintf("%x", h.Sum(nil)); sum != c.want {
				t.Fatalf("generated files changed: %s, want %s", sum, c.want)
			}
			off, err := gen(appFiles(append(raw, []byte("dark_mode: false\n")...), local))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(got.CSS), "prefers-color-scheme") || strings.Contains(string(off.CSS), "prefers-color-scheme") {
				t.Error("dark mode did not follow the app setting")
			}
		})
	}
}

// A copied pack must pass the same checks in the server and generator.
// A failed load never changes which pack another app uses.
func TestAppInputs(t *testing.T) {
	raw := packYAML("chartroom")
	ref := PackRef{"chartroom", KitModule, "v0.2.0"}
	pack := stamped(t, kitPack(t, ref.Name), ref)
	loaded, err := Load(appFiles(raw, pack))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(appFiles(raw, nil)); err == nil {
		t.Fatal("accepted a missing copy")
	}
	if _, err := Generate(appFiles(raw, nil)); err == nil {
		t.Fatal("generated without a copy")
	}
	other, err := Load(appFiles([]byte("organisation: Other\npalette: 2a9d8f-e9c46a-f4a261-e76f51-264653\n"), nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := other.PackV2(); ok || other.HeadingFont() != "fonts/unbounded.woff2" || other.BodyFont() != "" {
		t.Fatal("unexpected pack for a standalone palette")
	}
	if v, ok := loaded.PackV2(); !ok || v.Name != ref.Name {
		t.Fatal("lost the first pack")
	}
	pack["brand.css"].Data = []byte("edited")
	if _, err := Load(appFiles(raw, pack)); err == nil || !strings.Contains(err.Error(), "brand.css differs") {
		t.Fatalf("load after edit: %v", err)
	}
	if _, err := Generate(appFiles(raw, pack)); err == nil || !strings.Contains(err.Error(), "brand.css differs") {
		t.Fatalf("generate after edit: %v", err)
	}
	// A checksum alone cannot make a hand edit a valid generated sheet.
	updated := stamped(t, pack, ref)
	if _, err := Generate(appFiles(raw, updated)); err == nil {
		t.Fatal("accepted a re-stamped hand edit")
	}
}
