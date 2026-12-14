# Scenes

A scene is a drawing of flat filled shapes in layered planes, with no outlines. Every shape takes its colour from a named role, and the pack gives each role a day colour and a night colour. One drawing is therefore a day scene on the light theme and a night scene on the dark theme. At night the scene is lit: an open doorway takes the accent colour and light falls across the floor.

A symbol names a kind of thing, such as a person, a lock or a network, and the [symbol sheet](SYMBOLS.md) holds them. An instrument shows an amount or a stage, and the five [instruments](INSTRUMENTS.md) stay five. A scene explains an object or a choice that a reader has not met before. The owner chose this method on 14 December 2026, from the Sailcloth and Harbour Glass drawings in the showcase.

A scene has to answer a question that the reader has about the page. If the page already answers that question in words, the page leaves the scene out. A small size takes a symbol and not a scene. The rules for drawing one are in [Creating illustrations](../design-docs/illustration-creation.md#scenes-with-a-day-and-a-night).

Load `common.css` and `illustrations.css`, then the pack's `illustrations/palette.css`, all copied unchanged from the same Label pin, inside a `bb-ui` or `bb-engineering` root. The stylesheets need no script and no inline style, and they load no other file.

## What a pack holds

A pack that has scenes holds a folder, `brands/<pack>/illustrations`, with these files.

| File | What it holds |
|---|---|
| `<name>.svg` | One scene, written by hand |
| `palette.yaml` | The day colour and the night colour of every role, one role to a line |
| `palette.css` | The stylesheet that sets the roles as custom properties, written from `palette.yaml` by `go run ./cmd/packgen .` |

The palette is a file of its own, beside the scenes, and not a block in `brand.yaml`. The scenes and their colours then change together, a version 1 pack can hold scenes, and the version 2 generator and every pack's `brand.css` stay as they are.

## Three sizes of drawing

A drawing is sized to the place that holds it. The name of a file ends with its size.

| Size | Name ends | Width on the page | Use |
|---|---|---|---|
| Spot | `-spot` | 96 to 160 pixels | One object on a small backdrop shape. An empty list, or a heading that introduces an unfamiliar object. A spot is quiet and sits beside the words. |
| Vignette | `-vignette` | 240 to 360 pixels, or the width of the text for a strip | A few figures and objects on an angled backdrop shape, with no rectangle. A confirmation or an explanation inside a page. |
| Scene | no ending | The width of a panel or a screen | A whole place with a wall and a floor, in a rectangle. A first screen, a sign-in page or a page with little else on it. |

A spot and a vignette have no rectangle. Each stands on a backdrop shape in the `backdrop` roles, and the figures overlap the edge of that shape, so the drawing sits on the page and not in a box. The page gives a spot or a vignette no frame, tint or card of its own. An empty list takes a spot, and never a scene.

## The scenes

The size is the scene's `viewBox`. A scene fills the width of its container, so the container sets its size.

| Name | Size | Answers | Shows |
|---|---|---|---|
| `suspended` | 600 by 400 | Does a suspension take anything away? | A person waiting at a rope across a doorway, and their pass on an open drawer |
| `invitation` | 600 by 400 | What happens to an invitation? | A letter leaning out of a pigeonhole, and a named pass on a hook beside the pigeonholes |
| `passkey-setup` | 600 by 400 | What does a setup code do? | A slip with a six-part code under a desk lamp, and a laptop that holds a key |
| `break-glass` | 600 by 400 | What is a break-glass card, and what does it open? | A key in a glass-fronted box with a hammer on a chain, and a dashed line along the floor to one door |
| `stations` | 900 by 300 | In what order is a person checked? | Five stops along one corridor: a pass shown at a reader, a gate, a door, a team room and a row of lockers |
| `suspended-vignette` | 600 by 370 | Does a suspension take anything away? | The same subject as `suspended`, standing on an angled backdrop with no rectangle |
| `stations-vignette` | 900 by 260 | In what order is a person checked? | The same five stops as `stations`, standing on an angled backdrop with no rectangle |
| `invitation-spot` | 200 by 150 | What is an invitation? | An envelope with a small named pass |
| `break-glass-spot` | 200 by 150 | What is a break-glass card? | A key in a glass-fronted box, with its hammer |
| `passkey-setup-spot` | 200 by 150 | What does a setup code do? | A slip with a six-part code, and a laptop that holds a key |

## Markup

A Go consumer reads a scene with `brands.Scene(pack, name, label)` and writes the result into its page as trusted markup. A page cannot serve a scene as an image, because a scene takes its colours from custom properties, and those apply only to inline SVG.

```go
svg, _ := brands.Scene("backbar", "suspended", "")                            // decoration
svg, _ := brands.Scene("backbar", "suspended", "A person waits at a rope")    // informative
```

```html
<svg class="bb-scene" aria-hidden="true" focusable="false" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 400">…</svg>
```

A scene is an `svg` with the class `bb-scene`. `brands.Scene` adds the class and the accessibility attributes to the file's `svg` element, and reports false for a scene that does not exist. `brands.SceneNames(pack)` lists a pack's scenes. A page that is not written in Go copies the file from the pinned module and inlines it by whatever means its templates have.

The scene is a block, shrinks with its container and takes a small corner radius from the pack's control radius. A consumer limits its width with its own rule, for example `max-width: 300px` on the element that holds it.

## Day and night

`palette.css` sets every role as a property named `--bb-scene-<role>` on `.bb-scene`. The day colours apply by default. The night colours apply where the pack's own dark colours apply: under `prefers-color-scheme: dark`, on a page whose root element carries `data-brand-dark`.

A page therefore chooses its theme in the way it already does for `brand.css`:

- A page that follows the device keeps `data-brand-dark` on its root element, and the scene follows the device.
- A page that is forced light leaves `data-brand-dark` off, and the scene stays in the day colours on a dark device.
- A page that is forced dark sets `data-brand-dark` and changes the one dark media condition to `all`, as the showcase does for `brand.css`, and the scene takes the night colours on a light device. The showcase does the same for `palette.css`.

Each fill in the file carries its day colour as a fallback, as in `var(--bb-scene-paper, #e9ecdf)`. A page that loads no palette therefore draws the day scene. The tests hold each fallback equal to the palette's day value.

## Accessibility

A scene beside words that already say what it shows is decoration. It carries `aria-hidden="true"` and `focusable="false"`, which `brands.Scene` writes when the label is empty.

A scene that holds information the words do not is informative. It carries `role="img"` and an `aria-label` that names what it shows, which `brands.Scene` writes, escaped, when it is given a label. A label is one sentence, in the way a caption is.

A scene holds no text and no `title`. The words that a scene refers to are real text on the page.

In forced colours a scene keeps its own colours, with `forced-color-adjust: none`. The scene is a picture with its own ground, so a system colour on each shape would only make it unreadable. The words beside it carry the meaning, and the system colours apply to them.

## The roles

Every role is set for day and for night in `palette.yaml`. A colour role holds a six-digit lower-case hex colour. An opacity role holds a number from 0 to 1.

| Role | Used for |
|---|---|
| `paper` | The ground behind the whole scene |
| `wall` | The back wall |
| `wall-2` | A band across the wall |
| `floor` | The floor |
| `skirt` | The skirting along the foot of the wall |
| `sheen` | Light patches on the floor |
| `backdrop` | The shape behind a spot or a vignette, a step lighter than the page at night |
| `backdrop-2` | The floor part of a vignette's backdrop |
| `frame` | Door frames, posts and dark furniture |
| `deep` | The darkest shapes, such as shoes and shadow |
| `open` | The opening of a doorway, which is dark by day and lit at night |
| `door` | A door leaf or a cabinet |
| `pane` | Glass, and the face of a drawer |
| `accent` | The one thing the reader must notice, and light at night |
| `cream` | Light clothing, signs and paper |
| `signal` | A small indicator light |
| `rope` | A rope or a cord |
| `cloth` | A coloured garment |
| `skin` | Skin |
| `skin-shade` | Shade on skin |
| `hair` | Hair |
| `leather` | A bag or a case |
| `leather-2` | The strap or the trim of leather |
| `spill` | The opacity of the light that falls across the floor, which is 0 by day and above 0 at night |

## The rules

A new scene follows these rules, and `TestScenes` checks the ones a program can measure.

- **Filled shapes.** A scene holds `svg`, `g`, `path`, `rect`, `circle`, `ellipse` and `polygon` elements. It holds at most 3 stroked shapes, because the method is filled shapes, and the rope that crosses a doorway is one.
- **Colour only from roles.** A `fill` or a `stroke` is `none` or `var(--bb-scene-<role>, #hex)`. The role is in the palette, it is a colour role, and the fallback is the role's day value.
- **Opacity.** An `opacity` is a number from 0 to 1, or `var(--bb-scene-<role>, <day value>)` for an opacity role.
- **Every shape states its fill.** A shape with no `fill` would draw in black.
- **Nothing else.** A scene holds no script, no `style` element or attribute, no text, no raster image, no gradient, no filter, no `id`, no `class` and no reference to another file. It has a `viewBox`.
- **A size budget.** A scene file is at most 24 KB.
- **A lit night.** In the palette, the night `paper`, `wall` and `floor` have an OKLCH lightness of at most 0.30, and the day ones at least 0.70. The `open` role is dark by day and light at night, with a lightness of at least 0.75. The `spill` role is 0 by day and above 0 at night.
- **Original drawings.** A scene is drawn for Label.

## Adding a scene

1. Draw the scene as an SVG file with a `viewBox`, using only the roles in `palette.yaml`, each as `var(--bb-scene-<role>, <day colour>)`.
2. Save it as `brands/<pack>/illustrations/<name>.svg`. The name is lower-case letters, digits and hyphens.
3. Add a row for it to the table of scenes above.
4. Add its sample words to `sceneSamples` in `cmd/showcase/main.go`, so that the scenes page shows it in a panel.
5. Run `make ci`. It checks the scene against the palette and the rules above.

## Adding a role

1. Add one line to `brands/<pack>/illustrations/palette.yaml`, such as `lamp: { day: "#e8c45a", night: "#f2d14b" }`.
2. Run `go run ./cmd/packgen .` to write `palette.css`, and commit the result.
3. Add a row for the role to the table of roles above.

`make ci` fails when `palette.css` does not match `palette.yaml`.

## What has not been checked

The scene was looked at in Chrome only, in light, dark and system modes, forced light and forced dark, at 1200, 390 and 320 pixels with the backbar pack. Forced colours, Safari and Firefox were not viewed. The fills use `var()` in SVG presentation attributes, and Safari and Firefox were not tested with them. No assistive technology was used. No user has been observed using the scenes.
