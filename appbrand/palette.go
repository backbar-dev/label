package appbrand

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/backbar-dev/label/tokens"
)

// The palette in brand.yaml becomes the colour tokens in brand.css. Each
// colour has a role: the lead colour is the app's main colour, the next is
// the highlight, and the other three are accents. A colour that carries
// text is darkened (or, in dark mode, lightened) a step at a time until its
// text reaches 4.5:1, and the generator says which colours it changed.

// minText is the contrast every text colour must reach against its
// background (WCAG 2.2 AA for body text).
const minText = 4.5

// minFill is the contrast a coloured shape must reach against the page in
// dark mode, so that it reads as a shape (WCAG 2.2 non-text contrast).
const minFill = 3.0

type rgb [3]float64

var (
	white    = rgb{255, 255, 255}
	black    = rgb{0, 0, 0}
	safeInk  = rgb{0x16, 0x16, 0x1d}
	hexGroup = regexp.MustCompile(`[0-9a-fA-F]{6}`)
)

func parseHex(s string) rgb {
	var c rgb
	for i := range 3 {
		var v int
		fmt.Sscanf(s[i*2:i*2+2], "%02x", &v)
		c[i] = float64(v)
	}
	return c
}

func (c rgb) hex() string {
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(c[0])), int(math.Round(c[1])), int(math.Round(c[2])))
}

// The colour maths must give the same answer on every machine, so that a
// brand.css written on an arm64 Mac matches the one CI writes on amd64. Go
// lets arm64 fuse a multiply and an add into one instruction that rounds
// once instead of twice, and the tiny difference can tip a channel that
// lies exactly between two values to the other side. Each product that
// feeds an addition is therefore converted to float64 on its own, which
// the Go specification says prevents fusion, and luminance is snapped to a
// fixed grid before any comparison, which absorbs the last-bit differences
// left in the standard library's Pow.

// mix moves c towards t by the fraction f.
func (c rgb) mix(t rgb, f float64) rgb {
	var o rgb
	for i := range 3 {
		o[i] = math.Round(float64(c[i]*(1-f)) + float64(t[i]*f))
	}
	return o
}

func (c rgb) lum() float64      { return tokens.Luminance(c.hex()) }
func contrast(a, b rgb) float64 { return tokens.Ratio(a.hex(), b.hex()) }

// emptyPalette is the error for a palette YAML read as empty, which is
// almost always one written without quotes.
const emptyPalette = `brand.yaml's palette is empty. Put the colours in quotes, such as palette: "#2a9d8f …", because YAML treats an unquoted # as the start of a comment.`

// sentence is an error whose text is a complete sentence for the author,
// shown exactly as written, full stop included.
type sentence string

func (s sentence) Error() string { return string(s) }

// parsePalette reads five colours from a Coolors link
// (https://coolors.co/2a9d8f-e9c46a-…), hex values on one line, or any text
// holding six-digit hex groups. Extra colours are ignored.
func parsePalette(raw string) ([]string, error) {
	found := hexGroup.FindAllString(raw, -1)
	if strings.TrimSpace(raw) == "" {
		return nil, sentence(emptyPalette)
	}
	if len(found) < 5 {
		return nil, fmt.Errorf("brand.yaml's palette needs five colours, and %d were found in %q", len(found), raw)
	}
	out := make([]string, 5)
	for i, h := range found[:5] {
		out[i] = "#" + strings.ToLower(h)
	}
	return out, nil
}

// token is one CSS custom property.
type token struct{ Name, Value string }

// theme is the result of deriving the tokens from a palette.
type theme struct {
	Light, Dark []token
	// Notes say which colours were changed to keep text readable.
	Notes []string
}

var roleNames = []string{"the main colour", "the highlight", "accent 1", "accent 2", "accent 3"}

// The older signal style uses pack colours on thin marks and derives a
// dark surface. The plain app palette remains light, including its notes.
func deriveWith(palette []string, lead int, mode *signals) (theme, error) {
	if len(palette) != 5 {
		return theme{}, fmt.Errorf("the palette needs five colours, not %d", len(palette))
	}
	if lead < 1 || lead > 5 {
		return theme{}, fmt.Errorf("brand.yaml's lead must be a number from 1 to 5, not %d", lead)
	}
	var raw [5]rgb
	var pos [5]int // the colour's place in the palette, for the notes
	for i := range 5 {
		p := (lead - 1 + i) % 5
		raw[i] = parseHex(palette[p][1:])
		pos[i] = p + 1
	}
	lightGround := white
	if mode != nil && mode.page != "" {
		lightGround = parseHex(mode.page[1:])
	}
	var th theme
	note := func(format string, a ...any) { th.Notes = append(th.Notes, fmt.Sprintf(format, a...)) }

	// Light mode. Ink is the palette's darkest colour when that is dark
	// enough for body text (7:1), and a near-black otherwise.
	darkest := raw[0]
	for _, c := range raw[1:] {
		if c.lum() < darkest.lum() {
			darkest = c
		}
	}
	ink := safeInk
	if contrast(darkest, white) >= 7 {
		ink = darkest
	} else {
		note("No palette colour is dark enough for body text, so text uses %s.", ink.hex())
	}
	on := func(bg rgb) rgb {
		if contrast(bg, white) >= contrast(bg, ink) {
			return white
		}
		return ink
	}
	fit := func(i int) rgb {
		b := raw[i]
		for n := 0; n < 40 && math.Max(contrast(b, white), contrast(b, ink)) < minText; n++ {
			b = b.mix(black, 0.06)
		}
		if b != raw[i] {
			qualifier := ""
			if mode != nil {
				qualifier = " in light mode"
			}
			note("Colour %d (%s), %s, is darkened to %s%s so that text on it reaches 4.5:1.", pos[i], raw[i].hex(), roleNames[i], b.hex(), qualifier)
		}
		if mode != nil && i == 1 && !mode.hasLightSignals {
			// The highlight also draws link underlines, the current tab and
			// the focus ring, so on the light page it must reach 3:1.
			h := b
			for n := 0; n < 40 && (contrast(h, lightGround) < minFill || math.Max(contrast(h, white), contrast(h, ink)) < minText); n++ {
				h = h.mix(black, 0.06)
			}
			if h != b {
				note("Colour %d (%s), %s, is darkened to %s in light mode so that its underlines and rings reach 3:1 on the page.", pos[i], b.hex(), roleNames[i], h.hex())
			}
			b = h
		}
		return b
	}
	tint := func(c rgb) rgb { return c.mix(white, 0.88) }
	readable := func(start, against rgb, most float64, others ...rgb) rgb {
		// Moves a quiet text colour towards its background, at most by the
		// fraction most, and stops before it would fall below 4.5:1 against
		// the background or any of the others.
		f := 0.0
		for f+0.02 <= most {
			n := start.mix(against, f+0.02)
			ok := contrast(n, against) >= minText
			for _, o := range others {
				ok = ok && contrast(n, o) >= minText
			}
			if !ok {
				break
			}
			f += 0.02
		}
		return start.mix(against, f)
	}

	fills := [5]rgb{}
	for i := range 5 {
		fills[i] = fit(i)
	}
	tints := [5]rgb{}
	for i := range 5 {
		tints[i] = tint(raw[i])
	}
	muted := readable(ink, white, 0.22, tints[0], lightGround)
	th.Light = []token{
		{"ground", lightGround.hex()},
		{"surface", white.hex()},
		{"ink", ink.hex()},
		{"muted", muted.hex()},
		{"rule", ink.mix(white, 0.8).hex()},
		{"shadow", ink.hex()},
	}
	names := []string{"primary", "highlight", "accent-1", "accent-2", "accent-3"}
	for i, n := range names {
		th.Light = append(th.Light,
			token{n, fills[i].hex()},
			token{"on-" + n, on(fills[i]).hex()},
			token{n + "-tint", tints[i].hex()},
		)
	}
	// Status colours are fixed, so a red palette never reads as an error.
	th.Light = append(th.Light,
		token{"success", "#1e7d4f"}, token{"success-ink", "#14532d"}, token{"success-tint", "#e3f4ea"},
		token{"warning", "#b7791f"}, token{"warning-ink", "#4a2f00"}, token{"warning-tint", "#fff3d1"},
		token{"danger", "#b42318"}, token{"on-danger", "#ffffff"}, token{"danger-ink", "#7f1d1d"}, token{"danger-tint", "#fde4e4"},
	)

	if mode == nil {
		return th, nil
	}
	// Dark mode, from the same palette: the page is the ink colour taken
	// most of the way to black, text is the main colour taken almost to
	// white, and each fill is lightened until it stands out from the page
	// and its text reaches 4.5:1.
	ground := ink.mix(black, 0.6)
	surface := ground.mix(white, 0.07)
	if mode.darkPage != "" {
		ground = parseHex(mode.darkPage[1:])
	}
	if mode.darkSurface != "" {
		surface = parseHex(mode.darkSurface[1:])
	}
	text := raw[0].mix(white, 0.92)
	donor := func(bg rgb) rgb {
		if contrast(bg, ground) >= contrast(bg, white) {
			return ground
		}
		return white
	}
	fitDark := func(i int) rgb {
		b := raw[i]
		for n := 0; n < 40 && (contrast(b, ground) < minFill || math.Max(contrast(b, white), contrast(b, ground)) < minText); n++ {
			b = b.mix(white, 0.06)
		}
		if b != raw[i] && (i != 0 || mode.primary == "") {
			note("Colour %d (%s), %s, is lightened to %s in dark mode so that it stands out from the page.", pos[i], raw[i].hex(), roleNames[i], b.hex())
		}
		return b
	}
	darkTints := [5]rgb{}
	for i := range 5 {
		darkTints[i] = raw[i].mix(ground, 0.78)
	}
	darkMuted := readable(text, surface, 0.35, ground, darkTints[0])
	th.Dark = []token{
		{"ground", ground.hex()},
		{"surface", surface.hex()},
		{"ink", text.hex()},
		{"muted", darkMuted.hex()},
		{"rule", text.mix(ground, 0.75).hex()},
	}
	darkFills := [5]rgb{}
	for i := range 5 {
		darkFills[i] = fitDark(i)
	}
	th.Dark = append(th.Dark, token{"shadow", darkFills[1].hex()})
	for i, n := range names {
		th.Dark = append(th.Dark,
			token{n, darkFills[i].hex()},
			token{"on-" + n, donor(darkFills[i]).hex()},
			token{n + "-tint", darkTints[i].hex()},
		)
	}
	th.Dark = append(th.Dark,
		token{"success", "#4ade80"}, token{"success-ink", "#bbf7d0"}, token{"success-tint", "#12301f"},
		token{"warning", "#fbbf24"}, token{"warning-ink", "#fde68a"}, token{"warning-tint", "#3a2a05"},
		token{"danger", "#f97066"}, token{"on-danger", "#1a0505"}, token{"danger-ink", "#fecaca"}, token{"danger-tint", "#3d1414"},
	)
	return th, nil
}
