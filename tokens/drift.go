package tokens

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// DriftThreshold is the OKLab distance, times 100, beyond which a derived
// colour is reported as drifting from its target. About 2 is the smallest
// difference most people notice side by side.
const DriftThreshold = 2.0

// DriftLine is one target compared with the colour the pack derives for it.
type DriftLine struct {
	Role, Target, Derived string
	DeltaE                float64
	Drifts                bool
	// Cause names the limit or field behind the difference, or says why the
	// role could not be compared.
	Cause string
}

// DeltaE is the distance between two #rrggbb colours in OKLab, times 100.
func DeltaE(a, b string) float64 {
	La, aa, ba := toOklab(hexRGB(a))
	Lb, ab, bb := toOklab(hexRGB(b))
	return 100 * math.Sqrt(math.Pow(La-Lb, 2)+math.Pow(aa-ab, 2)+math.Pow(ba-bb, 2))
}

// splitRole reads a target's key, such as dark_ground, light_ink or
// highlight_dark, as a mode and a token name.
func splitRole(key string) (mode, token string, ok bool) {
	parts := strings.Split(key, "_")
	switch {
	case len(parts) > 1 && (parts[0] == "light" || parts[0] == "dark"):
		return parts[0], strings.Join(parts[1:], "-"), true
	case len(parts) > 1 && (parts[len(parts)-1] == "light" || parts[len(parts)-1] == "dark"):
		return parts[len(parts)-1], strings.Join(parts[:len(parts)-1], "-"), true
	}
	return "", "", false
}

// Drift compares each target with the pack's derived colour and reports the
// distance. It only reports: nothing here fails a build.
func Drift(th Theme, targets map[string]string) []DriftLine {
	keys := make([]string, 0, len(targets))
	for k := range targets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []DriftLine
	for _, k := range keys {
		t := strings.ToLower(targets[k])
		line := DriftLine{Role: k, Target: t}
		mode, token, ok := splitRole(k)
		if !ok {
			line.Cause = "not a role: name it like dark_ground, light_ink or highlight_dark"
			out = append(out, line)
			continue
		}
		set := th.Light
		if mode == "dark" {
			set = th.Dark
		}
		line.Derived = set.Get(token)
		if line.Derived == "" {
			line.Cause = fmt.Sprintf("the pack derives no %s token in %s", token, mode)
			out = append(out, line)
			continue
		}
		line.DeltaE = DeltaE(t, line.Derived)
		line.Drifts = line.DeltaE > DriftThreshold
		if line.Drifts {
			line.Cause = driftCause(mode, token, t, line.Derived)
		}
		out = append(out, line)
	}
	return out
}

func driftCause(mode, token, target, derived string) string {
	tL, tC, tH := LCH(target)
	dL, dC, dH := LCH(derived)
	var why []string
	neutral := map[string]bool{"ground": true, "surface": true, "surface-2": true, "rule": true, "edge": true, "ink": true, "muted": true, "shadow": true}
	signal := strings.HasPrefix(token, "signal-")
	fill := token == "highlight" || strings.HasPrefix(token, "accent-") || token == "primary"
	if math.Abs(dL-tL) > 0.01 {
		dir := "lighter"
		if dL < tL {
			dir = "darker"
		}
		var limit string
		switch {
		case neutral[token] && mode == "dark" && token == "ground":
			limit = "colour.dark_ground sets the ground's lightness (0.17 to 0.24)"
		case neutral[token] && mode == "dark" && (token == "surface" || token == "surface-2"):
			limit = "the surface steps up from the ground by a fixed 0.04 (0.08 for surface-2) of lightness, set by colour.dark_ground"
		case neutral[token] && mode == "dark":
			limit = "dark " + token + " takes a fixed lightness step, or the lightness its contrast floor needs"
		case neutral[token] && token == "ground":
			limit = "colour.light_ground sets the light ground's lightness (0.95 to 1)"
		case neutral[token] && token == "surface-2":
			limit = "colour.light_surface_2 sets its lightness (0.93 to 0.98)"
		case neutral[token] && token == "ink":
			limit = "light ink has a fixed OKLCH lightness of 0.24"
		case neutral[token]:
			limit = "its lightness is a fixed step, or what its contrast floor needs"
		case signal:
			limit = "a signal is moved only as far as 3:1 on the ground and both surfaces needs"
		case fill && mode == "dark":
			limit = "a dark fill is solved to the lightness that gives 4.6:1 on the ground and 3:1 on surface-2"
		case fill:
			limit = "a light fill is darkened until white text on it reaches 4.5:1 (the highlight keeps its seed)"
		default:
			limit = "its lightness is fixed by the method"
		}
		why = append(why, fmt.Sprintf("the derived colour is %.3f %s in OKLCH lightness: %s", math.Abs(dL-tL), dir, limit))
	}
	if math.Abs(dC-tC) > 0.008 {
		dir := "more"
		if dC < tC {
			dir = "less"
		}
		var limit string
		switch {
		case neutral[token] && mode == "dark":
			limit = "dark neutral chroma is colour.dark_neutral_chroma (colour.neutral_chroma when unset), at most the colour.neutral seed's own"
		case neutral[token]:
			limit = "neutral chroma is colour.neutral_chroma (0 to 0.02) times a fixed factor, at most the colour.neutral seed's own"
		case signal && mode == "dark":
			limit = fmt.Sprintf("a dark signal's chroma is capped at %.2f", MaxSignalChroma)
		case fill && mode == "dark":
			limit = "a dark fill's chroma is capped at 0.13, so that a large area does not glow (a signal token takes up to 0.18)"
		default:
			limit = "chroma is capped by the seed's own chroma and the sRGB gamut"
		}
		why = append(why, fmt.Sprintf("it has %.3f %s chroma: %s", math.Abs(dC-tC), dir, limit))
	}
	if tC > 0.01 && dC > 0.01 && hueDiff(tH, dH) > 3 {
		src := "the seed's hue"
		if neutral[token] {
			src = "colour.neutral's hue"
		}
		why = append(why, fmt.Sprintf("its hue is %.1f° away: the hue comes from %s", hueDiff(tH, dH), src))
	}
	if len(why) == 0 {
		return "the colour is within gamut rounding of the method's value for this role"
	}
	return strings.Join(why, "; ")
}

// DriftReport formats the lines for a person to read.
func DriftReport(lines []DriftLine) string {
	var b strings.Builder
	for _, l := range lines {
		switch {
		case l.Derived == "":
			fmt.Fprintf(&b, "  %-22s target %s: %s\n", l.Role, l.Target, l.Cause)
		case l.Drifts:
			fmt.Fprintf(&b, "  %-22s target %s derived %s  dE %5.1f  DRIFT: %s\n", l.Role, l.Target, l.Derived, l.DeltaE, l.Cause)
		default:
			fmt.Fprintf(&b, "  %-22s target %s derived %s  dE %5.1f  ok\n", l.Role, l.Target, l.Derived, l.DeltaE)
		}
	}
	return b.String()
}
