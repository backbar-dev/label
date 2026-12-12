package tokens

import (
	"encoding/json"
	"os"
	"testing"
)

// The four directions decided on 7 December 2026 were built and measured
// with the Python reference (derive_tokens.py). The Go method must give
// exactly the same tokens, so that what the owner approved is what ships.
func TestMatchesReference(t *testing.T) {
	b, err := os.ReadFile("testdata/prototype-v4.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref map[string]struct {
		Params struct {
			Seeds         []string `json:"seeds"`
			Neutral       string   `json:"neutral"`
			NeutralChroma float64  `json:"neutral_chroma"`
			LightGround   float64  `json:"light_ground"`
			LightSurface2 float64  `json:"light_surface2"`
			DarkGround    float64  `json:"dark_ground"`
		} `json:"params"`
		Tokens map[string]map[string]string `json:"tokens"`
	}
	if err := json.Unmarshal(b, &ref); err != nil {
		t.Fatal(err)
	}
	for name, r := range ref {
		s := Seeds{Neutral: r.Params.Neutral, NeutralChroma: r.Params.NeutralChroma,
			LightGround: r.Params.LightGround, LightSurface2: r.Params.LightSurface2, DarkGround: r.Params.DarkGround}
		copy(s.Colours[:], r.Params.Seeds)
		th := Derive(s)
		for mode, set := range map[string]Set{"light": th.Light, "dark": th.Dark} {
			want := r.Tokens[mode]
			if len(set.Names) != len(want) {
				t.Errorf("%s %s: %d tokens, want %d", name, mode, len(set.Names), len(want))
			}
			for k, v := range want {
				if got := set.Get(k); got != v {
					t.Errorf("%s %s: %s is %s, want %s", name, mode, k, got, v)
				}
			}
		}
		for _, res := range Pairs(th) {
			if !res.OK() {
				t.Errorf("%s: %s", name, res)
			}
		}
		if n := len(Pairs(th)); n != 70 {
			t.Errorf("%s: %d pairs measured, want 35 in each mode", name, n)
		}
		for _, res := range Texture(th) {
			if !res.OK() {
				t.Errorf("%s: %s", name, res)
			}
		}
		for _, p := range Rules(th, s) {
			t.Errorf("%s: %s", name, p)
		}
	}
}

func TestRatioKnownValues(t *testing.T) {
	if r := Ratio("#000000", "#ffffff"); r < 20.99 || r > 21.01 {
		t.Errorf("black on white is %.3f", r)
	}
	if r := Ratio("#777777", "#ffffff"); r < 4.47 || r > 4.49 {
		t.Errorf("#777 on white is %.3f", r)
	}
}

func TestRoundTrip(t *testing.T) {
	for _, h := range []string{"#1b3a6b", "#f2c230", "#a3195b", "#ffffff", "#000000", "#7f7f7f"} {
		L, C, H := LCH(h)
		if got := FromLCH(L, C, H); got != h {
			t.Errorf("%s round-trips to %s", h, got)
		}
	}
}

func TestRulesCatchBadDark(t *testing.T) {
	th := Theme{Dark: Set{}}
	for _, k := range []string{"ground", "surface", "surface-2"} {
		th.Dark.put(k, "#000000")
	}
	th.Dark.put("ink", "#ffffff")
	for _, r := range Roles {
		th.Dark.put(r, "#ff0000")
		th.Dark.put(r+"-tint", "#00ff00")
	}
	s := Seeds{Colours: [5]string{"#ff0000", "#ff0000", "#ff0000", "#ff0000", "#ff0000"}}
	got := Rules(th, s)
	// black ground, white ink, flat surfaces, five glowing fills, five tints off hue
	if len(got) != 13 {
		t.Errorf("got %d problems, want 13: %v", len(got), got)
	}
}
