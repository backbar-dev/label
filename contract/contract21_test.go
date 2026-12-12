package contract_test

import (
	"strings"
	"testing"
	"testing/fstest"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/tokens"
)

// The contract 2.1 fields are all optional: a pack that sets none of them
// derives exactly the colours it always did.
func TestContract21FieldsAreOptional(t *testing.T) {
	m := v2Module(t)
	v, err := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	if err != nil {
		t.Fatal(err)
	}
	css := string(contract.SiteCSS(v))
	for _, s := range []string{"signal-", "targets"} {
		if strings.Contains(css, s) {
			t.Errorf("a pack without the 2.1 fields writes %q", s)
		}
	}
	if contract.DriftReport(v) != "" {
		t.Error("a pack without targets has a drift report")
	}
}

func with21(t *testing.T, extra string) fstest.MapFS {
	m := v2Module(t)
	edit(m, "brands/acme/brand.yaml", "light_ground: 0.975", "light_ground: 0.975\n  "+extra)
	regenerate(t, m)
	return m
}

func TestDarkNeutralChromaChangesOnlyDark(t *testing.T) {
	base := v2Module(t)
	edit(base, "brands/acme/brand.yaml", `neutral: "#765d39"`, `neutral: "#3b4a63"`)
	b, _ := brands.ParseV2(base["brands/acme/brand.yaml"].Data)
	m := with21(t, "dark_neutral_chroma: 0.04")
	edit(m, "brands/acme/brand.yaml", `neutral: "#765d39"`, `neutral: "#3b4a63"`)
	regenerate(t, m)
	v, err := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	if err != nil {
		t.Fatal(err)
	}
	a, c := tokens.Derive(contract.Seeds(b)), tokens.Derive(contract.Seeds(v))
	for _, n := range a.Light.Names {
		if a.Light.Get(n) != c.Light.Get(n) {
			t.Errorf("light %s changed from %s to %s", n, a.Light.Get(n), c.Light.Get(n))
		}
	}
	if a.Dark.Get("ground") == c.Dark.Get("ground") {
		t.Error("dark_neutral_chroma left the dark ground alone")
	}
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	edit(m, "brands/acme/brand.yaml", "dark_neutral_chroma: 0.04", "dark_neutral_chroma: 0.09")
	var all []string
	for _, p := range contract.Module(m) {
		all = append(all, p.String())
	}
	if !strings.Contains(strings.Join(all, "\n"), "colour.dark_neutral_chroma") {
		t.Errorf("0.09 was accepted: %v", all)
	}
}

func TestSignalsKeepThreeToOneAndMayBeMoreSaturatedThanFills(t *testing.T) {
	m := with21(t, "signals: true")
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	v, _ := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	th := tokens.Derive(contract.Seeds(v))
	for mode, s := range map[string]tokens.Set{"light": th.Light, "dark": th.Dark} {
		for _, r := range tokens.Roles[1:] {
			sig := s.Get("signal-" + r)
			if sig == "" {
				t.Fatalf("%s has no signal-%s", mode, r)
			}
			for _, bg := range []string{"ground", "surface", "surface-2"} {
				if x := tokens.Ratio(sig, s.Get(bg)); x < 3 {
					t.Errorf("%s signal-%s on %s is %.2f:1", mode, r, bg, x)
				}
			}
			if _, C, _ := tokens.LCH(sig); mode == "dark" && C > tokens.MaxSignalChroma+0.002 {
				t.Errorf("dark signal-%s has chroma %.3f", r, C)
			}
		}
	}
	if !strings.Contains(string(contract.SiteCSS(v)), "--brand-signal-highlight:") {
		t.Error("brand.css has no --brand-signal-highlight")
	}
}

func TestTargetsReportAndNeverFail(t *testing.T) {
	m := with21(t, "targets:\n    dark_ground: \"#ff0000\"\n    light_ink: \"#1a1f29\"\n    nonsense: \"#000000\"")
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	v, _ := brands.ParseV2(m["brands/acme/brand.yaml"].Data)
	r := contract.DriftReport(v)
	if !strings.Contains(r, "dark_ground") || !strings.Contains(r, "DRIFT") || !strings.Contains(r, "colour.dark_ground") {
		t.Errorf("drift report does not name the field behind the drift:\n%s", r)
	}
	if !strings.Contains(r, "not a role") {
		t.Errorf("an unknown role is not reported:\n%s", r)
	}
}

func TestFigureAndBodyFontRegistry(t *testing.T) {
	if f, ok := contract.Vetted("Atkinson Hyperlegible Next"); !ok || !f.Body || f.Figures {
		t.Errorf("Atkinson Hyperlegible Next is %+v", f)
	}
	if f, ok := contract.Vetted("IBM Plex Mono"); !ok || !f.Figures || f.Body {
		t.Errorf("IBM Plex Mono is %+v", f)
	}
	for _, f := range contract.VettedFonts {
		if f.Note == "" {
			t.Errorf("%s has no note on how it meets the criteria", f.Family)
		}
	}
	// Exercise the exception policy with a test-only registration. The
	// shipped packs use body faces whose glyphs are distinct.
	original, originalBodies := contract.VettedFonts, contract.BodyFonts
	t.Cleanup(func() { contract.VettedFonts, contract.BodyFonts = original, originalBodies })
	contract.VettedFonts = append(append([]contract.VettedFont{}, original...), contract.VettedFont{Family: "Fixture Sans", Body: true})
	contract.BodyFonts = append(append([]string{}, originalBodies...), "Fixture Sans")
	m := v2Module(t)
	edit(m, "brands/acme/brand.yaml", "body: Atkinson Hyperlegible Next", "body: Fixture Sans")
	regenerate(t, m)
	var all []string
	for _, p := range contract.Module(m) {
		all = append(all, p.String())
	}
	if !strings.Contains(strings.Join(all, "\n"), "must name a figures face") {
		t.Errorf("A body face with ambiguous glyphs and no figures face passed: %v", all)
	}
}

func TestOptionalSVGsFollowTheSafetyRules(t *testing.T) {
	m := v2Module(t)
	m["brands/acme/mark.svg"] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0H10"/></svg>`)}
	m["brands/acme/logo-dark.svg"] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0H10"/></svg>`)}
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
	m["brands/acme/mark.svg"] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><script>x()</script></svg>`)}
	var all []string
	for _, p := range contract.Module(m) {
		all = append(all, p.String())
	}
	if !strings.Contains(strings.Join(all, "\n"), "mark.svg") {
		t.Errorf("an unsafe mark.svg passed: %v", all)
	}
}
