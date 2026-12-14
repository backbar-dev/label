// Package brands holds the kit's brand packs (neutral and a fictional
// example), the self-hosted fonts every pack uses, and the status colours.
// Static sites import the repository as a Hugo module; apps read the fonts
// through Files(). An organisation's own pack lives in a repository of its
// own and meets the contract in CONTRACT.md, which package contract checks.
//
// A pack is a folder under brands/ with brand.yaml, brand.css, logo.svg,
// logo-on-band.svg and icon.svg, and may add mark.svg and logo-dark.svg. status/status.css fixes the important and
// emergency colours for every pack, so that no palette can make an
// emergency look routine.
package brands

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed brands status ui
var files embed.FS

// Info is a pack's brand.yaml as a version 1 pack writes it. For a
// version 2 pack, Load and contract.ReadInfo fill it from the fields the
// two versions share, and Contract is 2.
type Info struct {
	// Contract is 0 for a version 1 pack, which has no contract field, and
	// 2 for a version 2 pack.
	Contract       int      `yaml:"contract"`
	Name           string   `yaml:"name"`
	Organisation   string   `yaml:"organisation"`
	ShortName      string   `yaml:"short_name"`
	Motif          string   `yaml:"motif"`
	HeadingFont    string   `yaml:"heading_font"`
	SectionColours []string `yaml:"section_colours"`
	LineColours    []string `yaml:"line_colours"`
}

// Required lists the files every pack holds.
var Required = []string{"brand.yaml", "brand.css", "logo.svg", "logo-on-band.svg", "icon.svg"}

// Optional lists the files a pack may hold: mark.svg, the mark alone, for
// small places and avatars, and logo-dark.svg, the logo for a dark ground.
// Each follows the same rules as the required SVG files.
var Optional = []string{"mark.svg", "logo-dark.svg"}

// Asset reads one of a pack's SVG files and reports whether the pack holds
// it. The optional ones may be absent; a site or app then falls back to
// logo.svg (or logo-on-band.svg on a dark ground).
func Asset(pack, file string) ([]byte, bool) {
	if !nameRe.MatchString(pack) || pack == "fonts" {
		return nil, false
	}
	switch file {
	case "logo.svg", "logo-on-band.svg", "icon.svg", "mark.svg", "logo-dark.svg":
		b, err := fs.ReadFile(files, path.Join("brands", pack, file))
		return b, err == nil
	default:
		return nil, false
	}
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Names lists the packs, in order.
func Names() []string {
	entries, _ := fs.ReadDir(files, "brands")
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "fonts" {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// Load reads a pack's brand.yaml. An unknown name is an error, so a typo in
// an app's settings stops it at start rather than showing the neutral pack.
func Load(name string) (Info, error) {
	if !nameRe.MatchString(name) || name == "fonts" {
		return Info{}, fmt.Errorf("brands: %q is not a pack name", name)
	}
	b, err := fs.ReadFile(files, path.Join("brands", name, "brand.yaml"))
	if err != nil {
		return Info{}, fmt.Errorf("brands: no pack named %q (have %v)", name, Names())
	}
	var i Info
	if c, _ := ContractOf(b); c == 2 {
		v, err := ParseV2(b)
		if err != nil {
			return Info{}, fmt.Errorf("brands: %s/brand.yaml: %w", name, err)
		}
		i = v.Info()
	} else if err := yaml.Unmarshal(b, &i); err != nil {
		return Info{}, fmt.Errorf("brands: %s/brand.yaml: %w", name, err)
	}
	if i.Name != name {
		return Info{}, fmt.Errorf("brands: %s/brand.yaml names itself %q", name, i.Name)
	}
	return i, nil
}

// Symbols is the symbol sheet, ui/symbols.svg: one SVG holding every symbol
// as a <symbol> with an id that begins bb-sym-. A page inlines it once in
// its frame, or serves it from its own origin (ui/SYMBOLS.md).
func Symbols() []byte {
	b, _ := fs.ReadFile(files, "ui/symbols.svg")
	return b
}

// IllustrationNames lists the Backbar pack's illustrations, in order. Each is
// a file in brands/backbar/illustrations (ui/ILLUSTRATIONS.md).
func IllustrationNames() []string {
	entries, _ := fs.ReadDir(files, illustrationDir)
	var out []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".svg"); ok {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

const illustrationDir = "brands/backbar/illustrations"

// Illustration returns one drawing as inline SVG markup, ready to write into
// a page, and reports whether the drawing exists. A drawing takes its colours
// from custom properties, which only apply to inline SVG, so a page writes
// the markup into its own HTML and never serves the file as an image.
//
// With an empty label the drawing is decoration, hidden from assistive
// technology, and the page's words must stand without it. With a label the
// drawing is informative, and the label is its accessible name.
func Illustration(name, label string) ([]byte, bool) {
	if !nameRe.MatchString(name) {
		return nil, false
	}
	b, err := fs.ReadFile(files, path.Join(illustrationDir, name+".svg"))
	if err != nil {
		return nil, false
	}
	if label != "" {
		esc := strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;").Replace(label)
		b = bytes.Replace(b, []byte(` aria-hidden="true"`), []byte(` role="img" aria-label="`+esc+`"`), 1)
	}
	return b, true
}

// Files holds brands/<name>/…, brands/fonts/…, status/status.css, the
// symbol sheet ui/symbols.svg, the Backbar pack's illustrations
// brands/backbar/illustrations/*.svg and the opt-in ui/common.css,
// ui/engineering.css, ui/instruments.css, ui/controls.css, ui/finder.css,
// ui/symbols.css and ui/illustrations.css stylesheets. Serve
// it under one path, so that each brand.css finds ../fonts/fonts.css.
func Files() fs.FS { return files }
