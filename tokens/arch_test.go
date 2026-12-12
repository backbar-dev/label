package tokens

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
)

// The colour maths must give the same brand.css on every architecture
// (colour.go explains why). CI runs this test on amd64 and on arm64, so a
// change that lets arm64 fuse a multiply and an add, or that rounds a value
// the standard library may compute a bit differently, fails one of them.

// archDigest is the SHA-256 of every token, contrast ratio and lightness
// derived from a fixed set of random seeds. It changes only when the colour
// method changes, and then it must be updated on purpose.
const archDigest = "b6123b6f998fee4110e196a6cedbb0747127689a3697be365899cbc753c7aec3"

func TestDeriveIsTheSameOnEveryArchitecture(t *testing.T) {
	r := rand.New(rand.NewPCG(20261207, 2))
	hex := func() string { return fmt.Sprintf("#%06x", r.IntN(1<<24)) }
	h := sha256.New()
	for range 300 {
		var s Seeds
		for i := range s.Colours {
			s.Colours[i] = hex()
		}
		s.Neutral = hex()
		s.NeutralChroma = float64(r.IntN(21)) / 1000
		th := Derive(s)
		for _, set := range []Set{th.Light, th.Dark} {
			for _, n := range set.Names {
				v := set.Get(n)
				L, C, H := LCH(v)
				fmt.Fprintf(h, "%s %s %.4f %.4f %.2f\n", n, v, L, C, H)
			}
		}
		for _, p := range Pairs(th) {
			fmt.Fprintf(h, "%s %.9f\n", p, p.Ratio)
		}
		fmt.Fprintln(h, Mix(s.Colours[0], 0.35, s.Colours[1]), Rules(th, s))
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != archDigest {
		t.Fatalf("the derived tokens' digest is %s, want %s", got, archDigest)
	}
}
