---
title: Creating illustrations
summary: Pack-specific drawing rules, reusable SVG assets and a practical review cycle.
weight: 10
lastmod: 2026-12-14
---

# Creating illustrations

An illustration is part of a design language. Start with the job it does for a
reader, then use that language's geometry, colour and level of detail. The
current examples are original SVG drawings embedded in the showcase. The
Backbar pack's drawing set has its own generator and accessor, described under
[the Backbar drawing language](#backbar-drawing-language). This guide does not
establish an asset loader, generator or schema for any other pack.

Use a drawing to identify an activity, explain an object or support a choice.
Use ordinary icons for familiar controls and charts for measured values. Label's
[symbol sheet](../ui/SYMBOLS.md) holds the interface symbols an app can take,
drawn on one grid with one line weight. An app takes a symbol from the sheet
before it draws a loose one, and a new symbol joins the sheet. A pack
does not need a large illustration on every page. The [design-voice guidance](design-voice.md)
on shape grammar and purposeful imagery applies here too. There is no fixed
quota on illustrations; review their contribution to the actual screen.

## Describe the drawing language

Keep these choices in the pack's design brief, with one reference drawing:
purpose and suitable subjects; geometric shapes and line weight; perspective;
colour roles and theme treatment; detail at the smallest intended size; treatment
of people; and cases where imagery should be omitted. Reuse existing licensed
icons consistently instead of inventing a second control vocabulary.

The current collection provides these starting points. They are candidate
directions whose use in another app still needs review.

| Language | Drawing rules | Useful role and limit |
|---|---|---|
| Sailcloth | Warm editorial shapes, simplified people, broad cut-paper areas, navy identity and selective yellow accents. Keep faces and equipment readable without fine detail. | Show a community activity and help someone recognise what they would join. Do not imply a depicted crew is real. |
| Chartroom | Rounded geometric objects, coordinated tonal fills and sparse internal detail. Fit the drawing to the selected record's container. | Identify the subject of a request; keep the request and next action prominent. |
| Drydock | Strong ink outlines, sparse ochre emphasis, leader lines and numbered parts. Use consistent line weights and separate component views. | Connect equipment parts to checks. Illustrative hardware must not be presented as a manufacturer-approved assembly or safety instruction. |
| Harbour Glass | Layered silhouettes, gentle translucency, restrained reflections and open space. Keep text on a surface where it remains readable. | Establish a setting while people choose a session. Atmospheric art must not imply current weather or availability. |
| Atlas | Restrained diagrams or maps, fine but readable rules and direct captions. Use imagery only when the text benefits. | Explain a relationship or location. Record provenance and distinguish schematic geography from a navigational map. |
| Helm | Calibrated charts, labelled axes and values, clear gaps and units. Follow the evidence rather than decorative rhythm. | Explain measured behaviour. Do not invent plausible-looking traces to fill space; mark synthetic examples. |

Nautical names do not require nautical subject matter. For another organisation,
retain the drawing rules and choose a subject from its actual work. Published
systems can inform technique; do not copy another organisation's illustrations,
logos or distinctive characters as if they were original assets.

## Create, review, reuse

1. **Brief the image.** State its purpose, placement, intended display sizes and
   whether it conveys information or supplies atmosphere. Identify the text or
   controls that must remain understandable without it. Choose the pack's drawing
   rules before drawing.
2. **Make the smallest useful composition.** For simple shapes and diagrams, use
   editable SVG. Use raster tools when the subject calls for photographic or
   painterly detail. Do not wrap a bitmap in an SVG and call it editable vector
   work. Review any generated output as a candidate, including anatomy and object
   relationships; generation is not validation.
3. **Inspect it in the screen.** Review at the actual desktop and phone sizes,
   supported themes and enlarged text. Check balance with the first task and
   legibility of important detail. A beautiful standalone drawing can still make
   the page harder to use. Use side-by-side alternatives only for a meaningful
   unresolved choice.
4. **Check meaning and behaviour.** Give informative images an accessible name
   and provide a text equivalent for detailed information. Hide redundant
   decorative art from assistive technology. Keep labels as real text where
   practical. Put interaction in semantic controls; link callouts by more than
   colour and make the relationship work for keyboard users too.
5. **Record and reuse.** Keep the editable source, brief or relevant decisions,
   provenance/licence, supported sizes/themes and reviewed example. Keep reusable
   geometry in one source instead of copying a large SVG into every scene.
   Change the smallest part needed for a new subject and review the result in
   context again.

## SVG delivery checks

Use a `viewBox` and a known aspect ratio. Keep paths and groups understandable,
remove editor debris and avoid embedded fonts, linked images and unnecessary
filters. Check the rendered result after optimisation. Measure file size and
complex effects; choose and record a size budget against the app's constraints
before acceptance. The existing logo contract's 100 KB limit applies to its three
logo/icon files; it does not currently enforce a general illustration budget.

Keep shipped illustrations self-contained and passive: no scripts, event-handler
attributes, embedded pages or external resource references. These are authoring
requirements, not a claim that Label currently sanitises arbitrary SVG uploads.
Inspect imported or generated source before using it; retain the app's existing
content restrictions.

Use explicit colour roles. Theme-dependent diagram ink should follow the pack's
tokens; pictorial colours may stay fixed when that preserves the subject. Check
both on their actual backgrounds. Essential information still needs text or
another distinguishable shape if colours disappear in forced-colour mode.

Avoid SVG IDs when unnecessary. Where masks, gradients or title references need
them, make IDs unique per rendered instance and update references consistently;
render two copies on one page to catch collisions. Asset names should describe
the subject and role, with stable provenance in the design record rather than
unexplained numbered exports.

## Backbar drawing language

The Backbar pack holds eleven drawings, listed in [the illustrations guide](../ui/ILLUSTRATIONS.md). The owner approved their direction on 14 December 2026. The drawings are flat, calm and square, and the hospital building is their only picture.

**Purpose and subjects.** A drawing explains an object or a choice to a capable reader who has not met it. The subjects are the objects of the hospital picture: the building, the front desk, a door, a roster, a filing cabinet, a badge and the key in its glass box. A drawing answers one question that the reader has about the page.

**Shapes and line.** A rectangle has a corner of 2 units, and a wall has none. A round shape is a head, a ring or a pin. The line is 2 pixels at every size, with round joins and ends, and it does not scale with the drawing. Every object stands on one floor line.

**Perspective.** Every drawing is a flat front view. It has no isometric view, no depth, no shadow and no gradient.

**Colour roles.** A drawing takes its colours from six custom properties, `--brand-illus-ink`, `--brand-illus-fill`, `--brand-illus-fill-2`, `--brand-illus-accent`, `--brand-illus-on-accent` and `--brand-illus-caution`. Each has a fallback in the file, so that a pack without them still draws. The generator derives them for every version 2 pack from the pack's own tokens, in light and in dark, and `brand.css` carries them after the tile colours. The accent marks the one thing the reader must see, and the caution colour replaces it where people are not identified. Those people are also drawn with a dashed outline, so that the meaning does not rest on colour.

**Dark theme.** The text colour is too bright for a large drawing on a dark surface, so the roles differ in dark. These are the choices, and the published guidance behind each.

- The line takes a softer tone of the text colour. In the backbar pack the line is 6.7 to 1 on the surface, and the text is 14.0 to 1. Google's Material guidance says that small white letters contrast too heavily against a dark background. Apple's guidance sets 4.5 to 1 as the least for text and asks for 7 to 1 where text is small, and a drawing's line is not text, so it takes the floor for graphical objects in WCAG 2.2 criterion 1.4.11 instead. Every pack keeps the line at 3 to 1 or better on each surface a drawing sits on, and the generator holds it at 5 to 1 on the lightest fill.
- A fill is one step lighter than the surface, and the part set into a fill is one step lighter again. Material's guidance shows depth in dark mode by lighter surfaces, and Apple's guidance describes the same, with elevated surfaces brighter and background surfaces dimmer. No fill in dark is white, and the generator refuses a fill above 0.5 in OKLCH lightness.
- The accent and the caution colour are dimmed and lose a tenth of their chroma, so that a large area does not glare. Apple's guidance says to soften a white background so that it does not glow, and Material's calendar guidance describes desaturating hues so that they stay vivid without glaring. The generator holds both below 0.72 in OKLCH lightness, and the accent stays one small area in a drawing.
- A detail drawn on the accent uses a dark ink, `--brand-illus-on-accent`, because the soft line does not read on the dimmed yellow. The key keeps its outline in the same ink.
- Apple's guidance also shows an illustration whose dark parts vanish against a dark surface, and corrects it by adjusting its colour values. The drawings take the same correction: no fill is darker than the surface.

Sources, read on 14 December 2026:

- Apple, [Human Interface Guidelines: Dark Mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode): contrast of 4.5 to 1 at the least and 7 to 1 for small content, soften white backgrounds, elevated and base backgrounds, and an illustration corrected for a dark surface.
- Google, [Material Design in dark theme](https://design.google/library/material-design-dark-theme): dark grey rather than black, lighter surfaces for elevation, desaturated colour, and light grey rather than white text.
- Material Design 2, [Dark theme](https://m2.material.io/design/color/dark-theme): surfaces, elevation and desaturated colour, as summarised by the search result and not read in full.
- UX Planet, [8 Tips for Dark Theme Design](https://uxplanet.org/8-tips-for-dark-theme-design-8dfc2f8f7ab6): saturated colour vibrates against a dark surface, so it is desaturated.
- W3C, [Web Content Accessibility Guidelines 2.2, criterion 1.4.11 Non-text Contrast](https://www.w3.org/TR/WCAG22/#non-text-contrast): 3 to 1 for the parts of a graphic that a reader needs.

None of these sources gives a figure for illustration brightness. The values above are Label's own, chosen by looking at the drawings in dark and measured by `TestPacksProvideIllustrationColours`.

**Smallest size.** A drawing must read at 96 pixels wide, so it holds at most a handful of shapes and no text. The five station names are text beside the drawing.

**People.** A person is a circle for the head and a rounded block for the shoulders, with no face, no hands and no skin or hair colour. A person who is not identified is drawn with a dashed outline.

**When to omit.** A page leaves a drawing out where the page is a task with a field to fill, where the words already answer the reader's question, where the page is an email, and wherever the drawing would repeat one already on the page. The person-facing page that says access is suspended has complete words and has no drawing.

## Interface symbols

The symbol sheet, `ui/symbols.svg`, is the one place for interface symbols. Its
drawing rules are in [the symbols guide](../ui/SYMBOLS.md): a 24 by 24 grid,
one outline weight, round ends, clear space at the edges, no colour in the file
and original paths. A symbol names a kind of thing, an instrument shows an
amount or a stage, and an illustration explains a subject, so the three do not
stand in for one another.

## Where the assets belong

Shared Label owns the creation and review rules, and the drawings of the Backbar pack. A pack owns its drawing brief
and reusable identity artwork. An app owns task-specific diagrams, factual data
and interactions. A useful shared pattern should be demonstrated outside the
first app before it becomes a supported component.

The Backbar pack's drawings are generated by `go run ./cmd/illusgen` from the package `illus`, and a Go consumer reads them with `brands.Illustration`. Keep other experimental artwork with its example until reuse establishes a need for
shared delivery. Organisation repositories may keep editable artwork beside
their design records, but the current consumer must explicitly support serving
it: adding an `illustrations/` folder does not make Gas or Block copy it. Any
future asset manifest or generation command needs a concrete consumer and a
reviewed contract. Start by reusing files and templates already supported.
