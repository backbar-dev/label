---
title: What a pack holds
summary: The five files in every pack, the colours they set, the shared status colours and fonts, and the checks every pack must pass.
weight: 1
lastmod: 2026-12-14
---

## The files

Each pack is a folder named after the pack, and every pack holds the same
five files, whether it sits in the kit's repository or in an organisation's
own. The contract's checks fail if any of them is missing.

| File | What it holds |
|---|---|
| `brand.yaml` | The pack's name, the organisation's full and short names, the header motif, the heading font, the colours a site may give its sections, and the colours of the line beneath the header |
| `brand.css` | The pack's colours and fonts as named style settings, for light and for dark |
| `logo.svg` | The logo for a light background |
| `logo-on-band.svg` | The logo for the coloured header band |
| `icon.svg` | A square icon, which an app can also serve as its browser tab icon |

## The colours

A pack's `brand.css` sets the same list of named colours in every pack, so
that a site or app can use the names without knowing which pack it has. The
named colours cover the page background and the surface of cards, the text
and the quieter muted text, the accent used for links and buttons, the
header band and a deeper shade of it, the footer, a highlight, a pale tint of
the accent, the line beneath the header, the motif drawn on the band, and a
soft wash behind the home page's opening panel.

Each pack also sets darker versions of these colours for a device in dark
mode. A site or app turns them on only if it has chosen to follow the
device into dark mode.

A version 2 pack also holds six tile colours, `--brand-tile-1` to
`--brand-tile-6`, with the ink for each. An app uses them for the lettered tile
that marks one app from another. Each keeps its hue at least 45 degrees away from
the danger, warning and success hues, so that a tile never reads as a status. See
[the symbols guide](../ui/SYMBOLS.md).

A version 2 pack also holds six illustration colours, `--brand-illus-ink`,
`--brand-illus-fill`, `--brand-illus-fill-2`, `--brand-illus-accent`,
`--brand-illus-on-accent` and `--brand-illus-caution`, after the tile colours. A
drawing takes its colours from them. In dark mode the line is softer than the
text colour and the fills are one and two steps lighter than the surface, so that a
large drawing does not glare. The generator holds the line to 3 to 1 on every
surface in both modes. The Backbar pack also holds a set of drawings in
`illustrations/`, which a Go app reads with `brands.Illustration`. See
[the illustrations guide](../ui/ILLUSTRATIONS.md) and
[the drawing language](illustration-creation.md#backbar-drawing-language).

The section colours in `brand.yaml` are used for bars and borders that mark
each section of a site. They are never used as the colour of text.

An app serves `icon.svg` from its own origin as `image/svg+xml` and links it
with `<link rel="icon" href="/icon.svg" type="image/svg+xml" sizes="any">`. A Go
app reads the file with `brands.Asset(pack, "icon.svg")`. The icon sits on its own
square, so it reads on a light or a dark tab strip. The backbar pack's icon was
rendered at 16, 32 and 180 pixels to check this.

## Version 2 packs

A pack may opt in to version 2 of the contract. A version 2 pack names five
seed colours and its choices of type, corners, density, motion, material and
texture, and every colour in light and in dark is derived from the seeds,
so that dark mode reads as well as light. Its `brand.css` is generated from
`brand.yaml` and still sets every name a version 1 pack sets. A pack that
does not opt in stays on version 1 and looks exactly as it did. The kit
holds six version-2 designs: Sailcloth, Chartroom, Helm, Harbour
Glass, Drydock and Atlas. See [the collection brief](pack-collection.md) for their
visual acceptance and the limits of consumer support. Pin a tagged release when
adopting a pack.

## The status colours

The colours for important notices, emergencies and confirmations are not part of
any pack. They sit in one shared file, `status/status.css`, which is the same
for every organisation. No organisation's palette can therefore make an
emergency look routine, and a reader who moves between organisations' sites
sees an emergency in the same colours on each.

## The fonts

The fonts are stored in the repository and served by each site and app
itself, so that no page loads anything from another website. Every font is
under the SIL Open Font License, and each licence sits beside its font. The
repository's list of fonts records where each file came from, its version
and its checksum, and the tests fail if a font file no longer matches the
checksum recorded for it.

A pack kept elsewhere can use these fonts, or ship its own in a `fonts/`
folder with each font's licence beside it. A site or app serves a pack's
own fonts from its own address, like the kit's. The neutral pack uses the
device's own fonts and needs no font files.

## The rules

The `contract` package in Label checks a pack against these
rules. The kit's tests run it on the kit's packs, and an organisation's pack
repository runs it from a test of its own. `CONTRACT.md` lists the rules in
full.

- Every pair of text and background colours keeps a contrast ratio of at
  least 4.5 to 1, in light and in dark.
- The status colours keep the same contrast against their own tints.
- Each pack has exactly one motif, which is pinstripes, dots or plain. The
  motif appears on the header band only, and the page itself stays plain.
- Every section colour and line colour in `brand.yaml` is written as a
  six-digit hex code in lower case.
- A pack's `brand.css` names the heading font that its `brand.yaml` declares.
- The pack's name in `brand.yaml` matches its folder, and is not the name
  of a pack in the kit.
- The dark colours apply only on a site or app that asks for them.
- `brand.css` loads nothing from another site and never sets a status
  colour.
- A font the pack ships is a WOFF2 file in its own `fonts/` folder, with
  its licence beside it, at most 300 KB, and named by an `@font-face` rule.
- Every drawing in `illustrations/` is a plain drawing that takes its colours
  only from the illustration colours.
- The illustration line keeps 3 to 1 on every surface a drawing sits on, in
  light and in dark.
- The logos and the icon are plain drawings, with no script and no link to
  another file or site.
