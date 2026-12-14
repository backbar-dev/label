# Illustrations

The Backbar pack holds a set of drawings in `brands/backbar/illustrations`. A symbol names a kind of thing, such as a person, a lock or a network, and the [symbol sheet](SYMBOLS.md) holds them. An instrument shows an amount or a stage, and the five [instruments](INSTRUMENTS.md) stay five. An illustration explains an object or a choice that a reader has not met before. The owner approved the set's direction on 14 December 2026, and Interlock is its first consumer.

A drawing has to answer a question that the reader has about the page. If the page already answers that question in words, the page leaves the drawing out. The rules for drawing one are in [Creating illustrations](../design-docs/illustration-creation.md).

Load `common.css` and then `illustrations.css`, both copied unchanged from the same Label pin, inside a `bb-ui` or `bb-engineering` root. The stylesheet needs no script and no inline style, and it loads no other file.

## The drawings

The size is the drawing's own size in pixels. A drawing shrinks with its container and never grows beyond its own size.

| Name | Size | Answers | Shows |
|---|---|---|---|
| `holder-person` | 96 by 72 | Which kind of holder is one person? | One figure wearing a named pass |
| `holder-list` | 96 by 72 | Which kind of holder is a list? | A roster pinned to a department door |
| `holder-organisation` | 96 by 72 | Which kind of holder is an organisation? | A building with a flag, and its staff in front |
| `holder-card` | 96 by 72 | What is a break-glass card? | A key behind glass on a wall |
| `holder-guests` | 96 by 72 | Who are guests? | A visitor, drawn dashed, at the front desk |
| `holder-network` | 96 by 72 | What is a network? | People who are not identified, drawn dashed, inside the building |
| `break-glass` | 240 by 180 | What does a break-glass card open? | A key behind glass on a wall, and the one door it opens |
| `suspended` | 240 by 180 | Does a suspension take anything away? | A person stopped at the entrance, and the pass kept in the drawer |
| `passkey-setup` | 240 by 180 | What does a setup code do for my device? | A code on a slip, and a device that then holds a key |
| `invitation` | 240 by 180 | What happens to an invitation once it is sent? | A letter that becomes a named pass |
| `stations` | 720 by 160 | In what order is a person checked? | The five stations, Badge, Standing, Door, Team and Role, along one path |

The names of the five stations stay as text beside the drawing, because a drawing holds no text.

## Markup

A Go consumer reads a drawing with `brands.Illustration(name, label)` and writes the result into its page as trusted markup. A page cannot serve a drawing as an image, because the drawing takes its colours from custom properties, and those apply only to inline SVG.

```go
svg, _ := brands.Illustration("break-glass", "") // decoration
svg, _ := brands.Illustration("break-glass", "A key behind glass opens one door") // informative
```

```html
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 240 180" width="240" height="180" class="bb-illus" aria-hidden="true" focusable="false">…</svg>
```

A drawing is an `svg` with the class `bb-illus`. `bb-illus--centre` centres it in its container. A page that is not written in Go copies the file from the pinned module and inlines it by whatever means its templates have.

`brands.IllustrationNames()` lists the drawings.

## Accessibility

A drawing beside words that already say what it shows is decoration. It carries `aria-hidden="true"`, which is what `brands.Illustration` writes when the label is empty.

A drawing that holds information the words do not is informative. It carries `role="img"` and an `aria-label` that names what it shows, which is what `brands.Illustration` writes when it is given a label. A label is one sentence, in the way a caption is.

A drawing holds no text and no `title`. The words that a drawing refers to are real text on the page. In forced colours a drawing draws in the system's text and background colours, and the accent and the caution colour become the background, so that a dashed outline and the shape of each object carry the meaning.

## Colour

A drawing takes every colour from six custom properties, each with a fallback in the file, so that a page that sets none of them still draws the drawing from the pack's own tokens.

| Property | Used for |
|---|---|
| `--brand-illus-ink` | The line, and the solid handles, pulls and latches |
| `--brand-illus-fill` | The large masses: walls, doors and desks |
| `--brand-illus-fill-2` | The parts set into a mass, and people |
| `--brand-illus-accent` | The one point of emphasis in a drawing |
| `--brand-illus-on-accent` | A detail drawn on the accent |
| `--brand-illus-caution` | The point of emphasis where people are not identified |

Every version 2 pack generates the six properties into `brand.css`, after the tile colours, in light and in dark. In light the line is the text colour, the fills are the page's two surfaces, and the accent and the caution colour are the pack's highlight and warning. In dark the line is a softer tone of the text colour, the fills are one and two steps lighter than the surface, and the accent and the caution colour are dimmed. A version 1 pack does not set them, and its drawings use their fallbacks. The reasons and the sources are in the drawing language in [Creating illustrations](../design-docs/illustration-creation.md).

## The drawing rules

A new drawing follows these rules, and `TestIllustrations` checks the ones a program can measure.

- **One line weight.** The line is 2 pixels at every size, with round joins and ends, and it does not scale with the drawing.
- **One corner radius.** A rectangle has a corner of 2 units. A wall has none.
- **One floor line.** Every object stands on the floor line, except a drawing that is a diagram of one object.
- **Only the six properties.** A fill or a stroke is `none`, `currentColor` or one of the six properties. A colour value appears only as the fallback inside `var()`.
- **Shapes of five kinds.** A drawing holds `svg`, `g`, `rect`, `circle` and `path`. It holds no script, no style, no text, no raster image, no `id` and no reference to another file.
- **The accent once.** The accent colours the one thing the reader must see, and a drawing uses it once.
- **Original drawings.** A drawing is made for Label.

The drawings are generated from `illus/`, by `go run ./cmd/illusgen`. `make ci` runs the generator and fails when a file in `brands/` differs from the generator's output. To add a drawing, add it to `illus/drawings.go`, run the generator, add a row to the table above and add it to the showcase's illustrations page.

## What has not been checked

The drawings were looked at in Chrome only, in light and dark with the backbar pack. Forced colours, Safari and Firefox were not viewed. The fills and strokes use `var()` in SVG presentation attributes, and Safari and Firefox were not tested with them. No assistive technology was used. No user has been observed using the drawings.
