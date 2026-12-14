package brands_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/tokens"
)

// The limits a scene is held to. ui/ILLUSTRATIONS.md states the same figures.
const (
	// sceneBudget is the most a scene file may weigh, in bytes.
	sceneBudget = 24 * 1024
	// sceneMaxStrokes is the most stroked shapes one scene may hold. A scene is
	// filled shapes, and the rope that crosses a doorway is one stroke.
	sceneMaxStrokes = 3
	// A night ground is darker than this OKLCH lightness, and a day ground is lighter than the other.
	nightGroundMax = 0.30
	dayGroundMin   = 0.70
)

var (
	sceneElements = map[string]bool{"svg": true, "g": true, "path": true, "rect": true, "circle": true, "ellipse": true, "polygon": true}
	// The attributes a shape may carry. An attribute that is not here is refused,
	// which is how id, class, style and every event handler are refused.
	sceneAttrs = map[string]bool{"d": true, "fill": true, "stroke": true, "stroke-width": true, "stroke-linecap": true, "stroke-linejoin": true,
		"opacity": true, "fill-rule": true, "cx": true, "cy": true, "r": true, "rx": true, "ry": true, "x": true, "y": true, "width": true, "height": true, "points": true, "transform": true}
	sceneFill    = regexp.MustCompile(`^var\(--bb-scene-([a-z][a-z0-9-]*), (#[0-9a-f]{6})\)$`)
	sceneOpacity = regexp.MustCompile(`^var\(--bb-scene-([a-z][a-z0-9-]*)(?:, ([0-9.]+))?\)$`)
	plainNumber  = regexp.MustCompile(`^(0|1|0?\.[0-9]+)$`)
)

// sceneFaults reports each way a scene file breaks the rules of ui/ILLUSTRATIONS.md.
func sceneFaults(name string, svg []byte, pal brands.ScenePalette) []string {
	var faults []string
	bad := func(format string, a ...any) { faults = append(faults, name+": "+sprintf(format, a...)) }
	if len(svg) > sceneBudget {
		bad("%d bytes is over the budget of %d", len(svg), sceneBudget)
	}
	dec := xml.NewDecoder(bytes.NewReader(svg))
	depth, strokes, seenRoot := 0, 0, false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			bad("is not well-formed XML: %v", err)
			return faults
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			el := t.Name.Local
			if !sceneElements[el] {
				bad("holds <%s>, and a scene holds only svg, g, path, rect, circle, ellipse and polygon", el)
				continue
			}
			if depth == 1 {
				seenRoot = true
				if el != "svg" {
					bad("the root is <%s>, not <svg>", el)
				}
			} else if el == "svg" {
				bad("holds a nested <svg>")
			}
			hasFill := false
			for _, a := range t.Attr {
				k, v := a.Name.Local, a.Value
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && k == "xmlns") {
					if v != "http://www.w3.org/2000/svg" {
						bad("declares the namespace %q", v)
					}
					continue
				}
				if el == "svg" && depth == 1 && k == "viewBox" {
					f := strings.Fields(strings.NewReplacer(",", " ").Replace(v))
					w, h := 0.0, 0.0
					if len(f) == 4 {
						w, _ = strconv.ParseFloat(f[2], 64)
						h, _ = strconv.ParseFloat(f[3], 64)
					}
					if w <= 0 || h <= 0 {
						bad("viewBox %q is not four numbers with a positive width and height", v)
					}
					continue
				}
				if !sceneAttrs[k] || el == "svg" {
					bad("<%s> has the attribute %q, which a scene may not carry", el, k)
					continue
				}
				switch k {
				case "fill", "stroke":
					if k == "fill" {
						hasFill = true
					}
					if v == "none" {
						continue
					}
					if k == "stroke" {
						strokes++
					}
					m := sceneFill.FindStringSubmatch(v)
					if m == nil {
						bad("%s=%q is neither none nor var(--bb-scene-<role>, #hex)", k, v)
						continue
					}
					role, ok := pal.Role(m[1])
					switch {
					case !ok:
						bad("%s uses the role %q, which the palette does not define", k, m[1])
					case role.Opacity():
						bad("%s uses the opacity role %q as a colour", k, m[1])
					case role.Day != m[2]:
						bad("%s=%q has the fallback %s, and the palette's day value for %s is %s", k, v, m[2], m[1], role.Day)
					}
				case "opacity":
					if plainNumber.MatchString(v) {
						continue
					}
					m := sceneOpacity.FindStringSubmatch(v)
					if m == nil {
						bad("opacity=%q is neither a number from 0 to 1 nor var(--bb-scene-<role>)", v)
						continue
					}
					role, ok := pal.Role(m[1])
					switch {
					case !ok:
						bad("opacity uses the role %q, which the palette does not define", m[1])
					case !role.Opacity():
						bad("opacity uses the colour role %q", m[1])
					case m[2] != "" && m[2] != role.Day:
						bad("opacity=%q has the fallback %s, and the palette's day value for %s is %s", v, m[2], m[1], role.Day)
					}
				case "stroke-width":
					if n, err := strconv.ParseFloat(v, 64); err != nil || n <= 0 {
						bad("stroke-width=%q is not a positive number", v)
					}
				}
			}
			if el != "svg" && el != "g" && !hasFill {
				bad("a <%s> has no fill, and would draw in black", el)
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				bad("holds text %q, and a scene holds none", strings.TrimSpace(string(t)))
			}
		case xml.Directive:
			bad("holds a directive, such as a DOCTYPE or an ENTITY")
		case xml.ProcInst:
			if t.Target != "xml" {
				bad("holds the processing instruction <?%s?>", t.Target)
			}
		}
	}
	if !seenRoot {
		bad("holds no <svg>")
	}
	if !strings.Contains(string(svg), "viewBox") {
		bad("has no viewBox")
	}
	if strokes > sceneMaxStrokes {
		bad("holds %d stroked shapes, and a scene may hold at most %d because the method is filled shapes", strokes, sceneMaxStrokes)
	}
	return faults
}

func sprintf(format string, a ...any) string { return fmt.Sprintf(format, a...) }

// paletteFaults reports each way a palette breaks the rules of ui/ILLUSTRATIONS.md.
func paletteFaults(pal brands.ScenePalette) []string {
	var faults []string
	need := func(name string) (brands.SceneRole, bool) {
		r, ok := pal.Role(name)
		if !ok {
			faults = append(faults, "the palette has no role "+name+", which a lit scene needs")
		}
		return r, ok
	}
	light := func(hex string) float64 { l, _, _ := tokens.LCH(hex); return l }
	for _, g := range []string{"paper", "wall", "floor"} {
		if r, ok := need(g); ok {
			if l := light(r.Night); l > nightGroundMax {
				faults = append(faults, fmt.Sprintf("night %s %s has lightness %.2f, and a night ground is at most %.2f", g, r.Night, l, nightGroundMax))
			}
			if l := light(r.Day); l < dayGroundMin {
				faults = append(faults, fmt.Sprintf("day %s %s has lightness %.2f, and a day ground is at least %.2f", g, r.Day, l, dayGroundMin))
			}
		}
	}
	if r, ok := need("open"); ok {
		if l := light(r.Day); l > nightGroundMax {
			faults = append(faults, fmt.Sprintf("day open %s has lightness %.2f, and the doorway is dark by day (at most %.2f)", r.Day, l, nightGroundMax))
		}
		if l := light(r.Night); l < 0.75 {
			faults = append(faults, fmt.Sprintf("night open %s has lightness %.2f, and the doorway is lit at night (at least 0.75)", r.Night, l))
		}
	}
	need("accent")
	if r, ok := pal.Role("spill"); ok {
		if !r.Opacity() || r.Day != "0" || r.Night == "0" {
			faults = append(faults, "spill is an opacity that is 0 by day and above 0 at night")
		}
	}
	return faults
}

// Every pack that holds scenes keeps its palette, its scenes and its
// generated stylesheet in step, and every scene follows the rules.
func TestScenes(t *testing.T) {
	doc, err := os.ReadFile("ui/ILLUSTRATIONS.md")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, pack := range brands.Names() {
		names := brands.SceneNames(pack)
		pal, perr := brands.ScenePaletteOf(pack)
		if len(names) == 0 && perr != nil {
			continue
		}
		if perr != nil {
			t.Errorf("%s holds scenes and no usable palette: %v", pack, perr)
			continue
		}
		for _, f := range paletteFaults(pal) {
			t.Errorf("%s: %s", pack, f)
		}
		for _, n := range names {
			total++
			raw, err := fs.ReadFile(brands.Files(), "brands/"+pack+"/illustrations/"+n+".svg")
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range sceneFaults(pack+"/"+n, raw, pal) {
				t.Error(f)
			}
		}
		got, err := fs.ReadFile(brands.Files(), "brands/"+pack+"/illustrations/palette.css")
		if err != nil {
			t.Errorf("%s has no palette.css: run go run ./cmd/packgen .", pack)
		} else if !bytes.Equal(got, pal.CSS()) {
			t.Errorf("%s/illustrations/palette.css does not match palette.yaml: run go run ./cmd/packgen . and commit the result", pack)
		}
	}
	if total == 0 {
		t.Fatal("no scene found")
	}

	// The backbar pack's scenes and roles are each listed in the guide, and the guide lists nothing else.
	pal, err := brands.ScenePaletteOf("backbar")
	if err != nil {
		t.Fatal(err)
	}
	listed := func(section string) map[string]bool {
		i := strings.Index(string(doc), "\n## "+section+"\n")
		if i < 0 {
			t.Fatalf("ui/ILLUSTRATIONS.md has no section %q", section)
		}
		rest := string(doc)[i+1:]
		if j := strings.Index(rest[3:], "\n## "); j >= 0 {
			rest = rest[:j+3]
		}
		out := map[string]bool{}
		for _, m := range regexp.MustCompile("(?m)^\\| `([a-z][a-z0-9-]*)` \\|").FindAllStringSubmatch(rest, -1) {
			out[m[1]] = true
		}
		return out
	}
	scenes := listed("The scenes")
	for _, n := range brands.SceneNames("backbar") {
		if !scenes[n] {
			t.Errorf("ui/ILLUSTRATIONS.md does not list the scene %s", n)
		}
		delete(scenes, n)
	}
	for n := range scenes {
		t.Errorf("ui/ILLUSTRATIONS.md lists the scene %s, which does not exist", n)
	}
	roles := listed("The roles")
	for _, r := range pal.Roles {
		if !roles[r.Name] {
			t.Errorf("ui/ILLUSTRATIONS.md does not list the role %s", r.Name)
		}
		delete(roles, r.Name)
	}
	for n := range roles {
		t.Errorf("ui/ILLUSTRATIONS.md lists the role %s, which the palette does not define", n)
	}
	for _, want := range []string{"`bb-scene`", "`brands.Scene(", "`brands.SceneNames(", "`forced-color-adjust: none`", "names a kind of thing"} {
		if !strings.Contains(string(doc), want) {
			t.Errorf("ui/ILLUSTRATIONS.md does not mention %s", want)
		}
	}
	method, err := os.ReadFile("design-docs/illustration-creation.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(method), "## Scenes with a day and a night") {
		t.Error("design-docs/illustration-creation.md has no section Scenes with a day and a night")
	}

	checkSharedStylesheet(t, "ui/illustrations.css")
	checkSharedStylesheet(t, "brands/backbar/illustrations/palette.css")
}

// The accessor writes inline markup, decorative or informative, and refuses a
// name that is not a scene.
func TestSceneAccessor(t *testing.T) {
	decor, ok := brands.Scene("backbar", "suspended", "")
	if !ok {
		t.Fatal("brands.Scene does not find backbar/suspended")
	}
	for _, want := range []string{`<svg class="bb-scene" aria-hidden="true" focusable="false" xmlns=`, "var(--bb-scene-paper, #e9ecdf)"} {
		if !strings.Contains(string(decor), want) {
			t.Errorf("the decorative scene lacks %s", want)
		}
	}
	if strings.Contains(string(decor), "aria-label") || strings.Contains(string(decor), `role=`) {
		t.Error("the decorative scene is named")
	}
	info, _ := brands.Scene("backbar", "suspended", `A "pass" & <a rope>`)
	if !strings.Contains(string(info), `role="img" aria-label="A &quot;pass&quot; &amp; &lt;a rope&gt;"`) || strings.Contains(string(info), "aria-hidden") {
		t.Errorf("the informative scene is not named as an image: %.200s", info)
	}
	for _, b := range [][]byte{decor, info} {
		d := xml.NewDecoder(bytes.NewReader(b))
		for {
			if _, err := d.Token(); err != nil {
				if err != io.EOF {
					t.Errorf("the accessor's output is not XML: %v", err)
				}
				break
			}
		}
	}
	for _, c := range [][2]string{{"backbar", "../symbols"}, {"backbar", "nothing"}, {"nothing", "suspended"}, {"fonts", "suspended"}, {"backbar", "palette"}, {"backbar", ""}} {
		if b, ok := brands.Scene(c[0], c[1], ""); ok || b != nil {
			t.Errorf("brands.Scene(%q, %q) returned a scene", c[0], c[1])
		}
	}
	if got := brands.SceneNames("backbar"); !slices.Contains(got, "suspended") || !slices.IsSorted(got) {
		t.Errorf("brands.SceneNames(backbar) = %v", got)
	}
	if brands.SceneNames("neutral") != nil {
		t.Error("the neutral pack holds scenes")
	}
	for _, f := range []string{"brands/backbar/illustrations/suspended.svg", "brands/backbar/illustrations/palette.yaml", "brands/backbar/illustrations/palette.css", "ui/illustrations.css"} {
		if _, err := fs.Stat(brands.Files(), f); err != nil {
			t.Errorf("brands.Files() does not hold %s", f)
		}
	}
}

// The generated stylesheet sets the day values by default and the night
// values where the pack's dark colours apply.
func TestScenePaletteStylesheet(t *testing.T) {
	pal, err := brands.ParseScenePalette([]byte("roles:\n  paper: { day: \"#ffffff\", night: \"#000000\" }\n  spill: { day: \"0\", night: \".2\" }\n"))
	if err != nil {
		t.Fatal(err)
	}
	css := string(pal.CSS())
	day := ":is(.bb-ui, .bb-engineering) .bb-scene {\n  --bb-scene-paper: #ffffff;\n  --bb-scene-spill: 0;\n}\n"
	night := "@media (prefers-color-scheme: dark) {\n  :root[data-brand-dark] :is(.bb-ui, .bb-engineering) .bb-scene {\n    --bb-scene-paper: #000000;\n    --bb-scene-spill: .2;\n  }\n}\n"
	if !strings.Contains(css, day) || !strings.HasSuffix(css, night) {
		t.Errorf("the stylesheet is not the day block then the night block:\n%s", css)
	}
}

// Each palette rule is held to a planted fault.
func TestScenePaletteFaultsAreFound(t *testing.T) {
	good := "roles:\n  paper: { day: \"#e9ecdf\", night: \"#0d1626\" }\n  wall: { day: \"#dfe4d6\", night: \"#131f33\" }\n  floor: { day: \"#b9c8bd\", night: \"#0f1a2b\" }\n  open: { day: \"#0b1220\", night: \"#f2d14b\" }\n  accent: { day: \"#f2d14b\", night: \"#f2d14b\" }\n  spill: { day: \"0\", night: \".22\" }\n"
	pal, err := brands.ParseScenePalette([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if f := paletteFaults(pal); len(f) != 0 {
		t.Fatalf("the check refuses a good palette: %v", f)
	}
	parse := map[string]string{
		"no night value":        strings.Replace(good, `, night: "#0d1626"`, "", 1),
		"a colour without hash": strings.Replace(good, `"#e9ecdf"`, `"e9ecdf"`, 1),
		"an upper-case colour":  strings.Replace(good, `"#e9ecdf"`, `"#E9ECDF"`, 1),
		"a mixed role":          strings.Replace(good, `night: ".22"`, `night: "#ffffff"`, 1),
		"an opacity over 1":     strings.Replace(good, `".22"`, `"2"`, 1),
		"a repeated role":       good + "  paper: { day: \"#ffffff\", night: \"#000000\" }\n",
		"a stray key":           "extra: 1\n" + good,
	}
	for name, y := range parse {
		if _, err := brands.ParseScenePalette([]byte(y)); err == nil {
			t.Errorf("the palette parser accepts %s", name)
		}
	}
	lint := map[string]string{
		"a light night wall": strings.Replace(good, `"#131f33"`, `"#e0e0e0"`, 1),
		"a dark day floor":   strings.Replace(good, `"#b9c8bd"`, `"#202020"`, 1),
		"a dark lit doorway": strings.Replace(good, `night: "#f2d14b" }
  accent`, `night: "#202020" }
  accent`, 1),
		"a lit doorway by day": strings.Replace(good, `day: "#0b1220"`, `day: "#f0f0f0"`, 1),
		"light by day":         strings.Replace(good, `day: "0"`, `day: ".3"`, 1),
		"no open role":         strings.Replace(good, "  open: { day: \"#0b1220\", night: \"#f2d14b\" }\n", "", 1),
	}
	for name, y := range lint {
		p, err := brands.ParseScenePalette([]byte(y))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(paletteFaults(p)) == 0 {
			t.Errorf("the palette check misses %s", name)
		}
	}
}

// Each rule for a scene file is held to a planted fault.
func TestSceneFaultsAreFound(t *testing.T) {
	pal, err := brands.ScenePaletteOf("backbar")
	if err != nil {
		t.Fatal(err)
	}
	good, err := os.ReadFile("brands/backbar/illustrations/suspended.svg")
	if err != nil {
		t.Fatal(err)
	}
	if f := sceneFaults("good", good, pal); len(f) != 0 {
		t.Fatalf("the check refuses a good scene: %v", f)
	}
	g := string(good)
	rope := `<path fill="none" stroke="var(--bb-scene-rope, #8c2f2a)" stroke-width="9" stroke-linecap="round" d="M262 214c60 52 150 56 214 6"/>`
	if !strings.Contains(g, rope) {
		t.Fatal("the fixture's rope has changed")
	}
	in := func(s string) string { return strings.Replace(g, "</svg>", s+"</svg>", 1) }
	faults := map[string]string{
		"a script":                     in(`<script>x()</script>`),
		"a style element":              in(`<style>path{fill:red}</style>`),
		"a style attribute":            strings.Replace(g, `<path `, `<path style="fill:red" `, 1),
		"text":                         in(`<text>hello</text>`),
		"text in a group":              in(`<g>hello</g>`),
		"a raster image":               in(`<image href="data:image/png;base64,AAAA"/>`),
		"an external reference":        in(`<use href="other.svg#x"/>`),
		"an id":                        strings.Replace(g, `<path `, `<path id="a" `, 1),
		"a class":                      strings.Replace(g, `<path `, `<path class="a" `, 1),
		"a gradient":                   in(`<linearGradient><stop/></linearGradient>`),
		"a filter":                     in(`<filter><feBlend/></filter>`),
		"an event handler":             strings.Replace(g, `<path `, `<path onclick="x()" `, 1),
		"a literal fill":               strings.Replace(g, `fill="var(--bb-scene-paper, #e9ecdf)"`, `fill="#e9ecdf"`, 1),
		"currentColor":                 strings.Replace(g, `fill="var(--bb-scene-paper, #e9ecdf)"`, `fill="currentColor"`, 1),
		"an unknown role":              strings.Replace(g, `--bb-scene-paper, #e9ecdf`, `--bb-scene-papyrus, #e9ecdf`, 1),
		"a fallback off the day value": strings.Replace(g, `--bb-scene-paper, #e9ecdf`, `--bb-scene-paper, #e9ecde`, 1),
		"no fallback":                  strings.Replace(g, `var(--bb-scene-paper, #e9ecdf)`, `var(--bb-scene-paper)`, 1),
		"a colour for opacity":         strings.Replace(g, `opacity="var(--bb-scene-spill, 0)"`, `opacity="var(--bb-scene-paper, 0)"`, 1),
		"an opacity as a fill":         strings.Replace(g, `fill="var(--bb-scene-paper, #e9ecdf)"`, `fill="var(--bb-scene-spill, #e9ecdf)"`, 1),
		"a bad opacity":                strings.Replace(g, `opacity="var(--bb-scene-spill, 0)"`, `opacity="half"`, 1),
		"a wrong opacity fallback":     strings.Replace(g, `var(--bb-scene-spill, 0)`, `var(--bb-scene-spill, 1)`, 1),
		"a shape without a fill":       strings.Replace(g, `<path fill="var(--bb-scene-paper, #e9ecdf)" `, `<path `, 1),
		"too many strokes":             in(strings.Repeat(rope, sceneMaxStrokes)),
		"no viewBox":                   strings.Replace(g, ` viewBox="0 0 600 400"`, ``, 1),
		"a flat viewBox":               strings.Replace(g, `0 0 600 400`, `0 0 600 0`, 1),
		"an oversize file":             in("<!--" + strings.Repeat("x", sceneBudget) + "-->"),
		"a doctype":                    "<!DOCTYPE svg [<!ENTITY a \"b\">]>" + g,
		"not XML":                      strings.Replace(g, `</svg>`, ``, 1),
		"a nested svg":                 in(`<svg viewBox="0 0 1 1"/>`),
	}
	for name, svg := range faults {
		if f := sceneFaults("planted", []byte(svg), pal); len(f) == 0 {
			t.Errorf("the scene check misses %s", name)
		}
	}
}
