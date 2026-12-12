---
title: Adding a pack
summary: How an organisation starts a pack repository of its own, the test that checks it, and the rule that a real logo goes in only with the organisation's permission.
weight: 3
lastmod: 2026-12-05
---

## The steps

An organisation's pack lives in a repository that the organisation owns,
such as `your-org/site-brand`. The repository may be private, and the kit's
repositories need no change. `CONTRACT.md` in vps-site-brands lists every
file the repository holds and every rule a pack must pass.

The pack's author copies the example pack's folder into the new repository
under a name of the organisation's own, in lower case, and changes the name
in its `brand.yaml` to match. A pack cannot take the name of a pack in the
kit, because the two would replace each other on a site that imports both.
The author adds the repository's `go.mod`, a `hugo.toml` with the one
mount the contract shows, and a test of three lines that runs the
contract's checks.

The author then sets the colours in `brand.css` and runs `go test`. The test
measures every pair of text and background colours, checks the dark block,
the fonts, the section colours and the logos, and prints each problem with
what to change. Once the test passes, the author tags a release such as
`v0.1.0`, and each site and app can name the pack as
[Choosing a pack](choosing-a-pack.md) describes.

## Fonts

A pack's heading font is one that vps-site-brands serves (Figtree, Public
Sans or Atkinson Hyperlegible Next), or one that the pack ships itself. A
pack may also leave the heading font empty and use the device's own fonts.

A pack that ships a font keeps it in its own `fonts/` folder as a WOFF2
file, with the font's licence beside it and an `@font-face` rule for it in
`brand.css`. The contract's test refuses a font without its licence, a file
that is not WOFF2, a font over 300 KB, and a rule that points anywhere but
the pack's own folder. A site and an app each serve the font from their
own address, so the font never loads from another site.

## Logos

The logos in the kit's packs are placeholders, drawn for the platform. An
organisation's real logo goes into its own pack only with that
organisation's permission. When permission is given, the logo is supplied
in the three forms every pack holds: one for a light background, one for
the coloured header band, and a square icon.
