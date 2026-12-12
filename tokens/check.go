package tokens

import (
	"fmt"
	"math"
)

// Pair is a foreground token drawn on a background token.
type Pair struct{ Fg, Bg string }

// TextPairs are the 27 text pairs every pack keeps at 4.5:1 in both modes.
var TextPairs = func() []Pair {
	p := []Pair{
		{"ink", "ground"}, {"ink", "surface"}, {"ink", "surface-2"}, {"muted", "ground"}, {"muted", "surface"},
		{"muted", "surface-2"}, {"ink", "primary-tint"}, {"muted", "primary-tint"}, {"link", "surface"}, {"link", "ground"}, {"link", "primary-tint"},
		{"on-primary", "primary"}, {"on-highlight", "highlight"}, {"on-band", "band"}, {"on-footer", "footer"},
		{"success-ink", "success-tint"}, {"warning-ink", "warning-tint"}, {"danger-ink", "danger-tint"},
		{"danger-ink", "surface"}, {"on-danger", "danger"},
	}
	for _, r := range Roles[2:] {
		p = append(p, Pair{"on-" + r, r})
	}
	for _, r := range Roles[1:] {
		p = append(p, Pair{"ink", r + "-tint"})
	}
	return p
}()

// NonTextPairs are the 8 pairs of edges, rings and fills that keep 3:1.
var NonTextPairs = []Pair{
	{"edge", "surface"}, {"edge", "ground"}, {"focus", "ground"}, {"focus", "surface"},
	{"primary", "ground"}, {"danger", "surface"}, {"success", "surface"}, {"warning", "surface"},
}

// SignalPairs are the signal tokens' pairs: each signal keeps 3:1 against
// the ground and both surfaces. A set without signal tokens has none.
func SignalPairs(s Set) []Pair {
	var out []Pair
	for _, r := range Roles[1:] {
		if s.Get("signal-"+r) == "" {
			continue
		}
		for _, bg := range []string{"ground", "surface", "surface-2"} {
			out = append(out, Pair{"signal-" + r, bg})
		}
	}
	return out
}

// The floors.
const (
	MinText       = 4.5
	MinNonText    = 3.0
	MinMutedLight = 5.0
	MinMutedDark  = 6.0
)

// Result is one measured pair.
type Result struct {
	Mode, Kind string // light or dark; text, muted, non-text or texture
	Fg, Bg     string // token names, or a description for texture
	FgHex      string
	BgHex      string
	Ratio      float64
	Min        float64
	APCA       float64
}

// OK says whether the pair reaches its floor.
func (r Result) OK() bool { return r.Ratio >= r.Min }

func (r Result) String() string {
	return fmt.Sprintf("in %s, %s %s on %s %s is %.2f:1, below %.1f:1", r.Mode, r.Fg, r.FgHex, r.Bg, r.BgHex, r.Ratio, r.Min)
}

// Pairs measures the 35 pairs in both modes, with muted text held to 5:1 in
// light and 6:1 in dark.
func Pairs(th Theme) []Result {
	var out []Result
	for _, m := range []struct {
		name string
		set  Set
	}{{"light", th.Light}, {"dark", th.Dark}} {
		muted := MinMutedLight
		if m.name == "dark" {
			muted = MinMutedDark
		}
		for _, p := range TextPairs {
			fg, bg := m.set.Get(p.Fg), m.set.Get(p.Bg)
			min, kind := MinText, "text"
			if p.Fg == "muted" {
				min, kind = muted, "muted"
			}
			out = append(out, Result{m.name, kind, p.Fg, p.Bg, fg, bg, Ratio(fg, bg), min, APCA(fg, bg)})
		}
		for _, p := range NonTextPairs {
			fg, bg := m.set.Get(p.Fg), m.set.Get(p.Bg)
			out = append(out, Result{m.name, "non-text", p.Fg, p.Bg, fg, bg, Ratio(fg, bg), MinNonText, 0})
		}
		for _, p := range SignalPairs(m.set) {
			fg, bg := m.set.Get(p.Fg), m.set.Get(p.Bg)
			out = append(out, Result{m.name, "non-text", p.Fg, p.Bg, fg, bg, Ratio(fg, bg), MinNonText, 0})
		}
	}
	return out
}

// Edge strip shares, from texture.md: the region outside normal is the ink
// at 4 per cent (5 in dark) over the surface, and the strip the ink at 48
// per cent (50 in dark).
var EdgeShares = map[string][2]float64{"light": {0.04, 0.48}, "dark": {0.05, 0.50}}

// EdgeColours are the edge strip's region and strip colours in one mode.
func EdgeColours(s Set, mode string) (region, strip string) {
	sh := EdgeShares[mode]
	return Mix(s.Get("ink"), sh[0], s.Get("surface")), Mix(s.Get("ink"), sh[1], s.Get("surface"))
}

// Texture measures the edge strip: the strip reaches 3:1 against its
// region, and ink and muted text on the region reach 4.5:1.
func Texture(th Theme) []Result {
	var out []Result
	for _, m := range []struct {
		name string
		set  Set
	}{{"light", th.Light}, {"dark", th.Dark}} {
		region, strip := EdgeColours(m.set, m.name)
		out = append(out,
			Result{m.name, "texture", "the edge strip", "its region", strip, region, Ratio(strip, region), MinNonText, 0},
			Result{m.name, "texture", "ink", "the edge strip's region", m.set.Get("ink"), region, Ratio(m.set.Get("ink"), region), MinText, APCA(m.set.Get("ink"), region)},
			Result{m.name, "texture", "muted", "the edge strip's region", m.set.Get("muted"), region, Ratio(m.set.Get("muted"), region), MinText, APCA(m.set.Get("muted"), region)},
		)
	}
	return out
}

// Rules checks the dark mode's shape: no pure black or white, surfaces that
// step up, soft fills and hues that hold. It returns a sentence for each
// rule broken.
func Rules(th Theme, seeds Seeds) []string {
	var p []string
	d := th.Dark
	if L, _, _ := LCH(d.Get("ground")); L < 0.17 {
		p = append(p, fmt.Sprintf("the dark ground %s has OKLCH lightness %.3f, below 0.17, which reads as black", d.Get("ground"), L))
	}
	if L, _, _ := LCH(d.Get("ink")); L > 0.95 {
		p = append(p, fmt.Sprintf("the dark ink %s has OKLCH lightness %.3f, above 0.95, which glares", d.Get("ink"), L))
	}
	lg, _, _ := LCH(d.Get("ground"))
	ls, _, _ := LCH(d.Get("surface"))
	l2, _, _ := LCH(d.Get("surface-2"))
	if !(ls > lg && l2 > ls) {
		p = append(p, "the dark surfaces do not step up: the surface must be lighter than the ground, and the second surface lighter than the surface")
	}
	for _, r := range Roles {
		if _, C, _ := LCH(d.Get(r)); C > 0.13 {
			p = append(p, fmt.Sprintf("the dark %s fill %s has OKLCH chroma %.3f, above 0.13, and would glow", r, d.Get(r), C))
		}
	}
	for _, r := range Roles[1:] {
		if v := d.Get("signal-" + r); v != "" {
			if _, C, _ := LCH(v); C > MaxSignalChroma+0.002 {
				p = append(p, fmt.Sprintf("the dark signal-%s %s has OKLCH chroma %.3f, above %.2f", r, v, C, MaxSignalChroma))
			}
		}
	}
	for i, r := range Roles {
		_, sc, sh := LCH(seeds.Colours[i])
		_, tc, th := LCH(d.Get(r + "-tint"))
		// A grey seed has no hue to hold, and nor has a tint with almost no
		// chroma left after the gamut is fitted.
		if sc < 0.02 || tc < 0.01 {
			continue
		}
		if diff := hueDiff(sh, th); diff > 5 {
			p = append(p, fmt.Sprintf("the dark %s tint %s has turned %.1f° from its seed's hue, more than 5°", r, d.Get(r+"-tint"), diff))
		}
	}
	if want := seeds.MutedContrast; want > 0 {
		for _, m := range []struct {
			name string
			s    Set
			min  float64
		}{{"light", th.Light, want}, {"dark", th.Dark, math.Max(want, MinMutedDark)}} {
			for _, bg := range []string{"ground", "surface", "surface-2", "primary-tint"} {
				if r := Ratio(m.s.Get("muted"), m.s.Get(bg)); r < m.min-0.005 {
					p = append(p, fmt.Sprintf("muted on %s in %s is %.2f:1, below the pack's muted_contrast of %.2f:1", bg, m.name, r, m.min))
				}
			}
		}
	}
	return p
}

func hueDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 180 {
		d = 360 - d
	}
	return d
}
