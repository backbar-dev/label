package appbrand

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/tokens"
)

// Every version 2 pack in the kit generates light and dark tokens, every
// pair of which meets its floor, with its faces and their licences copied.
func TestV2PacksGenerate(t *testing.T) {
	n := 0
	for _, name := range brands.Names() {
		packFS := kitPack(t, name)
		v, ok, err := packV2(packFS)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			continue
		}
		n++
		out, err := generateFixture(t, packYAML(name), packFS)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		css := string(out.CSS)
		if !strings.Contains(css, "color-scheme: light dark;") || !strings.Contains(css, "@media (prefers-color-scheme: dark)") {
			t.Errorf("%s: brand.css does not follow the device into dark mode", name)
		}
		light, dark := splitModes(css)
		th := tokens.Theme{Light: setOf(light), Dark: setOf(dark)}
		for _, r := range tokens.Pairs(th) {
			if !r.OK() {
				t.Errorf("%s: %s", name, r)
			}
		}
		for _, fam := range []string{v.Type.Heading, v.Type.Body, v.Type.Figures} {
			if fam != "" && !strings.Contains(css, `font-family: "`+fam+`"`) {
				t.Errorf("%s: no @font-face for %s", name, fam)
			}
		}
		var fonts, lics int
		for p := range out.Files {
			if strings.HasSuffix(p, ".woff2") {
				fonts++
			} else if strings.HasSuffix(p, ".txt") {
				lics++
			}
		}
		if fonts == 0 || fonts != lics {
			t.Errorf("%s: %d fonts and %d licences copied", name, fonts, lics)
		}
		for _, tok := range []string{"--brand-radius-m", "--brand-control-h", "--brand-dur-med", "--brand-text-body"} {
			if !strings.Contains(css, tok+":") {
				t.Errorf("%s: %s is missing", name, tok)
			}
		}
		// dark_mode: false in brand.yaml keeps a version 2 app light.
		off, err := generateFixture(t, append(packYAML(name), []byte("dark_mode: false\n")...), packFS)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(off.CSS), "prefers-color-scheme") || !strings.Contains(string(off.CSS), "color-scheme: light;") {
			t.Errorf("%s: dark_mode: false did not keep the app light", name)
		}
	}
	if n != 7 {
		t.Errorf("%d version 2 packs in the kit, want 7", n)
	}
}

var tokRe = regexp.MustCompile(`--brand-([a-z0-9-]+):\s*(#[0-9a-f]{6});`)

func splitModes(css string) (light, dark string) {
	light, dark, _ = strings.Cut(css, "@media (prefers-color-scheme: dark)")
	return light, dark
}

func setOf(src string) tokens.Set {
	s := tokens.Set{Values: map[string]string{}}
	for _, m := range tokRe.FindAllStringSubmatch(src, -1) {
		s.Names = append(s.Names, m[1])
		s.Values[m[1]] = m[2]
	}
	return s
}

// Source fonts live in separate folders but app fonts share fonts/pack.
// Catch collisions before preload paths or CSS can point at a different face.
func TestAppFontDestinations(t *testing.T) {
	for _, tc := range []struct {
		family, file, licence string
		conflict              bool
	}{
		{"Test Sans", "test-sans.woff2", "LICENSE-test-sans.txt", false},
		{"Test Sans", "IBMPlexSans-Variable.woff2", "LICENSE-test-sans.txt", true},
		{"Test Sans", "ibmplexsans-variable.woff2", "LICENSE-test-sans.txt", true},
		{"IBM-Plex-Sans", "test-sans.woff2", "OFL-ibm-plex-sans.txt", true},
	} {
		t.Run(tc.file+"/"+tc.licence, func(t *testing.T) {
			ref := PackRef{"chartroom", KitModule, "v0.2.0"}
			pack := stamped(t, kitPack(t, ref.Name), ref)
			delete(pack, SourceFile)
			raw := strings.Replace(string(pack["brand.yaml"].Data), "heading: IBM Plex Sans", "heading: "+tc.family, 1)
			pack["brand.yaml"].Data = []byte(raw)
			v, err := brands.ParseV2([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			own := fontPack(t)
			pack["fonts/"+tc.file] = own["fonts/test-sans.woff2"]
			pack["fonts/"+tc.licence] = own["fonts/LICENSE-test-sans.txt"]
			custom := fmt.Sprintf(`@font-face {
  font-family: %q;
  src: url("fonts/%s") format("woff2");
  font-weight: 300 800;
  font-display: swap;
}
`, tc.family, tc.file)
			pack["brand.css"].Data = append([]byte(custom), contract.SiteCSS(v)...)
			if bad := contract.Pack(pack, ref.Name); len(bad) > 0 {
				t.Fatalf("invalid fixture: %v", bad)
			}
			dir := appFiles(packYAML(ref.Name), stamped(t, pack, ref))
			info, loadErr := Load(dir)
			out, genErr := Generate(dir)
			if tc.conflict {
				for op, err := range map[string]error{"Load": loadErr, "Generate": genErr} {
					if err == nil || !strings.Contains(err.Error(), "fonts/pack/") {
						t.Errorf("%s accepted conflicting destinations or returned the wrong error: %v", op, err)
					}
				}
			} else if loadErr != nil || genErr != nil || info.HeadingFont() == info.BodyFont() || len(out.Files[info.HeadingFont()]) == 0 || len(out.Files[info.BodyFont()]) == 0 {
				t.Fatalf("distinct faces failed: %v %v", loadErr, genErr)
			}
		})
	}
}
