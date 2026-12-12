package contract_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/tokens"
)

// v2Module is the kit's Sailcloth pack, renamed acme, as a pack module of
// its own.
func v2Module(t *testing.T) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{
		"go.mod":    {Data: []byte("module example.org/site-brand\n")},
		"hugo.toml": {Data: []byte("[module]\n  [[module.mounts]]\n    source = \"brands\"\n    target = \"assets/brands\"\n")},
	}
	for _, f := range brands.Required {
		b, err := fs.ReadFile(brands.Files(), "brands/sailcloth/"+f)
		if err != nil {
			t.Fatal(err)
		}
		if f == "brand.yaml" {
			b = []byte(strings.Replace(string(b), "name: sailcloth", "name: acme", 1))
		}
		m["brands/acme/"+f] = &fstest.MapFile{Data: b}
	}
	return m
}

// regenerate rewrites brand.css from the module's brand.yaml, as packgen
// does, so that a case tests the rule it breaks and not the stale CSS.
func regenerate(t *testing.T, m fstest.MapFS) {
	t.Helper()
	v, err := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	if err != nil {
		return
	}
	m["brands/acme/brand.css"] = &fstest.MapFile{Data: contract.SiteCSS(v)}
}

func TestV2GoodModule(t *testing.T) {
	m := v2Module(t)
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	if got := contract.V2Packs(m); len(got) != 1 || got[0] != "acme" {
		t.Errorf("V2Packs is %v", got)
	}
}

// Each case breaks one version 2 rule, and the check must name it.
func TestV2EachRule(t *testing.T) {
	cases := []struct {
		name, old, new, want string
	}{
		{"unknown field", "\ndensity:", "\ncorners: 4\ndensity:", "field corners not found"},
		{"contract 3", "contract: 2", "contract: 3", "contract is 3"},
		{"pill control", "  control: 12", "  control: 24", "at most 12 px: nothing is rounded beyond a quarter of its height"},
		{"pill at compact", "density: default", "density: compact", "at most 10 px"},
		{"round tag", "  small: 4", "  small: 12", "Tags and chips can wrap"},
		{"round layer", "  layer: 18", "  layer: 22", "nothing is rounded beyond a quarter of its height"},
		{"corners do not nest", "  layer: 18", "  layer: 8", "so that corners nest"},
		{"body font not vetted", "body: Atkinson Hyperlegible Next", "body: Unbounded", "vetted faces"},
		{"heading not served", "heading: Source Sans 3", "heading: Comic Sans", "neither vps-site-brands nor this pack serves"},
		{"figures", `figures: ""`, `figures: "Courier"`, "type.figures"},
		{"body size", "body_size: 17", "body_size: 15", "from 16 to 19"},
		{"thin headings", "heading_weight: 600", "heading_weight: 300", "type.heading_weight"},
		{"texture", "texture: none", "texture: hatch", `texture is "hatch"`},
		{"material", "material: layers", "material: marble", `material is "marble"`},
		{"masthead", "navigation: top", "navigation: top\nmasthead: banner", `masthead is "banner"`},
		{"muted contrast too high", "light_ground: 0.975", "light_ground: 0.975\n  muted_contrast: 9", "colour.muted_contrast"},
		{"shapes on a member pack", "states: symbols", "states: shapes", "for operator packs"},
		{"neutral too coloured", "neutral_chroma: 0.018", "neutral_chroma: 0.05", "colour.neutral_chroma"},
		{"black dark ground", "light_ground: 0.975", "light_ground: 0.975\n  dark_ground: 0.1", "colour.dark_ground"},
		{"two accents", `accents: ["#2b7a9b", "#2f855a", "#b5302a"]`, `accents: ["#2b7a9b", "#2f855a"]`, "must hold three"},
		{"upper-case seed", `primary: "#1b3a6b"`, `primary: "#1B3A6B"`, "lower case"},
		{"unreadable highlight", `highlight: "#f2c230"`, `highlight: "#7d7d7d"`, "on-highlight"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := v2Module(t)
			edit(m, "brands/acme/brand.yaml", c.old, c.new)
			regenerate(t, m)
			var all []string
			for _, p := range contract.Module(m) {
				all = append(all, p.String())
			}
			if !strings.Contains(strings.Join(all, "\n"), c.want) {
				t.Errorf("want a problem naming %q, got:\n%s", c.want, strings.Join(all, "\n"))
			}
		})
	}
}

// A pack may hold its muted text above the floor, and may keep its band in
// apps; both are optional, and the pack still passes.
func TestV2MutedContrastAndMasthead(t *testing.T) {
	m := v2Module(t)
	edit(m, "brands/acme/brand.yaml", "light_ground: 0.975", "light_ground: 0.975\n  muted_contrast: 7")
	edit(m, "brands/acme/brand.yaml", "navigation: top", "navigation: top\nmasthead: band")
	regenerate(t, m)
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	v, err := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	if err != nil {
		t.Fatal(err)
	}
	if v.Masthead != "band" {
		t.Errorf("masthead is %q", v.Masthead)
	}
	th := tokens.Derive(contract.Seeds(v))
	for _, mode := range []tokens.Set{th.Light, th.Dark} {
		for _, bg := range []string{"ground", "surface", "surface-2", "primary-tint"} {
			if r := tokens.Ratio(mode.Get("muted"), mode.Get(bg)); r < 6.995 {
				t.Errorf("muted on %s is %.2f:1, below 7:1", bg, r)
			}
		}
	}
}

// A version 2 pack's brand.css is generated: a hand edit is refused.
func TestV2HandEditedCSS(t *testing.T) {
	m := v2Module(t)
	edit(m, "brands/acme/brand.css", "--brand-ground: #fbf6ef;", "--brand-ground: #fbf6ee;")
	got := contract.Module(m)
	if len(got) == 0 || !strings.Contains(got[0].String(), "differs from what brand.yaml generates") {
		t.Errorf("got %v", got)
	}
}

// A version 2 pack's brand.css still carries every name version 1 sets, so
// that a site template that reads version 1 keeps working.
func TestV2KeepsV1Names(t *testing.T) {
	b, _ := fs.ReadFile(brands.Files(), "brands/sailcloth/brand.css")
	for _, n := range append(append([]string{}, contract.ColourTokens...), contract.OtherTokens...) {
		if !strings.Contains(string(b), "--"+n+":") {
			t.Errorf("--%s is missing", n)
		}
	}
}

// A version 1 pack is read and checked exactly as before: no contract
// field, no derivation, and its own colours.
func TestV1Unchanged(t *testing.T) {
	m := goodModule(t)
	if got := contract.V2Packs(m); len(got) != 0 {
		t.Errorf("a version 1 pack was read as version 2: %v", got)
	}
	i, err := contract.ReadInfo(m["brands/acme/brand.yaml"].Data)
	if err != nil || i.Contract != 0 || i.HeadingFont != "Figtree" {
		t.Errorf("ReadInfo gave %+v, %v", i, err)
	}
}
