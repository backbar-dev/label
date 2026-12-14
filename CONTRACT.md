# The brand pack contract

An organisation keeps its own brand pack in a repository of its own, and a
static site or app names that repository beside the pack. This file lists
what such a repository holds. The `contract` package checks every rule
here, and each pack repository runs it from a test of its own, so a pack
that passes its own tests works in every site and app made from the
templates.

There are two versions of the contract, and both are supported. A pack is
version 1 unless its `brand.yaml` says `contract: 2`; everything up to
"Version 2" below describes version 1, and a version 1 pack is checked
exactly as it always was. A pack repository meets the contract of the
vps-site-brands release that its own `go.mod` requires.

## The repository

A pack repository is a Go module and a Hugo module at once. Its root holds
these files:

| File | What it holds |
|---|---|
| `go.mod` | The module's path, which is the repository's address without `https://`, such as `github.com/your-org/site-brand`. It requires `github.com/backbar-dev/label` for the contract test. |
| `hugo.toml` | One mount, shown below, so that a static site reads the packs from `assets/brands/`. |
| `brands/<name>/` | One folder for each pack. Most repositories hold one pack. |
| `contract_test.go` | The contract test, shown below. |

```toml
# hugo.toml
[module]
  [[module.mounts]]
    source = "brands"
    target = "assets/brands"
```

```go
// contract_test.go
package sitebrand

import (
	"os"
	"testing"

	"github.com/backbar-dev/label/contract"
)

func TestContract(t *testing.T) {
	for _, p := range contract.Module(os.DirFS(".")) {
		t.Error(p)
	}
}
```

A pack repository does not hold `brands/fonts/` or `status/`. The fonts and
the status colours come from Label, which every site and app
imports as well, and a second copy would replace them.

A pack's name is lower-case letters, digits and hyphens, and starts with a
letter. A pack repository cannot use the name of a pack in Label
(`neutral` and `example`), because the two packs would then replace each
other. An organisation's short name in lower case, such as `acme`, is the
usual choice.

## The pack

Each pack folder holds five files, and may hold a `fonts/` folder with
fonts of its own.

| File | What it holds |
|---|---|
| `brand.yaml` | The pack's name, the organisation's full and short names, the header motif, the heading font, the section colours and the line colours |
| `brand.css` | The pack's colours and fonts as named settings, for light and for dark |
| `logo.svg` | The logo for a light background |
| `logo-on-band.svg` | The logo for the coloured header band |
| `icon.svg` | A square icon |

### brand.yaml

```yaml
name: acme                      # the folder's name
organisation: Acme Community Health
short_name: Acme
motif: dots                     # pinstripes, dots or plain
heading_font: Public Sans       # or "" for the device's own fonts
section_colours: ["#1d6a72", "#e8a33d", "#7b4b94", "#c4553a"]
line_colours: ["#1d6a72"]
```

- `name` matches the folder.
- `organisation` and `short_name` are one line each, of at most 80
  characters.
- `motif` is `pinstripes`, `dots` or `plain`. The motif is drawn on the
  header band only.
- `heading_font` is a font that Label serves (Figtree, Public Sans
  or Atkinson Hyperlegible Next), a font that the pack ships in its own
  `fonts/` folder, or empty for the device's own fonts.
- Every colour is `#rrggbb` in lower case.
- Each section colour keeps at least 1.6:1 against white. Section colours
  are bars and borders, never text.
- `section_colours` holds at least two colours besides `--brand-accent` and
  `--brand-highlight`, because an app takes its accents from them.
- No other field is allowed, so a misspelt field is an error.

### brand.css

The light settings sit in one `:root` rule. The dark settings sit in one
rule at the end of the file, inside
`@media (prefers-color-scheme: dark)`, and select
`:root[data-brand-dark]` only. A site or app therefore shows the dark
colours only when it sets `data-brand-dark` on `:root`, and a pack stays
light on every device otherwise.

The light rule sets each of these colours as `#rrggbb` in lower case:
`--brand-accent`, `--brand-accent-ink`, `--brand-ground`, `--brand-surface`,
`--brand-ink`, `--brand-muted`, `--brand-rule`, `--brand-band`,
`--brand-band-ink`, `--brand-band-deep`, `--brand-footer`,
`--brand-footer-ink`, `--brand-highlight`, `--brand-accent-tint` and
`--brand-accent-tint-ink`. It also sets `--brand-font-body`,
`--brand-font-heading`, `--brand-line`, `--brand-motif` and
`--brand-hero-wash`. `--brand-font-heading` names the heading font from
`brand.yaml`.

Every text colour keeps at least 4.5:1 against the background it sits on,
in light and in dark. The pairs are ink, muted and accent on the ground and
on the surface; accent ink on the accent; band ink on the band and on the
deep band; footer ink on the footer; and the tint's ink on the tint.

The only import allowed is `@import url("../fonts/fonts.css");`, for a pack
that uses the shared fonts. A brand.css holds no `url(…)` outside an
`@font-face` rule for the pack's own fonts, and refers to no other site. It never sets a `--status-` colour, because
Label fixes the important and emergency colours for every pack.

### The pack's own fonts

A pack may ship fonts that Label does not serve. Each sits in the
pack's `fonts/` folder as a WOFF2 file, with one `@font-face` rule for it
near the top of `brand.css`, before the dark block:

```css
@font-face {
  font-family: "Acme Sans";
  src: url("fonts/acme-sans.woff2") format("woff2");
  font-weight: 100 900;
  font-display: swap;
}
```

- Each rule names its family and has one `src`: `url("fonts/<file>.woff2")`,
  relative to `brand.css`. It never names another site or a file outside
  the pack.
- The family is not one that Label serves.
- Each family has its licence beside the font, as
  `fonts/OFL-<family>.txt` or `fonts/LICENSE-<family>.txt`, with the family
  in lower case and its spaces as hyphens, such as `OFL-acme-sans.txt`. A
  font goes into a pack only under a licence that allows it to be served
  from a website, such as the SIL Open Font License.
- The `fonts/` folder holds only `.woff2` files and `.txt` licences, with no
  folders, and every font file in it is named by a rule.
- Each font file is a real WOFF2 file of at most 300 KB, and a pack's fonts
  come to at most 1 MB. A Latin subset of a variable font, such as the
  files Fontsource publishes, is well within both.

A static site serves the pack's fonts from its own address, and an app
copies the heading font into its own files, so no page fetches a font from
another site and a Content-Security-Policy of `font-src 'self'` allows them.
An app uses the pack's heading font only; its body text stays Atkinson
Hyperlegible Next unless the app's own generator also copies the body font.

### The SVG files

The three SVG files are plain drawings. Each starts with an `<svg>` element
that has a `viewBox`, and each is under 100 KB. They hold no script, no
event handler, no embedded page and no link to another file or site. The
icon is square.

An organisation's real logo goes into its pack only with that
organisation's permission.

## Starting a pack repository

1. Create the repository, such as `your-org/site-brand`. It may be private.
2. Copy `brands/example/` from Label to `brands/<name>/`, and
   change `name:` in its `brand.yaml` to match.
3. Add `hugo.toml` and `contract_test.go` from above, then run
   `go mod init github.com/your-org/site-brand` and
   `go get github.com/backbar-dev/label@latest`.
4. Set the colours, fonts and logos, and run `go test ./...` until it
   passes. `go run github.com/backbar-dev/label/cmd/packcheck .`
   prints the same problems.
5. Commit, and tag a release such as `v0.1.0`. Sites and apps name the
   pack by that tag.

## Naming the pack from a site or app

A site names its pack in `site.yaml`:

```yaml
brand:
  name: acme
  module: github.com/your-org/site-brand
```

An app names its pack in `brand/brand.yaml`, with the release to copy:

```yaml
pack:
  name: acme
  module: github.com/your-org/site-brand
  version: v0.1.0
```

Each template's own documentation gives the commands that copy the pack
into the site or app. Both keep the copy in their own repository, so the
server builds them without the network and without access to the pack
repository.

## Version 2

A pack opts in to version 2 by writing `contract: 2` in its `brand.yaml`.
The repository, the SVG files, the pack's own fonts and the module checks
are the same as in version 1. What changes is `brand.yaml`, which declares
choices, and `brand.css`, which is generated from it and never written by
hand.

```yaml
contract: 2
name: acme
organisation: Acme Community Health
short_name: Acme
colour:
  primary: "#1b3a6b"        # buttons, links and the band
  highlight: "#f2c230"      # the current place, the focus halo, one word
  accents: ["#2b7a9b", "#2f855a", "#b5302a"]
  neutral: "#2a3f5f"        # the hue that tints the greys
  neutral_chroma: 0.01      # 0 to 0.02
  muted_contrast: 7         # optional, 5 to 7.5: muted text's contrast on every surface
  light_ground: 0.975       # optional, 0.95 to 1: the light page's OKLCH lightness
  light_surface_2: 0.95     # optional, 0.93 to 0.98
  dark_ground: 0.2          # optional, 0.17 to 0.24
  dark_neutral_chroma: 0.03 # zero inherits neutral_chroma, positive values up to 0.05 override it
  signals: true             # optional: add the signal tokens (see "Signal colours")
  targets:                  # optional: colours the designers want, reported against only
    dark_ground: "#0b1220"
  band: "#1b3a6b"           # optional: the light header band, if not the primary
  footer: band              # band or surface-2
type:
  heading: Unbounded        # a face the kit serves or the pack ships
  body: Atkinson Hyperlegible Next   # one of the vetted faces below
  figures: ""               # empty, or a vetted monospaced face (IBM Plex Mono)
  body_size: 17             # 16 to 19
  heading_weight: 600       # 500 to 800
  heading_tracking: -0.02   # -0.03 to 0, in em
shape:
  layer: 18                 # cards and sheets, at most 18
  control: 12               # buttons and fields: at most a quarter of the control's height
  small: 4                  # tags and chips, at most 6
  border: 1                 # 1 or 2
density: default            # compact (40 px controls, 44 on phones), default (48) or comfortable (52)
motion: expressive          # productive, standard or expressive
material: layers            # layers, glass, paper or sheet
navigation: top             # top or sidebar, on wide screens; phones always take a tab bar
masthead: band              # optional: plain (the default) or band, the header band in apps
texture: none               # none, or edge for the edge strip
states: symbols             # symbols, or shapes in an operator pack (material paper or sheet)
units: plain                # plain ("61%") or si ("61 %")
dark: true                  # whether apps follow the device into dark mode
motif: plain                # a site's header band: plain, pinstripes or dots
section_colours: ["#1b3a6b", "#2b7a9b", "#2f855a", "#b5302a"]
line_colours: ["#1b3a6b"]
```

`muted_contrast` holds muted text above the floors. Without it, muted
text is solved to 5:1 in light and 6:1 in dark, which is the least the
checks allow; a pack whose readers scan secondary lines at a glance, such
as times and dates, can ask for up to 7.5:1. Dark mode never goes below
its 6:1 floor.

`masthead` decides how an app on the pack draws its bar. `plain`, the
default, is a bar in the pack's material. `band` keeps the pack's header
band in apps, as its sites draw it: the band colour, the motif towards
the right-hand end and the line beneath. A site always draws the band.

`dark_neutral_chroma` is the chroma of dark mode's ground, surfaces and
rules, so that light can stay near neutral while dark carries a colour such as
navy. Zero and omission both use `neutral_chroma`. Positive values up to 0.05
override it. The warm-hue cap on dark chroma still
applies.

### Tile colours

Every version 2 pack's `brand.css` holds, after the other tokens, `--brand-tile-1` to
`--brand-tile-6` and `--brand-tile-1-ink` to `--brand-tile-6-ink`. The generator
writes them, and they are the same in every pack, so that no seed can bring a
tile close to a status colour. Each tile keeps at least 45° of OKLCH hue from
the danger, warning and success hues in light and in dark, and its ink reaches
4.5:1 on it. An app draws the lettered tile with `bb-tile` from
[`ui/symbols.css`](ui/SYMBOLS.md). A pack author sets nothing for them.

### Illustration colours

Every version 2 pack's `brand.css` ends each block with `--brand-illus-ink`,
`--brand-illus-fill`, `--brand-illus-fill-2`, `--brand-illus-accent`,
`--brand-illus-on-accent` and `--brand-illus-caution`. The generator derives
them from the pack's own tokens, so that a pack author sets nothing for them.
In light they are the text colour, the two surfaces, the highlight, the ink on
the highlight and the warning. In dark the line is a softer tone of the text
colour, the fills are one and two steps lighter than the surface, and the accent
and the caution colour are dimmed. The line keeps 3:1 on the ground, both
surfaces and both fills in both modes, and in dark it is at least 2 below the
text colour's ratio on the surface. The ink on the accent reaches 4.5:1. An app
draws the Backbar pack's drawings with [`ui/illustrations.css`](ui/ILLUSTRATIONS.md).

### Version 2.1: optional additions

Everything below is optional, and a version 2 pack that uses none of it
generates the same `brand.css`, byte for byte, as before. The contract
number stays 2.

**Signal colours.** A dark fill keeps its chroma at or below 0.13, so that a
large area does not glow. With `signals: true`, `brand.css` also holds
`--brand-signal-highlight` and `--brand-signal-accent-1` to `-3`. In dark a
signal may reach OKLCH chroma 0.18; in light each is deepened until it
passes. Every signal reaches 3:1 on the ground and both surfaces, in both
modes. A signal colours a thin mark and never a fill or text: chart lines, the
focus ring, the current-place marker and a small state shape. Large areas,
badges that carry words and any text keep the ordinary tokens.

**Fonts are vetted by criteria.** A body face has equal-width digits by default
or through the OpenType `tnum` feature, an x-height of at least 0.47 em, a 0 distinct from O and 1, l and I
distinct from each other, an open licence (SIL OFL or similar) and a place to
serve from, the kit or the pack's own fonts folder. A figures face is
monospaced, with the same legibility and licence rules. The registry in
package `contract` (`VettedFonts`) lists each vetted face with a note on how it
meets the criteria; `type.body` and `type.figures` accept the faces it marks
eligible. A body face registered with an exception for similar glyphs requires
a separate vetted figures face.

**Two more SVG files.** `mark.svg` is the mark alone, for small places such as
an avatar, and `logo-dark.svg` is the logo for a dark ground. Both follow the
rules of the other SVG files. A site or app that finds them in the pack uses
them (`brands.Asset(pack, "mark.svg")`), and otherwise falls back to
`logo.svg`, or `logo-on-band.svg` on a dark ground.

**Targets and the drift report.** `colour.targets` maps a role to the hex the
designers want, for example `dark_ground`, `dark_surface`, `light_ink` or
`highlight_dark` (a mode, then a token name with its hyphens as underscores,
in either order). `packgen` prints each derived colour's OKLab distance (times
100) from its target and, beyond 2, names the limit or field behind the
difference: the lightness field, a fixed step, a chroma cap or the neutral's
hue. The report never fails a check and does not change a colour.

**A project's own identity pack may live in the kit.** The kit holds packs
for the platform's own use, such as `backbar`, which is Backbar's identity
rather than a demonstration. An organisation that is not part of the
platform keeps its pack in a repository of its own, as before.

`go run github.com/backbar-dev/label/cmd/packgen .` writes each
version 2 pack's `brand.css`: every colour in light, every colour in dark
inside the block that a site turns on only by choice, the type, corner,
density and motion settings (named `--brand-…`), and every name that
version 1 sets, so that a template that reads version 1 keeps working. The
contract check fails when `brand.css` differs from what `brand.yaml`
generates.

### The colour method

Each seed is converted to OKLCH, and every colour is a tone of a seed: the
seed's hue kept, its lightness set to a fixed step for its role, and its
chroma capped and then reduced until it fits in sRGB. Nothing is mixed in
sRGB. Where a pair falls short, the method moves the lightness one step at a
time until it passes. Package `tokens` holds the method, and its tests hold
it to the reference implementation in the Backbar design documents.

### The checks

Each check fails with a sentence that names the field or the pair, the mode
and the ratio.

1. Every field is one the contract names, and every value is in range.
2. Twenty-seven text pairs reach 4.5:1 in light and in dark; muted text
   reaches 5:1 in light and 6:1 in dark.
3. Eight non-text pairs reach 3:1: the edge on the ground and the surface,
   the focus ring on both, and the primary and state fills.
4. The dark ground is not black (OKLCH lightness at least 0.17), the dark
   ink is not white (at most 0.95), the dark surfaces step up, no dark fill
   has chroma above 0.13, and each dark tint stays within 5° of its seed's
   hue.
5. With `muted_contrast`, muted text reaches it on the ground, both
   surfaces and the primary tint, in light and in dark.
6. The pill rule: a control's corners are at most a quarter of its height
   at the pack's density, a tag's at most 6 px, and the three radii nest.
7. With `texture: edge`, the strip reaches 3:1 against its region, and ink
   and muted text on the region reach 4.5:1, in both modes.
8. The body face is a vetted body face, the figures face a vetted figures
   face, and every face named is served by the kit or shipped by the pack.
9. With `signals: true`, every signal keeps 3:1 on the ground and both
   surfaces in both modes, and no dark signal has chroma above 0.18.
10. The tile colours reach 4.5:1 for their ink and keep 45° of hue from the
   danger, warning and success hues, in both modes.
11. The illustration line keeps 3:1 on every surface a drawing sits on, and in
    dark it is measurably dimmer than the text colour, in both modes.
