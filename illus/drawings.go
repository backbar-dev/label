package illus

import "fmt"

var specs = []spec{
	{"suspended", 240, 180, "A suspended person waits at the entrance, and the pass stays in the drawer", suspended},
	{"break-glass", 240, 180, "A break-glass card: the key behind glass on the wall opens one door", breakGlass},
	{"passkey-setup", 240, 180, "A setup code from an administrator lets a device add a passkey", passkeySetup},
	{"invitation", 240, 180, "An invitation: a letter that becomes a named pass", invitation},
	{"stations", 720, 160, "The five stations of admission: Badge, Standing, Door, Team and Role", stations},
	{"holder-person", 96, 72, "A person: one figure wearing a named pass", holderPerson},
	{"holder-list", 96, 72, "A list: a roster pinned to a department door", holderList},
	{"holder-organisation", 96, 72, "A trusted organisation: a building with a flag, and its staff standing in front", holderOrganisation},
	{"holder-card", 96, 72, "A break-glass card: the key behind glass on the wall", holderCard},
	{"holder-guests", 96, 72, "Guests: an unidentified visitor at the front desk", holderGuests},
	{"holder-network", 96, 72, "A network: unidentified people already inside the building", holderNetwork},
}

func holderOrganisation(d *D) {
	d.Floor(4, 92, 64)
	d.Rect(8, 18, 34, 46, Tint, Square())
	for _, p := range [][2]float64{{14, 25}, {28, 25}, {14, 37}, {28, 37}} {
		d.Rect(p[0], p[1], 8, 8, Paper, Radius(1))
	}
	d.Rect(21, 50, 8, 14, Paper, Radius(1))
	d.Line(25, 18, 25, 8)
	d.Rect(25, 6, 13, 8, Accent, Square())
	for _, cx := range []float64{57, 71, 85} {
		d.Person(cx, 40, 24, Paper)
	}
}

func holderList(d *D) {
	d.Floor(4, 92, 64)
	d.Rect(26, 6, 44, 58, Tint, Square())
	d.Rect(36, 14, 24, 34, Paper)
	for _, y := range []float64{23, 32, 41} {
		d.Rect(40, y-2, 4, 4, None, Square())
		d.Line(48, y, 56, y)
	}
	d.Circle(48, 14, 3.5, Accent)
	d.Rect(61, 46, 4, 10, Ink, Radius(1))
}

func holderPerson(d *D) {
	d.Floor(4, 92, 64)
	d.Person(48, 8, 56, Paper)
	d.Line(43, 31, 45, 36)
	d.Line(53, 31, 51, 36)
	d.Rect(38, 36, 20, 16, Accent)
	d.Line(42, 42, 54, 42, OnAccent())
	d.Line(42, 47, 50, 47, OnAccent())
}

func holderGuests(d *D) {
	d.Floor(4, 92, 64)
	d.Person(26, 16, 48, Paper, Dashed())
	d.Rect(48, 40, 42, 24, Tint, Square())
	d.Rect(58, 32, 22, 8, Caution, Radius(1))
}

func holderNetwork(d *D) {
	d.Floor(4, 92, 64)
	d.Rect(12, 8, 72, 56, Tint, Square())
	d.Rect(12, 8, 72, 8, Caution, Square())
	for _, cx := range []float64{29, 48, 67} {
		d.Person(cx, 30, 28, Paper, Dashed())
	}
}

// keyBox draws a glass-fronted key box on a wall: a frame, a pane with a
// glint across it, and the key hanging from a hook behind the glass. (x, y)
// is the box's top left, w by h its size and k the key's scale.
func keyBox(d *D, x, y, w, h, k float64) {
	d.Rect(x, y, w, h, Paper)
	inset := 6.0
	d.Rect(x+inset, y+inset, w-2*inset, h-2*inset, Tint, Radius(1))
	cx := x + w/2
	if w < 60 {
		// Small: the key alone, with no hook and no glint.
		d.HangingKey(cx-2, y+inset+4+7*k, k)
		return
	}
	d.Circle(cx, y+inset+5, 2, Ink)
	d.HangingKey(cx, y+inset+5+7*k+2, k)
	d.Line(x+w-inset-14, y+inset+4, x+w-inset-5, y+inset+15)
	d.Line(x+w-inset-8, y+inset+4, x+w-inset-5, y+inset+8)
}

func breakGlass(d *D) {
	d.Floor(10, 230, 160)
	// The door the key opens.
	d.Rect(14, 40, 62, 120, Tint, Square())
	d.Rect(20, 48, 50, 112, Paper, Radius(1))
	d.Rect(58, 94, 6, 16, Ink, Radius(1))
	// The wall beside it, with the box mounted at head height and the
	// hammer on its chain.
	d.Rect(104, 16, 126, 144, Tint, Square())
	keyBox(d, 122, 34, 84, 88, 1.3)
	d.Line(214, 38, 214, 66, Dashed())
	d.Rect(207, 66, 14, 7, Ink, Radius(1))
	d.Rect(212, 73, 4, 20, Paper, Radius(1))
	d.Line(124, 82, 77, 102, Dashed())
}

func holderCard(d *D) {
	d.Floor(4, 92, 64)
	d.Rect(8, 4, 80, 60, Tint, Square())
	keyBox(d, 26, 8, 44, 52, 0.85)
}

func suspended(d *D) {
	d.Floor(10, 230, 160)
	d.Rect(86, 44, 56, 116, Tint, Square())
	d.Rect(94, 52, 40, 108, Paper, Radius(1))
	d.Rect(122, 100, 5, 14, Ink, Radius(1))
	d.Person(32, 70, 90, Paper)
	for _, x := range []float64{64, 150} {
		d.Rect(x-7, 152, 14, 8, Paper, Radius(1))
		d.Line(x, 152, x, 112)
		d.Circle(x, 108, 4, Paper)
	}
	d.Path("M64 108Q107 134 150 108", None, Heavy(3))
	d.Rect(176, 100, 50, 60, Tint, Radius(1))
	d.Rect(186, 72, 32, 38, Accent)
	d.Line(192, 82, 212, 82, OnAccent())
	d.Line(192, 89, 204, 89, OnAccent())
	d.Rect(176, 106, 50, 28, Paper, Radius(1))
	d.Rect(192, 116, 18, 4, Ink, Radius(1))
	d.Rect(176, 134, 50, 26, Tint, Radius(1))
	d.Rect(192, 144, 18, 4, Ink, Radius(1))
}

func passkeySetup(d *D) {
	d.Rect(12, 62, 92, 60, Paper)
	for j := 0; j < 6; j++ {
		d.Rect(float64(20+j*13), 76, 10, 16, None, Radius(1))
	}
	d.Line(20, 106, 96, 106)
	d.Path("M110 92H132M124 84L134 92L124 100", None)
	d.Rect(142, 42, 82, 66, Tint, Radius(3), Heavy(2.5))
	d.Rect(150, 50, 66, 50, Paper, Radius(1))
	d.Rect(134, 108, 98, 10, Paper, Radius(1))
	d.Key(166, 76, 1.4)
}

func invitation(d *D) {
	d.Rect(14, 62, 92, 66, Paper)
	d.Path("M14 62L60 100L106 62", None)
	d.Path("M116 96H134M128 88L137 96L128 104", None)
	d.Rect(150, 22, 66, 128, Accent, Radius(3), Heavy(2.5))
	d.Rect(172, 30, 22, 6, Paper, Radius(1))
	d.Circle(183, 68, 13, Paper)
	d.Path("M160 118V112Q160 98 172 98H194Q206 98 206 112V118Z", Paper)
	d.Line(164, 132, 202, 132, OnAccent())
}

func stations(d *D) {
	d.Floor(8, 712, 134)
	cx := func(i int) float64 { return float64(72 + 144*i) }
	// Badge.
	c := cx(0)
	d.Path(fmt.Sprintf("M%s 6L%s 22M%s 6L%s 22", n(c-12), n(c-6), n(c+12), n(c+6)), None)
	d.Rect(c-26, 22, 52, 76, Paper)
	d.Rect(c-8, 27, 16, 5, None, Radius(1))
	d.Circle(c, 56, 10, Paper)
	d.Path(fmt.Sprintf("M%s 90V82Q%s 70 %s 70H%sQ%s 70 %s 82V90Z", n(c-18), n(c-18), n(c-8), n(c+8), n(c+18), n(c+18)), Paper)
	// Standing.
	standing(d, cx(1))
	// Door with a swipe reader.
	c = cx(2)
	d.Rect(c-30, 22, 60, 112, Tint, Square())
	d.Rect(c-23, 30, 46, 104, Paper, Radius(1))
	d.Rect(c+34, 66, 16, 28, Paper)
	d.Line(c+37, 74, c+47, 74)
	d.Circle(c+42, 86, 2.5, Ink)
	d.Rect(c+12, 78, 5, 16, Ink, Radius(1))
	// Team room and filing cabinet.
	c = cx(3)
	d.Rect(c-54, 24, 108, 110, Tint, Square())
	d.Rect(c+8, 62, 38, 72, Paper, Radius(1))
	for _, y := range []float64{62, 86, 110} {
		d.Line(c+8, y, c+46, y)
	}
	for _, y := range []float64{74, 98, 122} {
		d.Line(c+22, y, c+32, y)
	}
	d.Person(c-24, 70, 64, Paper)
	// Role: three doors, one open.
	c = cx(4)
	for i, x := range []float64{c - 54, c - 14, c + 26} {
		if i == 1 {
			d.Rect(x, 44, 28, 90, None, Square())
			d.Path(fmt.Sprintf("M%s 44L%s 52V126L%s 134", n(x), n(x+14), n(x)), Paper)
		} else {
			d.Rect(x, 44, 28, 90, Tint, Square())
			d.Rect(x+19, 84, 4, 12, Ink, Radius(1))
		}
	}
	// The path across the floor, with a stop at each station.
	d.Rect(8, 144, 704, 8, Accent, Radius(1))
	for i := 0; i < 5; i++ {
		d.Circle(cx(i), 148, 6, Paper)
	}
}

// standing draws the Standing station: a gate arm across the entrance, which
// stops one person at a time until the register allows them in.
func standing(d *D, c float64) {
	d.Rect(c-44, 50, 14, 84, Tint, Square())
	d.Rect(c+30, 50, 14, 84, Tint, Square())
	d.Rect(c-30, 76, 60, 7, Paper, Radius(1))
	d.Circle(c-30, 79.5, 3.5, Ink)
	d.Rect(c+33, 60, 8, 12, Paper, Radius(1))
	d.Circle(c+37, 66, 1.5, Ink)
	d.Line(c-37, 50, c-37, 40)
	d.Line(c+37, 50, c+37, 40)
}
