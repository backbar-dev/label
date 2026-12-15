package tokens

import (
	"fmt"
	"strconv"
)

// TileCount is the number of tile colours a version 2 pack provides.
const TileCount = 6

// MinTileHueDistance is the least OKLCH hue distance, in degrees, between any
// tile colour and any status colour (the danger, warning and success hues).
// A tile marks an app by its letters and never states a condition, so it keeps
// away from the three hues that do.
const MinTileHueDistance = 45.0

// tileHues are the tile colours' OKLCH hues. The status hues are 29 (danger),
// 70 (warning) and 157 (success), so the tiles use the arc from 205 to 340,
// which keeps at least 48 degrees from every one of them.
var tileHues = [TileCount]float64{205, 232, 259, 286, 313, 340}

// Tile lightness. Neighbouring hues alternate between two lightnesses, so
// that two tiles side by side differ by more than 27 degrees of hue. In light,
// the fill is deep and the ink is white. In dark, the fill is soft and the
// ink is dark. Chroma stays at 0.10, under the 0.13 that would glow in dark.
var (
	tileLightL = [2]float64{0.44, 0.54}
	tileDarkL  = [2]float64{0.80, 0.70}
)

const tileChroma = 0.10

// Tiles derives the tile fills and the ink for their letters, in light and in
// dark, as the tokens tile-1 to tile-6 and tile-1-ink to tile-6-ink. They do
// not depend on a pack's seeds, so every pack gets the same six, and no seed
// can bring a tile close to a status colour.
func Tiles() Theme {
	var th Theme
	for i, h := range tileHues {
		n := "tile-" + strconv.Itoa(i+1)
		// Light: the deepest tone that keeps white ink at 4.6:1 or better.
		fill := FromLCH(tileLightL[i%2], tileChroma, h)
		for L := tileLightL[i%2]; Ratio(fill, "#ffffff") < 4.6 && L > 0.2; {
			L -= 0.01
			fill = FromLCH(L, tileChroma, h)
		}
		th.Light.put(n, fill)
		th.Light.put(n+"-ink", "#ffffff")
		// Dark: the softest tone that keeps dark ink at 4.6:1 or better.
		ink := FromLCH(0.2, 0.04, h)
		fill = FromLCH(tileDarkL[i%2], tileChroma, h)
		for L := tileDarkL[i%2]; Ratio(fill, ink) < 4.6 && L < 0.95; {
			L += 0.01
			fill = FromLCH(L, tileChroma, h)
		}
		th.Dark.put(n, fill)
		th.Dark.put(n+"-ink", ink)
	}
	return th
}

// TileResults measures each tile's ink on its fill in both modes. Each reaches
// the 4.5:1 floor for text.
func TileResults(th Theme) []Result {
	var out []Result
	for _, m := range []struct {
		name string
		set  Set
	}{{"light", th.Light}, {"dark", th.Dark}} {
		for i := 1; i <= TileCount; i++ {
			n := "tile-" + strconv.Itoa(i)
			fg, bg := m.set.Get(n+"-ink"), m.set.Get(n)
			out = append(out, Result{m.name, "text", n + "-ink", n, fg, bg, Ratio(fg, bg), MinText, APCA(fg, bg)})
		}
	}
	return out
}

// TileRules reports each tile colour, in either mode, whose OKLCH hue lies
// closer than MinTileHueDistance to the danger, warning or success hue.
func TileRules(th Theme) []string { return tileHueProblems(th, Status) }

func tileHueProblems(th Theme, status []struct{ Name, Hex string }) []string {
	var p []string
	for _, m := range []struct {
		name string
		set  Set
	}{{"light", th.Light}, {"dark", th.Dark}} {
		for i := 1; i <= TileCount; i++ {
			n := "tile-" + strconv.Itoa(i)
			_, _, h := LCH(m.set.Get(n))
			for _, s := range status {
				_, _, sh := LCH(s.Hex)
				if d := hueDiff(h, sh); d < MinTileHueDistance {
					p = append(p, fmt.Sprintf("in %s, %s %s has hue %.1f°, only %.1f° from the %s hue %.1f°, under the %.0f° minimum", m.name, n, m.set.Get(n), h, d, s.Name, sh, MinTileHueDistance))
				}
			}
		}
	}
	return p
}
