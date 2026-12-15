package tokens

import (
	"strings"
	"testing"
)

// Every tile colour keeps its distance from the danger, warning and success
// hues, in light and in dark, and its letters read on it.
func TestTilesAvoidTheStatusHuesAndReadWell(t *testing.T) {
	th := Tiles()
	for _, msg := range TileRules(th) {
		t.Error(msg)
	}
	for _, r := range TileResults(th) {
		if !r.OK() {
			t.Error(r)
		}
	}
	if got := len(TileResults(th)); got != 2*TileCount {
		t.Errorf("%d tile pairs measured, want %d", got, 2*TileCount)
	}
	for _, set := range []Set{th.Light, th.Dark} {
		seen := map[string]bool{}
		for i := 1; i <= TileCount; i++ {
			v := set.Get("tile-" + string(rune('0'+i)))
			if v == "" || seen[v] {
				t.Errorf("tile-%d is %q, which is empty or repeats an earlier tile", i, v)
			}
			seen[v] = true
		}
	}
}

// The check is held to a planted fault: a tile on the success hue, and a tile
// whose ink does not read.
func TestTileChecksFindPlantedFaults(t *testing.T) {
	bad := Tiles()
	bad.Light.Values["tile-1"] = Status[0].Hex // the success colour itself
	got := strings.Join(tileHueProblems(bad, Status), "\n")
	if !strings.Contains(got, "tile-1") || !strings.Contains(got, "success") {
		t.Errorf("a tile on the success hue was not reported: %q", got)
	}
	bad = Tiles()
	bad.Dark.Values["tile-2-ink"] = bad.Dark.Get("tile-2")
	var failed int
	for _, r := range TileResults(bad) {
		if !r.OK() {
			failed++
		}
	}
	if failed != 1 {
		t.Errorf("%d tile pairs fail, want exactly the one planted", failed)
	}
}
