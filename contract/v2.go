package contract

import (
	"bytes"
	"fmt"
	"io/fs"
	"math"
	"sort"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/tokens"
)

// Version 2 of the contract. A pack opts in with contract: 2 in its
// brand.yaml; a pack without it is a version 1 pack and is checked exactly
// as before. The rules here come from the Backbar design documents
// (principles.md, brand-pack-tokens.md and texture.md).

// A face is vetted by criteria, not by a fixed list. A body face must have:
//
//  1. tabular figures by default or through the OpenType tnum feature, so that columns of
//     figures line up;
//  2. an x-height of at least 0.47 em, so that small text stays legible;
//  3. figures and letters that stay apart: 0 distinct from O, and 1, l and
//     I distinct from each other, for any text a person reads character by
//     character; and
//  4. an open licence (SIL OFL or similar) that allows serving it from a
//     website, and a place to serve it from: Label, or the pack's
//     own fonts folder.
//
// A figures face (type.figures) must be monospaced, which makes its figures
// tabular, with 0 distinct from O and 1, l and I distinct, an x-height of at
// least 0.48 em and the same licence and serving rules.
//
// Each registered face carries a note on how it meets the criteria. A face
// that meets all but the third may be registered with that exception stated,
// and then the pack must name a figures face, so that codes are never set in
// it. Adding a face means adding a registry entry, a licence and a note.
type VettedFont struct {
	Family string
	// Body and Figures say what the face is eligible for.
	Body, Figures bool
	// DistinctGlyphs is whether 0 and O, and 1, l and I, are told apart.
	DistinctGlyphs bool
	Note           string
}

// VettedFonts is the registry.
var VettedFonts = []VettedFont{
	{Family: "Atkinson Hyperlegible Next", Body: true, DistinctGlyphs: true, Note: "Designed for legibility, so every glyph is distinct. Tnum is present in the vendored file, x-height 0.50 em, OFL."},
	{Family: "IBM Plex Sans", Body: true, DistinctGlyphs: true, Note: "The vendored Latin subset has equal-width digits by default, x-height 0.52 em, OFL."},
	{Family: "Public Sans", Body: true, DistinctGlyphs: true, Note: "Registered before these criteria were written. Tnum is present in the vendored file, x-height 0.52 em, OFL."},
	{Family: "Source Sans 3", Body: true, DistinctGlyphs: true, Note: "The vendored Latin subset has equal-width digits by default, x-height 0.48 em, OFL."},
	{Family: "IBM Plex Mono", Figures: true, DistinctGlyphs: true, Note: "Monospaced, so figures are tabular; x-height 0.52 em, OFL; the zero is dotted and I and l carry serifs, which is how it keeps them apart."},
}

// BodyFonts are the faces eligible for body text.
var BodyFonts = fontsWhere(func(f VettedFont) bool { return f.Body })

// FigureFonts are the monospaced faces a pack may use for codes and figures
// a person reads character by character.
var FigureFonts = fontsWhere(func(f VettedFont) bool { return f.Figures })

func fontsWhere(keep func(VettedFont) bool) []string {
	var out []string
	for _, f := range VettedFonts {
		if keep(f) {
			out = append(out, f.Family)
		}
	}
	return out
}

// Vetted is the registry entry for a family, if it has one.
func Vetted(family string) (VettedFont, bool) {
	for _, f := range VettedFonts {
		if f.Family == family {
			return f, true
		}
	}
	return VettedFont{}, false
}

// The keyword choices a version 2 pack makes. Each switches a short, fixed
// block of rules that the templates ship; a pack cannot add rules of its
// own.
var (
	Densities   = []string{"compact", "default", "comfortable"}
	Motions     = []string{"productive", "standard", "expressive"}
	Materials   = []string{"layers", "glass", "paper", "sheet"}
	Navigations = []string{"top", "sidebar"}
	Mastheads   = []string{"plain", "band"}
	Textures    = []string{"none", "edge"}
	StateMarks  = []string{"symbols", "shapes"}
	UnitStyles  = []string{"plain", "si"}
	Footers     = []string{"band", "surface-2"}
)

// ControlHeight is the height of a control at each density, in px.
var ControlHeight = map[string]int{"compact": 40, "default": 48, "comfortable": 52}

// MaxSmallRadius is the most a small element (a tag, a chip) may be
// rounded: anything that can wrap keeps square-ish corners.
const MaxSmallRadius = 6

// MaxLayerRadius caps a layer's corners. The shortest layer an app draws is
// a one-line card of about 72 px, so a layer rounded beyond 18 px would
// break the pill rule on that card: nothing is rounded beyond a quarter of
// its height.
const MaxLayerRadius = 18

// Seeds turns a version 2 pack's colour choices into the inputs of the
// colour method.
func Seeds(v brands.V2) tokens.Seeds {
	s := tokens.Seeds{
		Neutral: v.Colour.Neutral, NeutralChroma: v.Colour.NeutralChroma, DarkNeutralChroma: v.Colour.DarkNeutralChroma, Signals: v.Colour.Signals,
		LightGround: v.Colour.LightGround, LightSurface2: v.Colour.LightSurface2, DarkGround: v.Colour.DarkGround,
		Band: v.Colour.Band, FooterSurface: v.Colour.Footer == "surface-2", MutedContrast: v.Colour.MutedContrast,
	}
	s.Colours[0], s.Colours[1] = v.Colour.Primary, v.Colour.Highlight
	for i := 0; i < 3 && i < len(v.Colour.Accents); i++ {
		s.Colours[2+i] = v.Colour.Accents[i]
	}
	return s
}

// Token is one CSS custom property, without its leading dashes.
type Token struct{ Name, Value string }

// textSteps are the type scale's steps for each body size: xs, sm, lg and
// xl, within the ranges in principles.md.
var textSteps = map[int][4]int{16: {12, 14, 18, 22}, 17: {13, 15, 20, 24}, 18: {13, 16, 21, 26}, 19: {13, 16, 22, 28}}

// motionTokens are motion.md's durations and curves.
var motionTokens = map[string][]Token{
	"productive": {{"brand-dur-fast", "110ms"}, {"brand-dur-med", "150ms"}, {"brand-dur-slow", "240ms"},
		{"brand-ease-std", "cubic-bezier(0.2, 0, 0.38, 0.9)"}, {"brand-ease-enter", "cubic-bezier(0, 0, 0.38, 0.9)"}, {"brand-ease-exit", "cubic-bezier(0.2, 0, 1, 0.9)"}},
	"standard": {{"brand-dur-fast", "150ms"}, {"brand-dur-med", "250ms"}, {"brand-dur-slow", "350ms"},
		{"brand-ease-std", "cubic-bezier(0.2, 0, 0, 1)"}, {"brand-ease-enter", "cubic-bezier(0.05, 0.7, 0.1, 1)"}, {"brand-ease-exit", "cubic-bezier(0.3, 0, 0.8, 0.15)"}},
	"expressive": {{"brand-dur-fast", "200ms"}, {"brand-dur-med", "300ms"}, {"brand-dur-slow", "450ms"},
		{"brand-ease-std", "cubic-bezier(0.2, 0, 0, 1)"}, {"brand-ease-enter", "cubic-bezier(0.05, 0.7, 0.1, 1)"}, {"brand-ease-exit", "cubic-bezier(0.3, 0, 0.8, 0.15)"}},
}

// LayoutTokens are a version 2 pack's type, shape, density and motion
// settings, written beside its colours. Each is named --brand-…, so that a
// template's own scale (--text-body, --radius-m and so on) keeps its
// values until the template chooses to read the pack's: a version 2 site
// or app maps its scale onto these names in the stylesheet it opts in to.
func LayoutTokens(v brands.V2) []Token {
	steps := textSteps[v.Type.BodySize]
	out := []Token{
		{"brand-text-xs", fmt.Sprintf("%.4grem", float64(steps[0])/16)},
		{"brand-text-sm", fmt.Sprintf("%.4grem", float64(steps[1])/16)},
		{"brand-text-body", fmt.Sprintf("%.4grem", float64(v.Type.BodySize)/16)},
		{"brand-text-lg", fmt.Sprintf("%.4grem", float64(steps[2])/16)},
		{"brand-text-xl", fmt.Sprintf("%.4grem", float64(steps[3])/16)},
		{"brand-heading-weight", fmt.Sprint(v.Type.HeadingWeight)},
		{"brand-heading-tracking", trimFloat(v.Type.HeadingTracking) + "em"},
		{"brand-radius-s", fmt.Sprintf("%dpx", v.Shape.Small)},
		{"brand-radius-m", fmt.Sprintf("%dpx", v.Shape.Control)},
		{"brand-radius-l", fmt.Sprintf("%dpx", v.Shape.Layer)},
		{"brand-border", fmt.Sprintf("%dpx", v.Shape.Border)},
		{"brand-control-h", fmt.Sprintf("%dpx", ControlHeight[v.Density])},
	}
	pad := "16px"
	if v.Density == "compact" {
		pad = "12px"
	}
	out = append(out, Token{"brand-row-pad", pad})
	return append(out, motionTokens[v.Motion]...)
}

func trimFloat(f float64) string {
	s := fmt.Sprintf("%.3f", f)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// checkV2 checks a version 2 brand.yaml's choices and every colour it
// derives. The structural rules of version 1 (the SVG files, the pack's
// own fonts, brand.css's names and pairs) are checked as well, by Pack.
func checkV2(v brands.V2, name string, ownFonts []FontFace) []Problem {
	var p []Problem
	add := func(format string, a ...any) {
		p = append(p, Problem{Pack: name, File: "brand.yaml", Message: fmt.Sprintf(format, a...)})
	}
	oneOf := func(field, v string, allowed []string) {
		if !contains(allowed, v) {
			add("%s is %q. It must be one of %s.", field, v, strings.Join(allowed, ", "))
		}
	}
	inRange := func(field string, v, lo, hi float64, optional bool) {
		if optional && v == 0 {
			return
		}
		if v < lo || v > hi || math.IsNaN(v) {
			add("%s is %v. It must be from %v to %v.", field, v, lo, hi)
		}
	}
	c := v.Colour
	for field, h := range map[string]string{"colour.primary": c.Primary, "colour.highlight": c.Highlight, "colour.neutral": c.Neutral} {
		if !hexRe.MatchString(h) {
			add("%s is %q. It must be #rrggbb in lower case.", field, h)
		}
	}
	if len(c.Accents) != 3 {
		add("colour.accents holds %d colours. It must hold three.", len(c.Accents))
	}
	for _, h := range c.Accents {
		if !hexRe.MatchString(h) {
			add("colour.accents holds %q. Each must be #rrggbb in lower case.", h)
		}
	}
	if c.Band != "" && !hexRe.MatchString(c.Band) {
		add("colour.band is %q. It must be #rrggbb in lower case, or left out for the primary.", c.Band)
	}
	if c.Footer != "" {
		oneOf("colour.footer", c.Footer, Footers)
	}
	inRange("colour.neutral_chroma", c.NeutralChroma, 0, 0.02, false)
	inRange("colour.dark_neutral_chroma", c.DarkNeutralChroma, 0, 0.05, true)
	for role, h := range c.Targets {
		if !hexRe.MatchString(h) {
			add("colour.targets.%s is %q. It must be #rrggbb in lower case.", role, h)
		}
	}
	inRange("colour.muted_contrast", c.MutedContrast, 5, 7.5, true)
	inRange("colour.light_ground", c.LightGround, 0.95, 1, true)
	inRange("colour.light_surface_2", c.LightSurface2, 0.93, 0.98, true)
	inRange("colour.dark_ground", c.DarkGround, 0.17, 0.24, true)

	t := v.Type
	if !contains(BodyFonts, t.Body) {
		add("type.body is %q. The body face must be one of the vetted faces: %s.", t.Body, strings.Join(BodyFonts, ", "))
	}
	own := false
	for _, f := range ownFonts {
		own = own || f.Family == t.Heading
	}
	if t.Heading != "" && !own && !contains(HeadingFonts(), t.Heading) {
		add("type.heading is %q, which neither vps-site-brands nor this pack serves. Use one of %s, or ship the font in the pack's fonts folder.", t.Heading, strings.Join(HeadingFonts(), ", "))
	}
	if f, ok := Vetted(t.Body); ok && !f.DistinctGlyphs && t.Figures == "" {
		add("type.body is %q, which does not tell 0 from O or l from I. A pack that uses it must name a figures face (type.figures), one of %s.", t.Body, strings.Join(FigureFonts, ", "))
	}
	if t.Figures != "" && !contains(FigureFonts, t.Figures) {
		add("type.figures is %q. It must be empty or one of %s.", t.Figures, strings.Join(FigureFonts, ", "))
	}
	if _, ok := textSteps[t.BodySize]; !ok {
		add("type.body_size is %d. It must be from 16 to 19.", t.BodySize)
	}
	inRange("type.heading_weight", float64(t.HeadingWeight), 500, 800, false)
	inRange("type.heading_tracking", t.HeadingTracking, -0.03, 0, false)

	oneOf("density", v.Density, Densities)
	oneOf("motion", v.Motion, Motions)
	oneOf("material", v.Material, Materials)
	oneOf("navigation", v.Navigation, Navigations)
	if v.Masthead != "" {
		oneOf("masthead", v.Masthead, Mastheads)
	}
	oneOf("texture", v.Texture, Textures)
	oneOf("states", v.States, StateMarks)
	oneOf("units", v.Units, UnitStyles)

	// The pill rule: nothing is rounded beyond a quarter of its height,
	// and nothing that can wrap is rounded much at all.
	s := v.Shape
	if h, ok := ControlHeight[v.Density]; ok && (s.Control < 0 || s.Control > h/4) {
		add("shape.control is %d px. A control at %s density is %d px high, so its corners may be at most %d px: nothing is rounded beyond a quarter of its height.", s.Control, v.Density, h, h/4)
	}
	if s.Small < 0 || s.Small > MaxSmallRadius {
		add("shape.small is %d px. Tags and chips can wrap, so their corners may be at most %d px.", s.Small, MaxSmallRadius)
	}
	if s.Layer < 0 || s.Layer > MaxLayerRadius {
		add("shape.layer is %d px. It must be from 0 to %d px, because a one-line card is about 72 px high and nothing is rounded beyond a quarter of its height.", s.Layer, MaxLayerRadius)
	}
	if s.Small > s.Control || s.Control > s.Layer {
		add("shape is small %d, control %d and layer %d px. Each must be no rounder than the one after it, so that corners nest.", s.Small, s.Control, s.Layer)
	}
	if s.Border != 1 && s.Border != 2 {
		add("shape.border is %d. It must be 1 or 2.", s.Border)
	}
	if v.States == "shapes" && v.Material != "sheet" && v.Material != "paper" {
		add("states is shapes, which is for operator packs (material sheet or paper). Member packs mark a state with a symbol and a word.")
	}
	if len(p) > 0 {
		return p
	}

	th := tokens.Derive(Seeds(v))
	for _, r := range tokens.Pairs(th) {
		if !r.OK() {
			add("%s. Choose a different seed, or move colour.light_ground or colour.dark_ground.", r)
		}
	}
	tiles := tokens.Tiles()
	for _, r := range tokens.TileResults(tiles) {
		if !r.OK() {
			add("the tile colours: %s.", r)
		}
	}
	for _, msg := range tokens.TileRules(tiles) {
		add("the tile colours: %s.", msg)
	}
	for _, r := range tokens.IllustrationResults(th) {
		if !r.OK() {
			add("the illustration colours: %s.", r)
		}
	}
	for _, msg := range tokens.IllustrationRules(th) {
		add("the illustration colours: %s.", msg)
	}
	if v.Texture == "edge" {
		for _, r := range tokens.Texture(th) {
			if !r.OK() {
				add("the edge strip: %s.", r)
			}
		}
	}
	for _, msg := range tokens.Rules(th, Seeds(v)) {
		add("%s.", msg)
	}
	return p
}

// SiteCSS writes a version 2 pack's brand.css: every token in light, and
// in dark inside the block a site turns on only by choice. It also writes
// version 1's names from the same values, so that a site template that
// reads version 1 shows a version 2 pack unchanged in its structure.
func SiteCSS(v brands.V2) []byte {
	th := tokens.Derive(Seeds(v))
	var b bytes.Buffer
	fmt.Fprintf(&b, "/* %s, a version 2 pack. Generated from brand.yaml by\n   go run github.com/backbar-dev/label/cmd/packgen; do not edit.\n   The contract check fails when the two disagree.\n\n", v.Organisation)
	b.WriteString("   Pairs, WCAG ratio and APCA Lc (light / dark):\n")
	pairs := tokens.Pairs(th)
	half := len(pairs) / 2
	for i := range half {
		l, d := pairs[i], pairs[half+i]
		if l.Kind == "non-text" {
			fmt.Fprintf(&b, "   %-12s on %-16s %5.2f        / %5.2f\n", l.Fg, l.Bg, l.Ratio, d.Ratio)
			continue
		}
		fmt.Fprintf(&b, "   %-12s on %-16s %5.2f Lc %3.0f / %5.2f Lc %3.0f\n", l.Fg, l.Bg, l.Ratio, l.APCA, d.Ratio, d.APCA)
	}
	if v.Texture == "edge" {
		tx := tokens.Texture(th)
		b.WriteString("   The edge strip (light / dark):\n")
		for i := range 3 {
			l, d := tx[i], tx[3+i]
			fmt.Fprintf(&b, "   %-14s on %-24s %5.2f / %5.2f\n", l.Fg, l.Bg, l.Ratio, d.Ratio)
		}
	}
	b.WriteString("*/\n")
	illus := tokens.Illustration(th)
	b.WriteString(FontImport + "\n\n:root {\n")
	for _, t := range siteTokens(v, th.Light, illus.Light, false) {
		fmt.Fprintf(&b, "  --%s: %s;\n", t.Name, t.Value)
	}
	b.WriteString("}\n\n" + DarkQuery + " {\n  " + DarkSelector + " {\n")
	for _, t := range siteTokens(v, th.Dark, illus.Dark, true) {
		fmt.Fprintf(&b, "    --%s: %s;\n", t.Name, t.Value)
	}
	b.WriteString("  }\n}\n")
	return b.Bytes()
}

// FontStack is a face with the device's fonts after it.
func FontStack(face, fallback string) string {
	if face == "" {
		return fallback
	}
	return fmt.Sprintf("%q, %s", face, fallback)
}

const sansFallback = `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`

func siteTokens(v brands.V2, s, ill tokens.Set, dark bool) []Token {
	g := s.Get
	var out []Token
	if !dark {
		body := FontStack(v.Type.Body, sansFallback)
		out = append(out, Token{"brand-font-body", body}, Token{"brand-font-heading", FontStack(v.Type.Heading, "var(--brand-font-body)")})
		if v.Type.Figures != "" {
			out = append(out, Token{"brand-font-figures", FontStack(v.Type.Figures, "ui-monospace, monospace")})
		}
	}
	for _, n := range s.Names {
		out = append(out, Token{"brand-" + n, g(n)})
	}
	bandDeep := g("primary-deep")
	if dark {
		bandDeep = g("band")
	}
	// Version 1's names, from the same values.
	out = append(out,
		Token{"brand-accent", g("primary")}, Token{"brand-accent-ink", g("on-primary")},
		Token{"brand-band-ink", g("on-band")}, Token{"brand-band-deep", bandDeep},
		Token{"brand-footer-ink", g("on-footer")}, Token{"brand-accent-tint", g("primary-tint")},
		Token{"brand-accent-tint-ink", g("ink")},
	)
	if !dark {
		out = append(out, Token{"brand-line", LineValue(v.LineColours)}, Token{"brand-motif", MotifValue(v.Motif)}, Token{"brand-hero-wash", "none"})
		out = append(out, LayoutTokens(v)...)
	}
	// The tile colours come last, so that every token before them keeps its
	// place and its value.
	tiles := tokens.Tiles().Light
	if dark {
		tiles = tokens.Tiles().Dark
	}
	for _, n := range tiles.Names {
		out = append(out, Token{"brand-" + n, tiles.Get(n)})
	}
	// The illustration roles follow the tile colours, for the same reason.
	for _, n := range tokens.IllusNames {
		out = append(out, Token{"brand-" + n, ill.Get(n)})
	}
	return out
}

// MotifValue is the header band's pattern for a motif, as the kit's
// version 1 packs draw it.
func MotifValue(m string) string {
	switch m {
	case "pinstripes":
		return "repeating-linear-gradient(45deg, rgba(255, 255, 255, 0.12) 0 1px, transparent 1px 9px)"
	case "dots":
		return "radial-gradient(rgba(255, 255, 255, 0.2) 1.2px, transparent 1.7px) 0 0 / 16px 16px"
	}
	return "none"
}

// LineValue is the line under a header band, from a pack's line colours.
func LineValue(cs []string) string {
	switch len(cs) {
	case 0:
		return "none"
	case 1:
		return fmt.Sprintf("linear-gradient(90deg, %s, %s)", cs[0], cs[0])
	}
	var parts []string
	for i, c := range cs {
		a, z := 100*i/len(cs), 100*(i+1)/len(cs)
		switch i {
		case 0:
			parts = append(parts, fmt.Sprintf("%s 0 %d%%", c, z))
		case len(cs) - 1:
			parts = append(parts, fmt.Sprintf("%s %d%%", c, a))
		default:
			parts = append(parts, fmt.Sprintf("%s %d%% %d%%", c, a, z))
		}
	}
	return "linear-gradient(90deg, " + strings.Join(parts, ", ") + ")"
}

// packV2 checks a version 2 pack: its choices, its derived colours, and
// that its brand.css is exactly what SiteCSS writes from brand.yaml.
func packV2(fsys fs.FS, name string, yamlBytes []byte, faces []FontFace) []Problem {
	v, err := brands.ParseV2(yamlBytes)
	if err != nil {
		return []Problem{{Pack: name, File: "brand.yaml", Message: err.Error()}}
	}
	p := checkV2(v, name, faces)
	if len(p) > 0 {
		return p
	}
	css, err := fs.ReadFile(fsys, "brand.css")
	if err == nil && !bytes.Equal(stripFaces(css), SiteCSS(v)) {
		p = append(p, Problem{Pack: name, File: "brand.css", Message: "differs from what brand.yaml generates. Run go run github.com/backbar-dev/label/cmd/packgen . and commit the result; a version 2 pack never writes its colours by hand."})
	}
	return p
}

// stripFaces removes the pack's own @font-face rules, which packgen keeps
// at the top of brand.css, so that the rest can be compared.
func stripFaces(css []byte) []byte {
	s := string(css)
	if i := strings.Index(s, "/*"); i > 0 {
		s = s[i:]
	}
	return []byte(s)
}

// V2Packs lists the packs in fsys that are version 2.
func V2Packs(fsys fs.FS) []string {
	names, _ := Names(fsys)
	var out []string
	for _, n := range names {
		b, err := fs.ReadFile(fsys, "brands/"+n+"/brand.yaml")
		if err != nil {
			continue
		}
		if c, _ := brands.ContractOf(b); c == 2 {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// DriftReport compares a pack's colour.targets with the colours it derives,
// and returns the report as text, or "" when the pack sets no targets. It
// is information for the pack's designers and never a check.
func DriftReport(v brands.V2) string {
	if len(v.Colour.Targets) == 0 {
		return ""
	}
	return tokens.DriftReport(tokens.Drift(tokens.Derive(Seeds(v)), v.Colour.Targets))
}
