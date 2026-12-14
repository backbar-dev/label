// Package illus draws the Backbar pack's illustrations. Each drawing is a
// flat front view on one floor line, made from the shared primitives here:
// one line weight, one corner radius and one floor line. Every colour is a
// custom property with a fallback, so that a pack's illustration roles
// (tokens.IllusNames) decide the colours and a pack without them still
// draws. cmd/illusgen writes the drawings to brands/backbar/illustrations,
// and the tests check that they are current. The rules are in
// design-docs/illustration-creation.md.
package illus

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Line is the one line weight, in pixels at every size.
const Line = 2

// Corner is the one corner radius, in drawing units.
const Corner = 2

// A Fill is one of the colour roles a shape can take.
type Fill int

const (
	None    Fill = iota // an outline only
	Tint                // the large masses: walls, doors, desks
	Paper               // the small parts set into a mass, and people
	Accent              // the one point of emphasis
	Caution             // replaces the accent where people are not identified
	Ink                 // a solid handle, pull or latch
)

var fills = map[Fill]string{
	None:    "none",
	Tint:    "var(--brand-illus-fill, var(--brand-surface-2, #eff4fc))",
	Paper:   "var(--brand-illus-fill-2, var(--brand-surface, #ffffff))",
	Accent:  "var(--brand-illus-accent, var(--brand-highlight, #f2d14b))",
	Caution: "var(--brand-illus-caution, var(--brand-warning, #a86a00))",
	Ink:     "var(--brand-illus-ink, currentColor)",
}

// onAccent is the line for a detail drawn on the accent.
const onAccent = "var(--brand-illus-on-accent, var(--brand-ink, #1a1f29))"

// A Drawing is one illustration.
type Drawing struct {
	Name string
	W, H int
	// Name for assistive technology when the drawing is informative.
	Label string
	SVG   []byte
}

type opts struct {
	dash bool
	sw   float64
	r    float64
	on   bool
}

// An Option changes one shape.
type Option func(*opts)

// Dashed draws an unidentified person, or a link that is only shown.
func Dashed() Option { return func(o *opts) { o.dash = true } }

// Heavy draws a frame a little heavier than the line.
func Heavy(w float64) Option { return func(o *opts) { o.sw = w } }

// Square draws a wall or other shape with no rounded corner.
func Square() Option { return func(o *opts) { o.r = 0 } }

// Radius draws a corner other than the one corner radius.
func Radius(r float64) Option { return func(o *opts) { o.r = r } }

// OnAccent draws a line that lies on the accent.
func OnAccent() Option { return func(o *opts) { o.on = true } }

// D collects shapes.
type D struct{ b strings.Builder }

func n(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

func (d *D) attrs(f Fill, os []Option, defR float64) (string, opts) {
	o := opts{r: defR}
	for _, x := range os {
		x(&o)
	}
	var a strings.Builder
	if f != None {
		a.WriteString(` fill="` + fills[f] + `"`)
	}
	if o.on {
		a.WriteString(` stroke="` + onAccent + `"`)
	}
	if o.sw != 0 {
		a.WriteString(` stroke-width="` + n(o.sw) + `"`)
	}
	if o.dash {
		a.WriteString(` stroke-dasharray="4 3"`)
	}
	a.WriteString(` vector-effect="non-scaling-stroke"`)
	return a.String(), o
}

// Rect draws a rectangle, with the one corner radius unless told otherwise.
func (d *D) Rect(x, y, w, h float64, f Fill, os ...Option) {
	a, o := d.attrs(f, os, Corner)
	rx := ""
	if o.r != 0 {
		rx = ` rx="` + n(o.r) + `"`
	}
	fmt.Fprintf(&d.b, `<rect x="%s" y="%s" width="%s" height="%s"%s%s/>`, n(x), n(y), n(w), n(h), rx, a)
}

// Circle draws a head, a ring or a pin.
func (d *D) Circle(cx, cy, r float64, f Fill, os ...Option) {
	a, _ := d.attrs(f, os, 0)
	fmt.Fprintf(&d.b, `<circle cx="%s" cy="%s" r="%s"%s/>`, n(cx), n(cy), n(r), a)
}

// Path draws a path.
func (d *D) Path(p string, f Fill, os ...Option) {
	a, _ := d.attrs(f, os, 0)
	fmt.Fprintf(&d.b, `<path d="%s"%s/>`, p, a)
}

// Line draws a straight line.
func (d *D) Line(x1, y1, x2, y2 float64, os ...Option) {
	d.Path(fmt.Sprintf("M%s %sL%s %s", n(x1), n(y1), n(x2), n(y2)), None, os...)
}

// Floor draws the one floor line.
func (d *D) Floor(x1, x2, y float64) { d.Line(x1, y, x2, y) }

// Person draws a head and shoulders with no face and no hands.
func (d *D) Person(cx, top, h float64, f Fill, os ...Option) {
	hr := h * 0.17
	w := h * 0.56
	r := h * 0.14
	bt := top + h*0.38
	b := top + h
	x0, x1 := cx-w/2, cx+w/2
	d.Circle(cx, top+hr, hr, f, os...)
	d.Path(fmt.Sprintf("M%s %sV%sQ%s %s %s %sH%sQ%s %s %s %sV%sZ", n(x0), n(b), n(bt+r), n(x0), n(bt), n(x0+r), n(bt), n(x1-r), n(x1), n(bt), n(x1), n(bt+r), n(b)), f, os...)
}

// Key draws a key lying down, ring at (x, y), scaled by k. Its line is the
// ink for a detail on the accent, so that it stays whole on dark.
func (d *D) Key(x, y, k float64) {
	d.Circle(x, y, 7*k, Accent, OnAccent())
	d.Rect(x+7*k, y-2.5*k, 20*k, 5*k, Accent, Radius(1), OnAccent())
	d.Rect(x+20*k, y+2*k, 5*k, 7*k, Accent, Radius(1), OnAccent())
	d.Rect(x+12*k, y+2*k, 5*k, 6*k, Accent, Radius(1), OnAccent())
	d.Circle(x, y, 2.5*k, Paper)
}

// HangingKey draws a key hanging from its ring at (x, y), scaled by k.
func (d *D) HangingKey(x, y, k float64) {
	d.Circle(x, y, 7*k, Accent, OnAccent())
	d.Rect(x-2.5*k, y+7*k, 5*k, 22*k, Accent, Radius(1), OnAccent())
	d.Rect(x+2.5*k, y+19*k, 7*k, 5*k, Accent, Radius(1), OnAccent())
	d.Rect(x+2.5*k, y+26*k, 7*k, 5*k, Accent, Radius(1), OnAccent())
	d.Circle(x, y, 2.5*k, Paper)
}

// svg wraps the shapes in one group that carries the line.
func (d *D) svg(w, h int) []byte {
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" class="bb-illus" aria-hidden="true" focusable="false"><g fill="none" stroke="var(--brand-illus-ink, currentColor)" stroke-width="%d" stroke-linejoin="round" stroke-linecap="round">%s</g></svg>`+"\n", w, h, w, h, Line, d.b.String()))
}

type spec struct {
	name  string
	w, h  int
	label string
	draw  func(*D)
}

// All is every drawing, in the order the guide lists them.
func All() []Drawing {
	var out []Drawing
	for _, s := range specs {
		var d D
		s.draw(&d)
		out = append(out, Drawing{Name: s.name, W: s.w, H: s.h, Label: s.label, SVG: d.svg(s.w, s.h)})
	}
	return out
}
