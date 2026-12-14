package brands_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
	"github.com/backbar-dev/label/illus"
	"github.com/backbar-dev/label/tokens"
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

// No Backbar page or region scrolls sideways at any width. A list or table
// stacks its rows on a narrow screen instead. This holds every stylesheet to
// that rule: no sideways overflow that scrolls, and no table cell that refuses
// to wrap.
func TestNoSidewaysScroll(t *testing.T) {
	var files []string
	for _, dir := range []string{"ui", "cmd/showcase/assets"} {
		m, err := filepath.Glob(dir + "/*.css")
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) < 8 {
		t.Fatalf("found only %d stylesheets", len(files))
	}
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, msg := range sidewaysFaults(name, string(b)) {
			t.Error(msg)
		}
	}
}

// sidewaysFaults reports each rule in a stylesheet that scrolls sideways, and
// each rule that sets nowrap on a table cell in a shared stylesheet.
func sidewaysFaults(name, css string) []string {
	var faults []string
	scrolls := regexp.MustCompile(`(?i)\boverflow(?:-x|-inline)?\s*:\s*([^;}]*)`)
	nowrap := regexp.MustCompile(`(?i)white-space\s*:\s*(?:nowrap|pre)\b`)
	cell := regexp.MustCompile(`(?i)(?:^|[^\w-])(?:th|td)\b|\.num\b|bb-list-fact`)
	shared := !strings.HasSuffix(name, "languages.css")
	for _, rule := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(stripComments([]byte(css)), -1) {
		sel, decls := strings.TrimSpace(rule[1]), rule[2]
		for _, m := range scrolls.FindAllStringSubmatch(decls, -1) {
			prop := strings.ToLower(m[0][:strings.Index(m[0], ":")])
			first := strings.ToLower(strings.Fields(m[1] + " x")[0])
			if first == "auto" || first == "scroll" {
				faults = append(faults, name+": "+sel+" scrolls sideways ("+strings.TrimSpace(m[0])+"); stack the content instead. "+prop+" may only be visible, hidden or clip, and overflow-y may scroll")
			}
		}
		if shared && nowrap.MatchString(decls) && cell.MatchString(sel) {
			faults = append(faults, name+": "+sel+" stops a table cell wrapping")
		}
	}
	return faults
}

// The check itself is held to a planted fault for each of the three rules.
func TestSidewaysFaultsAreFound(t *testing.T) {
	for _, bad := range []string{
		".bb-list-wrap { overflow-x: auto; }",
		".bb-list-wrap { overflow: scroll; }",
		".bb-list-wrap { overflow:auto hidden; }",
		".bb-list td { white-space: nowrap; }",
		".bb-list .num { white-space: nowrap; }",
	} {
		if len(sidewaysFaults("ui/x.css", bad)) == 0 {
			t.Errorf("the check misses: %s", bad)
		}
	}
	for _, good := range []string{
		".rail { overflow-y: auto; }",
		".rail { overflow: hidden auto; }",
		".thead { overflow: hidden; }",
		".badge { white-space: nowrap; }",
		"/* overflow-x: auto */ .a { color: red; }",
	} {
		if f := sidewaysFaults("ui/x.css", good); len(f) != 0 {
			t.Errorf("the check refuses %q: %v", good, f)
		}
	}
}

// symbolSheetFaults reports each way a symbol sheet breaks the drawing rules in
// ui/SYMBOLS.md: every symbol has the bb-sym- prefix, a unique id and a
// 0 0 24 24 viewBox; draws an outline in currentColor with one line weight and
// round ends; keeps clear space at the edges; and holds nothing but shapes (no
// fill, colour, style, script, text or reference to another file).
func symbolSheetFaults(sheet []byte) (ids []string, faults []string) {
	add := func(f string, a ...any) { faults = append(faults, fmt.Sprintf(f, a...)) }
	dec := xml.NewDecoder(bytes.NewReader(sheet))
	var cur string
	var sw float64
	var depth int
	seen := map[string]bool{}
	var lo, hi = math.Inf(1), math.Inf(-1)
	var xs, ys []float64
	shapeOK := map[string]bool{"path": true, "circle": true, "rect": true}
	closeSymbol := func() {
		if cur == "" {
			return
		}
		for _, v := range append(xs, ys...) {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
		if len(xs) == 0 {
			add("%s draws nothing", cur)
		} else {
			min, max := 2+sw/2-0.002, 22-sw/2+0.002
			for _, r := range [][]float64{xs, ys} {
				for _, v := range r {
					if v < min || v > max {
						add("%s reaches %.2f, outside %.2f to %.2f, which leaves less than 2 units of clear space", cur, v, min, max)
						break
					}
				}
			}
		}
		cur, xs, ys = "", nil, nil
	}
	var width string
	for {
		tok, err := dec.Token()
		if err != nil {
			if err != io.EOF {
				add("the sheet is not well-formed XML: %v", err)
			}
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			name := t.Name.Local
			attrs := map[string]string{}
			for _, a := range t.Attr {
				attrs[a.Name.Local] = a.Value
				if a.Name.Local == "style" {
					add("%s has a style attribute", name)
				}
				if a.Name.Local == "href" || strings.Contains(a.Value, "url(") || strings.Contains(a.Value, "http") && a.Name.Local != "xmlns" {
					add("%s refers to another file (%s=%q)", name, a.Name.Local, a.Value)
				}
				if regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|rgb|hsl|oklch`).MatchString(a.Value) {
					add("%s holds a colour literal (%s=%q)", name, a.Name.Local, a.Value)
				}
				if a.Name.Local == "fill" && a.Value != "none" {
					add("%s has fill=%q, and only none is allowed", name, a.Value)
				}
				if a.Name.Local == "stroke" && a.Value != "currentColor" {
					add("%s has stroke=%q, and only currentColor is allowed", name, a.Value)
				}
			}
			switch {
			case name == "svg" && depth == 1:
			case name == "symbol":
				closeSymbol()
				id := attrs["id"]
				cur = id
				ids = append(ids, id)
				if !strings.HasPrefix(id, "bb-sym-") || len(id) == len("bb-sym-") {
					add("symbol id %q does not begin bb-sym-", id)
				}
				if seen[id] {
					add("symbol id %q is used twice", id)
				}
				seen[id] = true
				if attrs["viewBox"] != "0 0 24 24" {
					add("%s has viewBox %q, want 0 0 24 24", id, attrs["viewBox"])
				}
				if attrs["fill"] != "none" || attrs["stroke"] != "currentColor" || attrs["stroke-linecap"] != "round" || attrs["stroke-linejoin"] != "round" {
					add("%s must be an outline: fill none, stroke currentColor, round caps and joins", id)
				}
				sw, _ = strconv.ParseFloat(attrs["stroke-width"], 64)
				if width == "" {
					width = attrs["stroke-width"]
				}
				if sw == 0 || attrs["stroke-width"] != width {
					add("%s has stroke-width %q, and every symbol must use %q", id, attrs["stroke-width"], width)
				}
			case shapeOK[name] && cur != "":
				b := shapeBounds(name, attrs)
				if b == nil {
					add("%s: cannot read the %s shape", cur, name)
					break
				}
				xs, ys = append(xs, b[0], b[2]), append(ys, b[1], b[3])
			default:
				add("%s is not allowed in the sheet (use path, circle or rect inside a symbol)", name)
			}
		case xml.EndElement:
			depth--
			if t.Name.Local == "symbol" {
				closeSymbol()
			}
		}
	}
	return ids, faults
}

// shapeBounds is the box (x0, y0, x1, y1) a path, circle or rect covers along
// its centre line, or nil when it cannot be read.
func shapeBounds(name string, a map[string]string) []float64 {
	f := func(k string) float64 { v, _ := strconv.ParseFloat(a[k], 64); return v }
	switch name {
	case "circle":
		return []float64{f("cx") - f("r"), f("cy") - f("r"), f("cx") + f("r"), f("cy") + f("r")}
	case "rect":
		return []float64{f("x"), f("y"), f("x") + f("width"), f("y") + f("height")}
	}
	pts, ok := pathPoints(a["d"])
	if !ok || len(pts) == 0 {
		return nil
	}
	b := []float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range pts {
		b[0], b[1], b[2], b[3] = math.Min(b[0], p[0]), math.Min(b[1], p[1]), math.Max(b[2], p[0]), math.Max(b[3], p[1])
	}
	return b
}

// pathPoints samples the points a path's centre line passes through: its
// corners, points along each curve and the whole of each arc.
func pathPoints(d string) (pts [][2]float64, ok bool) {
	num := regexp.MustCompile(`[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)
	var cx, cy, sx, sy, qx, qy float64
	var prev byte
	rest := d
	for len(strings.TrimSpace(rest)) > 0 {
		rest = strings.TrimLeft(rest, " ,\n\t")
		cmd := rest[0]
		if !strings.ContainsRune("MmLlHhVvCcSsQqTtAaZz", rune(cmd)) {
			return nil, false
		}
		rest = rest[1:]
		end := strings.IndexAny(rest, "MmLlHhVvCcSsQqTtAaZz")
		if end < 0 {
			end = len(rest)
		}
		seg := rest[:end]
		rest = rest[end:]
		var n []float64
		if cmd == 'A' || cmd == 'a' {
			// Arc flags may be written without a separator; read them as single digits.
			s := seg
			for len(strings.Trim(s, " ,")) > 0 {
				for k := 0; k < 7; k++ {
					s = strings.TrimLeft(s, " ,")
					if k == 3 || k == 4 {
						if s == "" || (s[0] != '0' && s[0] != '1') {
							return nil, false
						}
						n = append(n, float64(s[0]-'0'))
						s = s[1:]
						continue
					}
					m := num.FindString(s)
					if m == "" || !strings.HasPrefix(s, m) {
						return nil, false
					}
					v, _ := strconv.ParseFloat(m, 64)
					n = append(n, v)
					s = s[len(m):]
				}
			}
		} else {
			for _, m := range num.FindAllString(seg, -1) {
				v, _ := strconv.ParseFloat(m, 64)
				n = append(n, v)
			}
		}
		rel := cmd >= 'a'
		up := cmd &^ 0x20
		per := map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4, 'Q': 4, 'T': 2, 'A': 7, 'Z': 0}[up]
		if up == 'Z' {
			cx, cy = sx, sy
			prev = up
			continue
		}
		if per == 0 || len(n) == 0 || len(n)%per != 0 {
			return nil, false
		}
		for i := 0; i < len(n); i += per {
			a := n[i : i+per]
			ox, oy := 0.0, 0.0
			if rel {
				ox, oy = cx, cy
			}
			switch up {
			case 'M', 'L':
				cx, cy = ox+a[0], oy+a[1]
				if up == 'M' && i == 0 {
					sx, sy = cx, cy
				}
				pts = append(pts, [2]float64{cx, cy})
			case 'H':
				cx = ox + a[0]
				pts = append(pts, [2]float64{cx, cy})
			case 'V':
				cy = oy + a[0]
				pts = append(pts, [2]float64{cx, cy})
			case 'C', 'S':
				var x1, y1 float64
				c := a
				if up == 'S' {
					x1, y1 = cx, cy
					if prev == 'C' || prev == 'S' {
						x1, y1 = 2*cx-qx, 2*cy-qy
					}
					c = append([]float64{0, 0}, a...)
				} else {
					x1, y1 = ox+a[0], oy+a[1]
				}
				x2, y2, x, y := ox+c[2], oy+c[3], ox+c[4], oy+c[5]
				for t := 0.05; t <= 1.0001; t += 0.05 {
					u := 1 - t
					pts = append(pts, [2]float64{u*u*u*cx + 3*u*u*t*x1 + 3*u*t*t*x2 + t*t*t*x, u*u*u*cy + 3*u*u*t*y1 + 3*u*t*t*y2 + t*t*t*y})
				}
				qx, qy, cx, cy = x2, y2, x, y
			case 'Q', 'T':
				x1, y1 := ox+a[0], oy+a[1]
				x, y := ox+a[len(a)-2], oy+a[len(a)-1]
				if up == 'T' {
					x1, y1 = cx, cy
					if prev == 'Q' || prev == 'T' {
						x1, y1 = 2*cx-qx, 2*cy-qy
					}
				}
				for t := 0.05; t <= 1.0001; t += 0.05 {
					u := 1 - t
					pts = append(pts, [2]float64{u*u*cx + 2*u*t*x1 + t*t*x, u*u*cy + 2*u*t*y1 + t*t*y})
				}
				qx, qy, cx, cy = x1, y1, x, y
			case 'A':
				x, y := ox+a[5], oy+a[6]
				pts = append(pts, arcPoints(cx, cy, a[0], a[1], a[2], a[3] != 0, a[4] != 0, x, y)...)
				cx, cy = x, y
			}
			prev = up
		}
	}
	return pts, true
}

// arcPoints samples an SVG elliptical arc from (x0, y0) to (x, y).
func arcPoints(x0, y0, rx, ry, rot float64, large, sweep bool, x, y float64) [][2]float64 {
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 || (x0 == x && y0 == y) {
		return [][2]float64{{x, y}}
	}
	phi := rot * math.Pi / 180
	c, s := math.Cos(phi), math.Sin(phi)
	dx, dy := (x0-x)/2, (y0-y)/2
	x1, y1 := c*dx+s*dy, -s*dx+c*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	k := 0.0
	if den != 0 && num > 0 {
		k = math.Sqrt(num / den)
	}
	if large == sweep {
		k = -k
	}
	cxp, cyp := k*rx*y1/ry, -k*ry*x1/rx
	cx, cy := c*cxp-s*cyp+(x0+x)/2, s*cxp+c*cyp+(y0+y)/2
	ang := func(ux, uy, vx, vy float64) float64 {
		return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	}
	th1 := ang(1, 0, (x1-cxp)/rx, (y1-cyp)/ry)
	dth := ang((x1-cxp)/rx, (y1-cyp)/ry, (-x1-cxp)/rx, (-y1-cyp)/ry)
	if !sweep && dth > 0 {
		dth -= 2 * math.Pi
	} else if sweep && dth < 0 {
		dth += 2 * math.Pi
	}
	var out [][2]float64
	for i := 0; i <= 48; i++ {
		t := th1 + dth*float64(i)/48
		px, py := rx*math.Cos(t), ry*math.Sin(t)
		out = append(out, [2]float64{c*px - s*py + cx, s*px + c*py + cy})
	}
	return out
}

var symbolIDInDoc = regexp.MustCompile("`(bb-sym-[a-z][a-z0-9-]*)`")

// The symbol sheet keeps the drawing rules, every symbol is described in
// ui/SYMBOLS.md and every symbol the page names exists, and symbols.css is
// scoped, loads nothing and styles only classes the page describes.
func TestSymbols(t *testing.T) {
	sheet, err := fs.ReadFile(brands.Files(), "ui/symbols.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(sheet, brands.Symbols()) {
		t.Error("brands.Symbols() is not ui/symbols.svg")
	}
	ids, faults := symbolSheetFaults(sheet)
	for _, f := range faults {
		t.Error(f)
	}
	if len(ids) < 40 {
		t.Errorf("the sheet holds %d symbols, and the coverage in ui/SYMBOLS.md needs at least 40", len(ids))
	}
	doc, err := os.ReadFile("ui/SYMBOLS.md")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, id := range ids {
		have[id] = true
		if !strings.Contains(string(doc), "`"+id+"`") {
			t.Errorf("ui/SYMBOLS.md does not describe %s", id)
		}
	}
	for _, m := range symbolIDInDoc.FindAllStringSubmatch(string(doc), -1) {
		if !have[m[1]] {
			t.Errorf("ui/SYMBOLS.md names %s, which the sheet does not hold", m[1])
		}
	}
	// A symbol names a kind of thing and an instrument shows an amount or a
	// stage; both pages say so.
	for _, name := range []string{"ui/SYMBOLS.md", "ui/INSTRUMENTS.md"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "names a kind of thing") {
			t.Errorf("%s does not say that a symbol names a kind of thing and an instrument shows an amount or a stage", name)
		}
	}

	checkSharedStylesheet(t, "ui/symbols.css")
	css, err := fs.ReadFile(brands.Files(), "ui/symbols.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`\.(bb-[a-z0-9-]+)`).FindAllStringSubmatch(stripComments(css), -1) {
		switch name := m[1]; {
		case name == "bb-ui" || name == "bb-engineering":
		case !strings.Contains(string(doc), "`"+name+"`"):
			t.Errorf("ui/SYMBOLS.md does not describe %s", name)
		}
	}
	if !strings.Contains(string(doc), "`data-tile`") {
		t.Error("ui/SYMBOLS.md does not describe data-tile")
	}
	// Every one of the six tiles has a rule.
	for i := 1; i <= tokens.TileCount; i++ {
		if !strings.Contains(string(css), fmt.Sprintf(`.bb-tile[data-tile="%d"]`, i)) {
			t.Errorf("symbols.css has no rule for data-tile=%d", i)
		}
	}
}

// Version 2 packs provide the tile colours, and the version 1 packs do not.
func TestPacksProvideTileColours(t *testing.T) {
	for _, name := range brands.Names() {
		b, err := fs.ReadFile(brands.Files(), "brands/"+name+"/brand.css")
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Count(string(b), "--brand-tile-1:")
		v2 := strings.Contains(string(b), "a version 2 pack")
		switch {
		case v2 && got != 2:
			t.Errorf("%s is a version 2 pack and sets --brand-tile-1 %d times, want light and dark", name, got)
		case !v2 && got != 0:
			t.Errorf("%s is not a version 2 pack and sets the tile colours", name)
		}
	}
}

// Each rule of the symbol sheet is held to a planted fault.
func TestSymbolFaultsAreFound(t *testing.T) {
	good := `<svg xmlns="http://www.w3.org/2000/svg"><symbol id="bb-sym-a" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12a7 7 0 1 0 14 0"/><circle cx="12" cy="12" r="3"/><rect x="4" y="4" width="3" height="3"/></symbol></svg>`
	if _, f := symbolSheetFaults([]byte(good)); len(f) != 0 {
		t.Fatalf("the check refuses a good sheet: %v", f)
	}
	faults := map[string]string{
		"a fill":              strings.Replace(good, `<circle `, `<circle fill="#ff0000" `, 1),
		"a colour literal":    strings.Replace(good, `stroke="currentColor"`, `stroke="#123456"`, 1),
		"a style":             strings.Replace(good, `<circle `, `<circle style="stroke:red" `, 1),
		"a script":            strings.Replace(good, `</symbol>`, `<script>x()</script></symbol>`, 1),
		"text":                strings.Replace(good, `</symbol>`, `<text>a</text></symbol>`, 1),
		"an external file":    strings.Replace(good, `</symbol>`, `<use href="other.svg#x"/></symbol>`, 1),
		"a wrong prefix":      strings.Replace(good, `bb-sym-a`, `icon-a`, 1),
		"a duplicate id":      strings.Replace(good, `</svg>`, strings.Replace(good[strings.Index(good, "<symbol"):strings.Index(good, "</svg>")], "", "", 1)+`</svg>`, 1),
		"a wrong viewBox":     strings.Replace(good, `0 0 24 24`, `0 0 32 32`, 1),
		"a heavier line":      strings.Replace(good, `</symbol>`, `</symbol><symbol id="bb-sym-b" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 5h4"/></symbol>`, 1),
		"no clear space":      strings.Replace(good, `<rect x="4" y="4"`, `<rect x="1" y="4"`, 1),
		"an arc that escapes": strings.Replace(good, `M5 12a7 7 0 1 0 14 0`, `M5 12a9 9 0 1 0 14 0`, 1),
		"not XML":             strings.Replace(good, `</symbol>`, ``, 1),
	}
	for name, sheet := range faults {
		if _, f := symbolSheetFaults([]byte(sheet)); len(f) == 0 {
			t.Errorf("the symbol check misses %s", name)
		}
	}
}

// illustrationFaults reports each way a drawing breaks the rules in
// design-docs/illustration-creation.md: it parses; its root is an svg with a
// viewBox; it holds only svg, g, rect, circle and path (so no script, style,
// text, raster or reference to another file); it has no id, link, style or
// event handler; and every colour is an illustration role, currentColor or
// none, with a literal only as the fallback inside var().
func illustrationFaults(name string, b []byte) []string {
	var faults []string
	add := func(f string, a ...any) { faults = append(faults, name+": "+fmt.Sprintf(f, a...)) }
	dec := xml.NewDecoder(bytes.NewReader(b))
	depth, roots := 0, 0
	allowed := map[string]bool{"svg": true, "g": true, "rect": true, "circle": true, "path": true}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			add("is not XML: %v", err)
			return faults
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if t.Name.Local != "svg" {
					add("the root is %s, not svg", t.Name.Local)
				}
				has := false
				for _, a := range t.Attr {
					has = has || a.Name.Local == "viewBox"
				}
				if !has {
					add("has no viewBox")
				}
			}
			depth++
			if !allowed[t.Name.Local] {
				add("holds <%s>, which a drawing may not (only svg, g, rect, circle and path)", t.Name.Local)
			}
			for _, a := range t.Attr {
				k, v := a.Name.Local, a.Value
				switch {
				case k == "xmlns" || (a.Name.Space == "xmlns"):
				case k == "id":
					add("has an id (%s)", v)
				case k == "style" || strings.HasPrefix(k, "on") || k == "href" || k == "src":
					add("has the attribute %s, which a drawing may not", k)
				case k == "fill" || k == "stroke":
					if v != "none" && v != "currentColor" && !strings.HasPrefix(v, "var(--brand-illus-") {
						add("%s=%q is not an illustration role, currentColor or none", k, v)
					}
				case strings.Contains(v, "#") || strings.Contains(v, "url(") || strings.Contains(v, "data:") || strings.Contains(v, "rgb"):
					add("%s=%q holds a colour or a reference outside fill and stroke", k, v)
				}
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				add("holds text %q", strings.TrimSpace(string(t)))
			}
		}
	}
	if roots != 1 {
		add("holds %d root elements", roots)
	}
	return faults
}

var illustrationRowRe = regexp.MustCompile("(?m)^\\| `([a-z][a-z0-9-]*)` \\|")

// Every drawing keeps the drawing rules, is current against the generator
// (cmd/illusgen), is listed in ui/ILLUSTRATIONS.md, and every drawing that
// page lists exists.
func TestIllustrations(t *testing.T) {
	drawn := map[string]bool{}
	for _, d := range illus.All() {
		drawn[d.Name] = true
		got, err := fs.ReadFile(brands.Files(), "brands/backbar/illustrations/"+d.Name+".svg")
		if err != nil {
			t.Errorf("%s: %v. Run go run ./cmd/illusgen", d.Name, err)
			continue
		}
		if !bytes.Equal(got, d.SVG) {
			t.Errorf("%s.svg is not what the generator draws. Run go run ./cmd/illusgen and commit the result", d.Name)
		}
		for _, f := range illustrationFaults(d.Name, got) {
			t.Error(f)
		}
		if d.Label == "" {
			t.Errorf("%s has no accessible name", d.Name)
		}
	}
	files, _ := fs.Glob(brands.Files(), "brands/backbar/illustrations/*")
	for _, f := range files {
		if name := strings.TrimSuffix(filepath.Base(f), ".svg"); !drawn[name] || !strings.HasSuffix(f, ".svg") {
			t.Errorf("%s is not drawn by the generator", f)
		}
	}
	if got := brands.IllustrationNames(); len(got) != len(drawn) {
		t.Errorf("IllustrationNames lists %d drawings, the generator draws %d", len(got), len(drawn))
	}
	doc, err := os.ReadFile("ui/ILLUSTRATIONS.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, m := range illustrationRowRe.FindAllStringSubmatch(string(doc), -1) {
		listed[m[1]] = true
		if !drawn[m[1]] {
			t.Errorf("ui/ILLUSTRATIONS.md lists %s, which does not exist", m[1])
		}
	}
	for name := range drawn {
		if !listed[name] {
			t.Errorf("ui/ILLUSTRATIONS.md does not list %s", name)
		}
	}
	for _, name := range []string{"a symbol names a kind of thing", "an instrument shows an amount", "an illustration explains"} {
		if !strings.Contains(strings.ToLower(string(doc)), name) {
			t.Errorf("ui/ILLUSTRATIONS.md does not say %q", name)
		}
	}
	checkSharedStylesheet(t, "ui/illustrations.css")
	if fs.ValidPath("ui/illustrations.css") {
		css, _ := fs.ReadFile(brands.Files(), "ui/illustrations.css")
		for _, m := range regexp.MustCompile(`\.(bb-[a-z0-9-]+)`).FindAllStringSubmatch(stripComments(css), -1) {
			if m[1] != "bb-ui" && m[1] != "bb-engineering" && !strings.Contains(string(doc), "`"+m[1]+"`") {
				t.Errorf("ui/ILLUSTRATIONS.md does not describe %s", m[1])
			}
		}
	}
}

// The accessor returns inline markup that is decoration by default and an
// image with a name when given one, and refuses a name that is not a drawing.
func TestIllustrationAccessor(t *testing.T) {
	for _, name := range brands.IllustrationNames() {
		deco, ok := brands.Illustration(name, "")
		if !ok || !bytes.Contains(deco, []byte(`aria-hidden="true"`)) || !bytes.Contains(deco, []byte(`class="bb-illus"`)) {
			t.Errorf("%s: the decorative form is wrong", name)
		}
		named, _ := brands.Illustration(name, `A "key" & <door>`)
		if !bytes.Contains(named, []byte(`role="img" aria-label="A &quot;key&quot; &amp; &lt;door&gt;"`)) || bytes.Contains(named, []byte("aria-hidden")) {
			t.Errorf("%s: the informative form is wrong: %.200s", name, named)
		}
		if f := illustrationFaults(name, named); len(f) != 0 {
			t.Errorf("the informative form breaks the rules: %v", f)
		}
	}
	for _, bad := range []string{"", "../brand", "nope", "Stations", "stations.svg"} {
		if b, ok := brands.Illustration(bad, ""); ok || b != nil {
			t.Errorf("Illustration accepted %q", bad)
		}
	}
}

var illusToken = regexp.MustCompile(`--brand-([a-z0-9-]+):\s*(#[0-9a-f]{6})\b`)

// Every version 2 pack sets the illustration roles in light and in dark, and
// the line keeps 3:1 on every surface a drawing sits on in both themes. In
// dark the line is measurably dimmer than the text colour, the fills climb
// from the surface and none is bright, and the accent and caution are dimmed.
func TestPacksProvideIllustrationColours(t *testing.T) {
	for _, name := range brands.Names() {
		b, err := fs.ReadFile(brands.Files(), "brands/"+name+"/brand.css")
		if err != nil {
			t.Fatal(err)
		}
		css := string(b)
		if !strings.Contains(css, "a version 2 pack") {
			if strings.Contains(css, "--brand-illus-") {
				t.Errorf("%s is not a version 2 pack and sets the illustration roles", name)
			}
			continue
		}
		cut := strings.Index(css, "@media (prefers-color-scheme: dark)")
		if cut < 0 {
			t.Fatalf("%s has no dark block", name)
		}
		for mode, block := range map[string]string{"light": css[:cut], "dark": css[cut:]} {
			v := map[string]string{}
			for _, m := range illusToken.FindAllStringSubmatch(block, -1) {
				v[m[1]] = m[2]
			}
			for _, n := range tokens.IllusNames {
				if v[n] == "" {
					t.Errorf("%s %s sets no --brand-%s", name, mode, n)
				}
			}
			for _, bg := range []string{"ground", "surface", "surface-2", "illus-fill", "illus-fill-2"} {
				if c := contract.Contrast(v["illus-ink"], v[bg]); c < tokens.MinIllusInk {
					t.Errorf("%s %s: --brand-illus-ink on --brand-%s is %.2f:1, under %.1f", name, mode, bg, c, tokens.MinIllusInk)
				}
			}
			if c := contract.Contrast(v["illus-on-accent"], v["illus-accent"]); c < contract.MinText {
				t.Errorf("%s %s: --brand-illus-on-accent on --brand-illus-accent is %.2f:1", name, mode, c)
			}
			if mode != "dark" {
				continue
			}
			text, line := contract.Contrast(v["ink"], v["surface"]), contract.Contrast(v["illus-ink"], v["surface"])
			if text-line < tokens.MinIllusInkDimming {
				t.Errorf("%s dark: the drawing line is %.2f:1 and the text %.2f:1, so the line is not measurably dimmer", name, line, text)
			}
			lum := func(h string) float64 { return tokens.Luminance(h) }
			if !(lum(v["surface"]) < lum(v["illus-fill"]) && lum(v["illus-fill"]) < lum(v["illus-fill-2"])) {
				t.Errorf("%s dark: the fills do not climb from the surface", name)
			}
			for _, n := range []string{"illus-fill", "illus-fill-2"} {
				if l, _, _ := tokens.LCH(v[n]); l > 0.5 {
					t.Errorf("%s dark: --brand-%s is bright (lightness %.2f)", name, n, l)
				}
			}
			for _, n := range []string{"illus-accent", "illus-caution"} {
				if l, _, _ := tokens.LCH(v[n]); l > tokens.MaxIllusAccentL+0.005 {
					t.Errorf("%s dark: --brand-%s is lighter than %.2f", name, n, tokens.MaxIllusAccentL)
				}
			}
			if white := contract.Contrast("#ffffff", v["illus-fill-2"]); white < 8 {
				t.Errorf("%s dark: a white line would not stand out from --brand-illus-fill-2, so the fill is too bright", name)
			}
		}
	}
}

// Each drawing rule is held to a planted fault.
func TestIllustrationFaultsAreFound(t *testing.T) {
	good := string(illus.All()[0].SVG)
	if f := illustrationFaults("good", []byte(good)); len(f) != 0 {
		t.Fatalf("the check refuses a good drawing: %v", f)
	}
	faults := map[string]string{
		"a colour literal": strings.Replace(good, `<rect `, `<rect fill="#ff0000" `, 1),
		"a named colour":   strings.Replace(good, `<rect `, `<rect fill="red" `, 1),
		"a text colour":    strings.Replace(good, `var(--brand-illus-ink, currentColor)`, `var(--brand-ink, #000000)`, 1),
		"an id":            strings.Replace(good, `<g `, `<g id="a" `, 1),
		"a style":          strings.Replace(good, `<rect `, `<rect style="fill:red" `, 1),
		"a style element":  strings.Replace(good, `<g `, `<style>a{}</style><g `, 1),
		"a script":         strings.Replace(good, `<g `, `<script>x()</script><g `, 1),
		"text":             strings.Replace(good, `<g `, `<text>a</text><g `, 1),
		"a title":          strings.Replace(good, `<g `, `<title>a</title><g `, 1),
		"a raster":         strings.Replace(good, `<g `, `<image href="data:image/png;base64,AA"/><g `, 1),
		"an external file": strings.Replace(good, `<g `, `<use href="other.svg#x"/><g `, 1),
		"an event handler": strings.Replace(good, `<rect `, `<rect onclick="x()" `, 1),
		"no viewBox":       strings.Replace(good, `viewBox=`, `view=`, 1),
		"not XML":          strings.Replace(good, `</g>`, ``, 1),
	}
	for name, d := range faults {
		if len(illustrationFaults("bad", []byte(d))) == 0 {
			t.Errorf("the illustration check misses %s", name)
		}
	}
}

// TestNoPills holds the rule that no shared shape has fully rounded ends. A
// token is a flag and a kind word is a plain label.
func TestNoPills(t *testing.T) {
	pill := regexp.MustCompile(`border-radius:\s*(999+px|100vmax|[5-9]\d{2,}px)`)
	for _, name := range []string{"ui/common.css", "ui/controls.css", "ui/finder.css", "ui/illustrations.css", "ui/instruments.css", "ui/symbols.css"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if m := pill.Find(data); m != nil {
			t.Errorf("%s holds a fully rounded shape: %s", name, m)
		}
	}
	if pill.MatchString(".x { border-radius: 4px; }") || !pill.MatchString(".x { border-radius: 999px; }") {
		t.Fatal("the pill check does not tell a pill from a small corner")
	}
}
