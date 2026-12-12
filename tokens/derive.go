package tokens

import "math"

// Roles are the five brand colours a version 2 pack seeds, in order.
var Roles = []string{"primary", "highlight", "accent-1", "accent-2", "accent-3"}

// Status are the state colours, the same for every pack, so that a red
// brand never reads as an error. Each mode takes its own tones of them.
var Status = []struct{ Name, Hex string }{
	{"success", "#1f7a4d"}, {"warning", "#a86a00"}, {"danger", "#b3261e"},
}

// MaxSignalChroma is the most OKLCH chroma a signal token may have in dark
// mode. A dark fill stays at 0.13 so that a large area does not glow; a
// signal colours only a thin mark, which can carry the seed's full colour.
const MaxSignalChroma = 0.18

// Seeds are what a pack declares about colour. Every token in both modes is
// derived from them.
type Seeds struct {
	// Colours holds the five role seeds as #rrggbb: primary, highlight and
	// three accents.
	Colours [5]string
	// Neutral is the colour whose hue tints the greys; NeutralChroma (0 to
	// 0.02) is how strongly.
	Neutral       string
	NeutralChroma float64
	// DarkNeutralChroma is the neutral chroma dark mode's ground, surfaces
	// and rules use (0 to 0.05). Zero takes NeutralChroma, so a pack that
	// does not set it derives exactly what it always has.
	DarkNeutralChroma float64
	// Signals adds the signal tokens: thin-mark colours for the highlight
	// and the three accents, with chroma up to MaxSignalChroma in dark.
	Signals bool
	// LightGround and LightSurface2 are the OKLCH lightness of the light
	// page and of the second surface; DarkGround that of the dark page.
	// Zero takes the defaults: 0.985, 0.965 and 0.20.
	LightGround, LightSurface2, DarkGround float64
	// MutedContrast is the contrast that muted text reaches against every
	// surface it sits on, from 5 to 7.5. Zero takes the floors: 5:1 in
	// light and 6:1 in dark. Dark mode never goes below its 6:1 floor.
	MutedContrast float64
	// Band is the light header band's colour; empty takes the primary.
	Band string
	// FooterSurface puts the footer on the second surface in light mode
	// instead of the band.
	FooterSurface bool
}

// Set is one mode's tokens, in the order they are written.
type Set struct {
	Names  []string
	Values map[string]string
}

func (s *Set) put(name, v string) {
	if s.Values == nil {
		s.Values = map[string]string{}
	}
	if _, ok := s.Values[name]; !ok {
		s.Names = append(s.Names, name)
	}
	s.Values[name] = v
}

// Get is a token's value, or "".
func (s Set) Get(name string) string { return s.Values[name] }

// Theme is a pack's tokens in both modes.
type Theme struct{ Light, Dark Set }

func or(v, d float64) float64 {
	if v == 0 {
		return d
	}
	return v
}

// Derive works out every colour token in light and in dark, as the table
// in principles.md sets out.
func Derive(p Seeds) Theme {
	seeds := map[string]string{}
	for i, r := range Roles {
		seeds[r] = p.Colours[i]
	}
	nseed := p.Neutral
	if nseed == "" {
		nseed = p.Colours[0]
	}
	nc := p.NeutralChroma
	var th Theme

	// Light.
	t := &th.Light
	t.put("ground", Tone(nseed, or(p.LightGround, 0.985), nc*0.6))
	t.put("surface", Tone(nseed, 1.0, nc*0.6))
	t.put("surface-2", Tone(nseed, or(p.LightSurface2, 0.965), nc*1.5))
	t.put("ink", Tone(nseed, 0.24, math.Max(nc*2.5, 0.02)))
	for _, r := range Roles {
		t.put(r+"-tint", Tone(seeds[r], 0.955, 0.035))
	}
	g := func(k string) string { return t.Values[k] }
	bgs := []string{g("ground"), g("surface"), g("surface-2"), g("primary-tint")}
	t.put("muted", solve(nseed, 0.62, nc*2.5, func(c string) bool { return allAtLeast(c, bgs, or(p.MutedContrast, MinMutedLight)) }, -0.01))
	t.put("rule", Tone(nseed, 0.89, nc*1.5))
	t.put("edge", solve(nseed, 0.72, nc*2.5, func(c string) bool {
		return allAtLeast(c, []string{g("ground"), g("surface"), g("surface-2")}, 3.0)
	}, -0.01))
	for _, r := range Roles {
		L0, C0, _ := LCH(seeds[r])
		if r == "highlight" {
			t.put(r, seeds[r])
		} else {
			// Darken in OKLCH until white text reaches 4.5:1, keeping hue.
			tint := g(r + "-tint")
			t.put(r, solve(seeds[r], math.Min(L0, 0.75), C0, func(c string) bool {
				return Ratio(c, "#ffffff") >= 4.6 && Ratio(c, g("ground")) >= 4.6 && Ratio(c, tint) >= 4.6
			}, -0.01))
		}
		if Ratio(g(r), "#ffffff") >= Ratio(g(r), g("ink")) {
			t.put("on-"+r, "#ffffff")
		} else {
			t.put("on-"+r, g("ink"))
		}
	}
	pl, _, _ := LCH(g("primary"))
	t.put("primary-deep", Tone(seeds["primary"], pl-0.12, 0.2))
	if Ratio(g("primary"), g("surface")) >= 4.5 {
		t.put("link", g("primary"))
	} else {
		t.put("link", g("ink"))
	}
	for _, s := range Status {
		t.put(s.Name, s.Hex)
		t.put(s.Name+"-ink", Tone(s.Hex, 0.36, 0.09))
		t.put(s.Name+"-tint", Tone(s.Hex, 0.955, 0.035))
	}
	t.put("on-danger", "#ffffff")
	if p.Band != "" {
		t.put("band", p.Band)
	} else {
		t.put("band", g("primary"))
	}
	t.put("on-band", whiteOr(g("band"), g("ink")))
	if p.FooterSurface {
		t.put("footer", g("surface-2"))
	} else {
		t.put("footer", g("band"))
	}
	t.put("on-footer", whiteOr(g("footer"), g("ink")))
	if p.Signals {
		for _, r := range Roles[1:] {
			L0, C0, _ := LCH(seeds[r])
			t.put("signal-"+r, solve(seeds[r], math.Min(L0, 0.75), C0, func(c string) bool {
				return allAtLeast(c, []string{g("ground"), g("surface"), g("surface-2")}, 3.05)
			}, -0.01))
		}
	}
	t.put("focus", g("ink"))
	t.put("focus-halo", g("highlight"))
	t.put("shadow", g("ink"))

	// Dark: elevation by lightness, tones of the same hues.
	d := &th.Dark
	dg := func(k string) string { return d.Values[k] }
	gr := or(p.DarkGround, 0.2)
	// Warm neutrals (hue 20 to 100) read as brown at low lightness, so
	// their dark chroma is capped harder.
	if p.DarkNeutralChroma > 0 {
		nc = p.DarkNeutralChroma
	}
	if _, _, nh := LCH(nseed); nh >= 20 && nh <= 100 {
		nc = math.Min(nc, 0.005)
	}
	d.put("ground", Tone(nseed, gr, nc*1.3))
	d.put("surface", Tone(nseed, gr+0.04, nc*1.3))
	d.put("surface-2", Tone(nseed, gr+0.08, nc*1.5))
	d.put("ink", Tone(nseed, 0.93, math.Min(nc, 0.012)))
	for _, r := range Roles {
		d.put(r+"-tint", Tone(seeds[r], gr+0.11, 0.045))
	}
	dbgs := []string{dg("ground"), dg("surface"), dg("surface-2"), dg("primary-tint")}
	d.put("muted", solve(nseed, 0.66, nc*2, func(c string) bool { return allAtLeast(c, dbgs, math.Max(p.MutedContrast, MinMutedDark)) }, 0.01))
	d.put("rule", Tone(nseed, gr+0.14, nc*1.5))
	d.put("edge", solve(nseed, 0.5, nc*2, func(c string) bool {
		return allAtLeast(c, []string{dg("ground"), dg("surface"), dg("surface-2")}, 3.0)
	}, 0.01))
	for _, r := range Roles {
		// Light enough for dark text on it, and 3:1 against the panels.
		d.put(r, solve(seeds[r], 0.78, 0.11, func(c string) bool {
			return Ratio(c, dg("ground")) >= 4.6 && Ratio(c, dg("surface-2")) >= 3.0
		}, 0.01))
		d.put("on-"+r, Tone(seeds[r], 0.2, 0.04))
		if Ratio(dg(r), dg("on-"+r)) < 4.6 {
			d.put("on-"+r, dg("ground"))
		}
	}
	dl, _, _ := LCH(dg("primary"))
	d.put("primary-deep", Tone(seeds["primary"], dl-0.2, 0.1))
	d.put("link", dg("primary"))
	for _, s := range Status {
		d.put(s.Name, Tone(s.Hex, 0.76, 0.13))
		d.put(s.Name+"-ink", Tone(s.Hex, 0.88, 0.06))
		d.put(s.Name+"-tint", Tone(s.Hex, gr+0.09, 0.05))
	}
	d.put("on-danger", Tone(Status[2].Hex, 0.2, 0.04))
	bandSeed := p.Colours[0]
	if p.Band != "" {
		bandSeed = p.Band
	}
	d.put("band", Tone(bandSeed, gr+0.08, 0.04))
	d.put("on-band", dg("ink"))
	d.put("footer", dg("surface"))
	d.put("on-footer", dg("ink"))
	if p.Signals {
		for _, r := range Roles[1:] {
			L0, C0, _ := LCH(seeds[r])
			d.put("signal-"+r, solve(seeds[r], L0, math.Min(C0, MaxSignalChroma), func(c string) bool {
				return allAtLeast(c, []string{dg("ground"), dg("surface"), dg("surface-2")}, 3.05)
			}, 0.01))
		}
	}
	d.put("focus", dg("ink"))
	d.put("focus-halo", dg("highlight"))
	d.put("shadow", Tone(nseed, 0.1, nc))
	return th
}

func allAtLeast(c string, bgs []string, min float64) bool {
	for _, b := range bgs {
		if Ratio(c, b) < min {
			return false
		}
	}
	return true
}

func whiteOr(bg, ink string) string {
	if Ratio(bg, "#ffffff") >= 4.5 {
		return "#ffffff"
	}
	return ink
}
