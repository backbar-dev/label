package tokens

import (
	"math"
	"strconv"
)

// IllusNames are the illustration roles, in the order they are written. A
// drawing takes its colours from these and from nothing else, so that dark
// mode can differ from the text colours (design-docs/illustration-creation.md).
var IllusNames = []string{"illus-ink", "illus-fill", "illus-fill-2", "illus-accent", "illus-on-accent", "illus-caution"}

// MinIllusInk is the least contrast the drawing line keeps against every
// surface a drawing sits on, in both modes (WCAG 2.2 1.4.11, non-text).
const MinIllusInk = 3.0

// MinIllusInkDimming is how much lower, in contrast ratio against the
// surface, the drawing line in dark mode lies than the text colour.
const MinIllusInkDimming = 2.0

// MaxIllusAccentL is the greatest OKLCH lightness of the accent and caution
// colours in dark mode, below the lightness of the pack's own dark highlight
// and warning, so that a large area of either does not glare.
const MaxIllusAccentL = 0.72

// Illustration derives the illustration roles from a pack's derived tokens.
//
// In light the line is the text colour, the two fills are the two surfaces
// and the accent and caution are the highlight and warning. In dark the line
// is a softer tone of the text colour, the fills are one and two steps
// lighter than the surface (elevation by lightness, never white), and the
// accent and caution are dimmed and lose some chroma. The ink for details
// drawn on the accent is the pack's own ink on its highlight.
func Illustration(th Theme) Theme {
	var out Theme
	l := &out.Light
	g := th.Light.Get
	l.put("illus-ink", g("ink"))
	l.put("illus-fill", g("surface-2"))
	l.put("illus-fill-2", g("surface"))
	l.put("illus-accent", g("highlight"))
	l.put("illus-on-accent", g("on-highlight"))
	l.put("illus-caution", g("warning"))

	d := &out.Dark
	dg := th.Dark.Get
	fl, fc, _ := LCH(dg("surface-2"))
	fill := dg("surface-2")
	fill2 := Tone(fill, fl+0.05, math.Max(fc, 0.005))
	// The softest tone of the text colour that keeps 5:1 on the lightest
	// fill; the text colour itself is about 14:1.
	bgs := []string{dg("ground"), dg("surface"), fill, fill2}
	ink := solve(dg("ink"), 0.7, 0.02, func(c string) bool { return allAtLeast(c, bgs, 5.0) }, 0.01)
	d.put("illus-ink", ink)
	d.put("illus-fill", fill)
	d.put("illus-fill-2", fill2)
	dim := func(hex string) string {
		L, C, H := LCH(hex)
		return FromLCH(math.Min(L, MaxIllusAccentL), C*0.9, H)
	}
	accent := dim(dg("highlight"))
	d.put("illus-accent", accent)
	on := Tone(accent, 0.2, 0.04)
	if Ratio(accent, on) < MinText {
		on = dg("ground")
	}
	d.put("illus-on-accent", on)
	d.put("illus-caution", dim(dg("warning")))
	return out
}

// IllustrationResults measures the roles in both modes: the line against
// each surface it sits on, the ink on the accent, the accent and caution
// against the fills, and, in dark, the line against the text colour's.
func IllustrationResults(th Theme) []Result {
	ill := Illustration(th)
	var out []Result
	for _, m := range []struct {
		name     string
		base, il Set
	}{{"light", th.Light, ill.Light}, {"dark", th.Dark, ill.Dark}} {
		add := func(kind, fgName, bgName, fg, bg string, min float64) {
			out = append(out, Result{m.name, kind, fgName, bgName, fg, bg, Ratio(fg, bg), min, APCA(fg, bg)})
		}
		ink := m.il.Get("illus-ink")
		for _, bg := range []string{"ground", "surface", "surface-2"} {
			add("non-text", "illus-ink", bg, ink, m.base.Get(bg), MinIllusInk)
		}
		for _, bg := range []string{"illus-fill", "illus-fill-2"} {
			add("non-text", "illus-ink", bg, ink, m.il.Get(bg), MinIllusInk)
		}
		add("text", "illus-on-accent", "illus-accent", m.il.Get("illus-on-accent"), m.il.Get("illus-accent"), MinText)
		if m.name == "dark" {
			for _, c := range []string{"illus-accent", "illus-caution"} {
				add("non-text", c, "illus-fill", m.il.Get(c), m.il.Get("illus-fill"), MinIllusInk)
			}
		}
	}
	return out
}

// IllustrationRules reports each way the dark roles break the dark-theme
// treatment: a line not measurably dimmer than the text, a fill not lighter
// than the surface, a fill that is bright, or an accent or caution lighter
// than MaxIllusAccentL.
func IllustrationRules(th Theme) []string {
	var p []string
	ill := Illustration(th).Dark
	b := th.Dark
	surface := b.Get("surface")
	if t, i := Ratio(b.Get("ink"), surface), Ratio(ill.Get("illus-ink"), surface); t-i < MinIllusInkDimming {
		p = append(p, "in dark, illus-ink is "+f1(i)+":1 on the surface, only "+f1(t-i)+" below the text colour's "+f1(t)+":1, under the "+f1(MinIllusInkDimming)+" it must be dimmer")
	}
	sl, _, _ := LCH(surface)
	f1l, _, _ := LCH(ill.Get("illus-fill"))
	f2l, _, _ := LCH(ill.Get("illus-fill-2"))
	if !(sl < f1l && f1l < f2l) {
		p = append(p, "in dark, the fills must each be lighter than the one before, from the surface to illus-fill to illus-fill-2")
	}
	if f2l > 0.5 {
		p = append(p, "in dark, illus-fill-2 is brighter than a quiet fill should be")
	}
	for _, n := range []string{"illus-accent", "illus-caution"} {
		if l, _, _ := LCH(ill.Get(n)); l > MaxIllusAccentL+0.005 {
			p = append(p, "in dark, "+n+" is lighter than "+f1(MaxIllusAccentL))
		}
	}
	return p
}

func f1(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }
