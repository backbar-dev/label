package brands_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
)

// The kit ships the neutral pack, which a site or app shows until it names
// another, and one fictional example. An organisation's own pack lives in
// its own repository and meets the same contract (CONTRACT.md).
func TestKitPacks(t *testing.T) {
	if got, want := brands.Names(), []string{"atlas", "backbar", "chartroom", "drydock", "example", "harbour-glass", "helm", "neutral", "sailcloth"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the kit's packs are %v, want %v. An organisation's own pack belongs in its own repository; see CONTRACT.md.", got, want)
	}
}

// Every pack in the kit meets the contract that an organisation's own pack
// must meet.
func TestPacksMeetContract(t *testing.T) {
	for _, name := range brands.Names() {
		sub, err := fs.Sub(brands.Files(), "brands/"+name)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range contract.Pack(sub, name) {
			t.Errorf("%s: %s", name, p)
		}
		if _, err := brands.Load(name); err != nil {
			t.Error(err)
		}
	}
}

// The example pack must also pass as a pack module, because CONTRACT.md
// tells an organisation to copy it into a repository of its own. The
// module check refuses the kit's own pack names, so the copy is renamed.
func TestExampleWorksAsModule(t *testing.T) {
	m := fstest.MapFS{
		"go.mod":    {Data: []byte("module example.org/site-brand\n")},
		"hugo.toml": {Data: []byte("[module]\n  [[module.mounts]]\n    source = \"brands\"\n    target = \"assets/brands\"\n")},
	}
	for _, f := range brands.Required {
		b, err := fs.ReadFile(brands.Files(), "brands/example/"+f)
		if err != nil {
			t.Fatal(err)
		}
		if f == "brand.yaml" {
			b = []byte(strings.Replace(string(b), "name: example", "name: acme", 1))
		}
		m["brands/acme/"+f] = &fstest.MapFile{Data: b}
	}
	for _, p := range contract.Module(m) {
		t.Error(p)
	}
}

func TestStatus(t *testing.T) {
	b, err := fs.ReadFile(brands.Files(), "status/status.css")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, v := range regexp.MustCompile(`--([a-z0-9-]+):\s*(#[0-9a-f]{6})\b`).FindAllStringSubmatch(string(b), -1) {
		m[v[1]] = v[2]
	}
	for _, pair := range [][2]string{
		{"status-important-ink", "status-important-tint"},
		{"status-danger-ink", "status-danger-tint"},
		{"status-ok-ink", "status-ok-tint"},
	} {
		fg, bg := m[pair[0]], m[pair[1]]
		if fg == "" || bg == "" {
			t.Errorf("status: --%s or --%s is not set", pair[0], pair[1])
			continue
		}
		if c := contract.Contrast(fg, bg); c < contract.MinText {
			t.Errorf("status: --%s %s on --%s %s is %.2f:1", pair[0], fg, pair[1], bg, c)
		}
	}
}

func TestAsset(t *testing.T) {
	for _, pack := range brands.Names() {
		for _, name := range []string{"logo.svg", "logo-on-band.svg", "icon.svg", "mark.svg", "logo-dark.svg"} {
			want, err := fs.ReadFile(brands.Files(), "brands/"+pack+"/"+name)
			absentOptional := (name == "mark.svg" || name == "logo-dark.svg") && errors.Is(err, fs.ErrNotExist)
			if err != nil && !absentOptional {
				t.Fatal(err)
			}
			got, ok := brands.Asset(pack, name)
			if ok != (err == nil) || !bytes.Equal(got, want) {
				t.Errorf("Asset(%q, %q) returned the wrong content or presence", pack, name)
			}
		}
	}
	for _, name := range []string{"brand.css", "art/logo.svg", "badge.svg"} {
		if got, ok := brands.Asset("neutral", name); ok || got != nil {
			t.Errorf("Asset accepted undeclared name %q", name)
		}
	}
}

func TestLoadRefusesUnknown(t *testing.T) {
	for _, n := range []string{"", "fonts", "../neutral", "NEUTRAL", "nope"} {
		if _, err := brands.Load(n); err == nil {
			t.Errorf("Load(%q) succeeded", n)
		}
	}
}

// TestFonts checks that every font fonts.css names is present and matches
// the checksum VENDOR.md records.
func TestFonts(t *testing.T) {
	css, err := fs.ReadFile(brands.Files(), "brands/fonts/fonts.css")
	if err != nil {
		t.Fatal(err)
	}
	vendor, err := os.ReadFile("VENDOR.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`url\("([^"]+\.woff2)"\)`).FindAllStringSubmatch(string(css), -1) {
		b, err := fs.ReadFile(brands.Files(), "brands/fonts/"+m[1])
		if err != nil {
			t.Errorf("fonts.css names %s, which is missing", m[1])
			continue
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(b))
		if !strings.Contains(string(vendor), "`"+m[1]+"`") || !strings.Contains(string(vendor), sum) {
			t.Errorf("%s: VENDOR.md does not record it with SHA-256 %s", m[1], sum)
		}
	}
}

// The instruments are five and no more (ui/INSTRUMENTS.md). Every rule in
// instruments.css is scoped to the opt-in root and draws one of the five,
// and the stylesheet needs no inline style or script, so a consumer with a
// strict content security policy can use it.
func TestInstruments(t *testing.T) {
	b, err := fs.ReadFile(brands.Files(), "ui/instruments.css")
	if err != nil {
		t.Fatal(err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
	five := map[string]bool{"bb-reach": true, "bb-proof": true, "bb-path": true, "bb-share": true, "bb-time": true}
	seen := map[string]bool{}
	for _, c := range regexp.MustCompile(`\.(bb-[a-z-]+)`).FindAllStringSubmatch(css, -1) {
		switch name := c[1]; {
		case five[name]:
			seen[name] = true
		case name == "bb-ui" || name == "bb-engineering" || strings.HasPrefix(name, "bb-ins"):
		default:
			t.Errorf("instruments.css styles %s, which is not one of the five instruments", name)
		}
	}
	for name := range five {
		if !seen[name] {
			t.Errorf("instruments.css does not draw %s", name)
		}
	}
	checkSharedStylesheet(t, "ui/instruments.css")
	doc, err := os.ReadFile("ui/INSTRUMENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	for name := range five {
		if !strings.Contains(string(doc), "`"+name+"`") {
			t.Errorf("ui/INSTRUMENTS.md does not describe %s", name)
		}
	}
}

// stripComments removes CSS comments.
func stripComments(b []byte) string {
	return regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
}

// checkSharedStylesheet holds a shared stylesheet to the rules every one of
// them keeps: each rule is scoped to the opt-in root, nothing loads another
// file.
func checkSharedStylesheet(t *testing.T, name string) {
	t.Helper()
	b, err := fs.ReadFile(brands.Files(), name)
	if err != nil {
		t.Fatal(err)
	}
	css := stripComments(b)
	for _, rule := range regexp.MustCompile(`(?m)^\s*([^@{}\s][^{}]*)\{`).FindAllStringSubmatch(css, -1) {
		for _, sel := range strings.Split(rule[1], ", :is(") {
			if !strings.Contains(sel, ".bb-ui, .bb-engineering)") {
				t.Errorf("%s: a rule is not scoped to the opt-in root: %s", name, strings.TrimSpace(rule[1]))
			}
		}
	}
	if strings.Contains(css, "url(") || strings.Contains(css, "@import") {
		t.Errorf("%s loads another file", name)
	}
}

// controls.css and finder.css are scoped like instruments.css, define only
// classes of their own, and are described by their Markdown pages.
func TestControlsAndFinder(t *testing.T) {
	for _, c := range []struct{ css, doc string }{{"ui/controls.css", "ui/CONTROLS.md"}, {"ui/finder.css", "ui/FINDER.md"}} {
		checkSharedStylesheet(t, c.css)
		b, err := fs.ReadFile(brands.Files(), c.css)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := os.ReadFile(c.doc)
		if err != nil {
			t.Fatal(err)
		}
		own := map[string]bool{}
		for _, m := range regexp.MustCompile(`\.(bb-[a-z-]+)`).FindAllStringSubmatch(stripComments(b), -1) {
			own[m[1]] = true
		}
		for name := range own {
			switch {
			case name == "bb-ui" || name == "bb-engineering" || name == "bb-button" || strings.HasPrefix(name, "bb-ins"):
			case !strings.Contains(string(doc), "`"+name+"`"):
				t.Errorf("%s does not describe %s", c.doc, name)
			}
		}
	}
}
