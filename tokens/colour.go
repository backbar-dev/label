// Package tokens derives a version 2 brand pack's colours, in light and in
// dark, from the pack's seed colours, and checks every pair the templates
// draw. It is the Go form of the reference method in the Backbar design
// documents (derive_tokens.py): every token is a tone of a seed, with the
// seed's OKLCH hue kept, its lightness set to a fixed step for its role, and
// its chroma capped for the role and pulled into the sRGB gamut. Nothing is
// mixed in sRGB, which is what turned the old dark tints brown and olive.
//
// Version 1 packs never pass through this package: their colours are
// written by hand and read as they are.
package tokens

import (
	"fmt"
	"math"
	"strconv"
)

// rgb is a colour with channels from 0 to 1.
type rgb [3]float64

func hexRGB(h string) rgb {
	var c rgb
	if len(h) == 7 && h[0] == '#' {
		h = h[1:]
	}
	if len(h) != 6 {
		// Not a colour: the contract reports it, and the method reads it as
		// black rather than stopping.
		return c
	}
	for i := range 3 {
		n, _ := strconv.ParseUint(h[i*2:i*2+2], 16, 8)
		c[i] = float64(n) / 255
	}
	return c
}

func (c rgb) hex() string {
	var b [3]int
	for i, v := range c {
		n := math.RoundToEven(snap(v*255, 1e6))
		b[i] = int(math.Max(0, math.Min(255, n)))
	}
	return fmt.Sprintf("#%02x%02x%02x", b[0], b[1], b[2])
}

func lin(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func gam(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return float64(1.055*math.Pow(v, 1/2.4)) - 0.055
}

// The colour maths must give the same answer on every machine, so that a
// brand.css written on an arm64 Mac matches the one CI writes on amd64. Go
// lets arm64 fuse a multiply and an add into one instruction that rounds
// once instead of twice, and the tiny difference can tip a channel across
// a rounding boundary. Two rules keep the result the same everywhere:
// every product that feeds an addition goes through dot3 or an explicit
// float64 conversion, which the Go specification says prevents fusion; and
// every value that is rounded or compared at a threshold is first snapped
// to a fixed grid by snap, which absorbs the last-bit differences left in
// the standard library's Pow, Cbrt, Sin, Cos and Atan2.

// dot3 is w0*x0 + w1*x1 + w2*x2 with each product rounded on its own.
func dot3(w0, x0, w1, x1, w2, x2 float64) float64 {
	return float64(w0*x0) + float64(w1*x1) + float64(w2*x2)
}

// snap rounds v to the nearest multiple of 1/scale.
func snap(v, scale float64) float64 { return math.Round(v*scale) / scale }

func toOklab(c rgb) (L, a, b float64) {
	r, g, bl := lin(c[0]), lin(c[1]), lin(c[2])
	l := dot3(0.4122214708, r, 0.5363325363, g, 0.0514459929, bl)
	m := dot3(0.2119034982, r, 0.6806995451, g, 0.1073969566, bl)
	s := dot3(0.0883024619, r, 0.2817188376, g, 0.6299787005, bl)
	l, m, s = math.Cbrt(l), math.Cbrt(m), math.Cbrt(s)
	return dot3(0.2104542553, l, 0.7936177850, m, -0.0040720468, s),
		dot3(1.9779984951, l, -2.4285922050, m, 0.4505937099, s),
		dot3(0.0259040371, l, 0.7827717662, m, -0.8086757660, s)
}

func oklabLinear(L, a, b float64) [3]float64 {
	l := math.Pow(L+float64(0.3963377774*a)+float64(0.2158037573*b), 3)
	m := math.Pow(L-float64(0.1055613458*a)-float64(0.0638541728*b), 3)
	s := math.Pow(L-float64(0.0894841775*a)-float64(1.2914855480*b), 3)
	return [3]float64{
		dot3(4.0767416621, l, -3.3077115913, m, 0.2309699292, s),
		dot3(-1.2684380046, l, 2.6097574011, m, -0.3413193965, s),
		dot3(-0.0041960863, l, -0.7034186147, m, 1.7076147010, s),
	}
}

// LCH is a #rrggbb colour's OKLCH lightness, chroma and hue in degrees.
func LCH(hex string) (L, C, H float64) {
	L, a, b := toOklab(hexRGB(hex))
	C = math.Hypot(a, b)
	H = math.Mod(math.Atan2(b, a)*180/math.Pi, 360)
	if H < 0 {
		H += 360
	}
	return L, C, H
}

// FromLCH turns OKLCH into #rrggbb, reducing the chroma until the colour
// lies inside sRGB.
func FromLCH(L, C, H float64) string {
	for range 60 {
		a, b := C*math.Cos(H*math.Pi/180), C*math.Sin(H*math.Pi/180)
		v := oklabLinear(L, a, b)
		if inGamut(v) {
			return rgb{gam(clamp01(v[0])), gam(clamp01(v[1])), gam(clamp01(v[2]))}.hex()
		}
		C *= 0.94
	}
	v := oklabLinear(L, 0, 0)
	return rgb{gam(clamp01(v[0])), gam(clamp01(v[1])), gam(clamp01(v[2]))}.hex()
}

func inGamut(v [3]float64) bool {
	for _, x := range v {
		if x < -1e-4 || x > 1+1e-4 {
			return false
		}
	}
	return true
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// Tone is the seed's hue at lightness L, with its chroma capped at cmax.
func Tone(seed string, L, cmax float64) string {
	_, C, H := LCH(seed)
	return FromLCH(L, math.Min(C, cmax), H)
}

// Mix mixes a into b in OKLab, as CSS color-mix(in oklab, a p, b) does:
// p is a's share, from 0 to 1.
func Mix(a string, p float64, b string) string {
	La, aa, ba := toOklab(hexRGB(a))
	Lb, ab, bb := toOklab(hexRGB(b))
	v := oklabLinear(float64(La*p)+float64(Lb*(1-p)), float64(aa*p)+float64(ab*(1-p)), float64(ba*p)+float64(bb*(1-p)))
	return rgb{gam(clamp01(v[0])), gam(clamp01(v[1])), gam(clamp01(v[2]))}.hex()
}

// Luminance is WCAG 2's relative luminance of a #rrggbb colour.
func Luminance(hex string) float64 {
	c := hexRGB(hex)
	return snap(dot3(0.2126, lin(c[0]), 0.7152, lin(c[1]), 0.0722, lin(c[2])), 1e12)
}

// Ratio is WCAG 2's contrast ratio between two #rrggbb colours.
func Ratio(a, b string) float64 {
	x, y := Luminance(a), Luminance(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

// APCA is the APCA-W3 0.0.98G-4g lightness contrast, as an absolute Lc
// value. It is recorded for information; WCAG 2's ratio is the rule.
func APCA(text, bg string) float64 {
	y := func(h string) float64 {
		c := hexRGB(h)
		return dot3(0.2126729, math.Pow(c[0], 2.4), 0.7151522, math.Pow(c[1], 2.4), 0.0721750, math.Pow(c[2], 2.4))
	}
	clampY := func(v float64) float64 {
		if v > 0.022 {
			return v
		}
		return v + math.Pow(0.022-v, 1.414)
	}
	yt, yb := clampY(y(text)), clampY(y(bg))
	var lc float64
	if yb > yt {
		s := (math.Pow(yb, 0.56) - math.Pow(yt, 0.57)) * 1.14
		if s >= 0.1 {
			lc = s - 0.027
		}
	} else {
		s := (math.Pow(yb, 0.65) - math.Pow(yt, 0.62)) * 1.14
		if s <= -0.1 {
			lc = s + 0.027
		}
	}
	return math.Abs(lc * 100)
}

// solve moves a tone's lightness by step from start until ok holds, and
// returns the tone (the last one tried when none passes).
func solve(seed string, start, cmax float64, ok func(string) bool, step float64) string {
	L := start
	n := int(0.6 / math.Abs(step))
	for range n {
		c := Tone(seed, L, cmax)
		if ok(c) {
			return c
		}
		L += step
	}
	return Tone(seed, L, cmax)
}
