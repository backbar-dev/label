---
title: Creating illustrations
summary: Pack-specific drawing rules, reusable SVG assets and a practical review cycle.
weight: 10
lastmod: 2026-12-20
---

# Creating illustrations

An illustration is part of a design language. Start with the job it does for a
reader, then use that language's geometry, colour and level of detail. The
current examples are original SVG drawings embedded in the showcase; this guide
does not establish a new pack schema. The one loader is the scene accessor described below.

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
   work. Check the anatomy of any figures. Check how people hold and use
   the objects in the drawing.
3. **Review the illustrated page.** Use the actual text and controls. Compare
   the whites in the drawing with the page background. Correct any unintended
   yellow cast. If the phone crop loses the subject, compose a separate view.
   Reserve space for each image with its dimensions or aspect ratio.
   Check the first task and important details on desktop and phone, in each
   supported theme and with enlarged text. Compare alternatives side by side
   only when a design choice remains open.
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

## Interface symbols

The symbol sheet, `ui/symbols.svg`, is the one place for interface symbols. Its
drawing rules are in [the symbols guide](../ui/SYMBOLS.md): a 24 by 24 grid,
one outline weight, round ends, clear space at the edges, no colour in the file
and original paths. A symbol names a kind of thing, an instrument shows an
amount or a stage, and an illustration explains a subject, so the three do not
stand in for one another.

## Scenes with a day and a night

A scene explains an object or a choice with a real place, drawn as flat filled
shapes in layered planes. The method comes from Label's own Sailcloth and
Harbour Glass drawings, and the owner chose it on 14 December 2026 over an
outline set. The files, the palette and the accessor are described in
[the scenes guide](../ui/ILLUSTRATIONS.md). A drawer follows these rules.

- **Size the drawing to its place.** A spot is one object on a small backdrop
  shape, for an empty list or beside a heading. A vignette is a few figures on
  an angled backdrop shape with no rectangle, for a confirmation or an
  explanation inside a page. A scene is a whole place in a rectangle, for a
  first screen or a page with little else on it. GitLab, SAP Fiori and Sprout
  Social size their drawings in the same tiers. An empty list takes a spot.
- **Set a spot or a vignette on the page, not in a box.** The figures overlap
  the edge of the backdrop shape, and the page adds no frame, tint or card.
- **Flat filled shapes in layered planes.** Draw the wall, the floor, the
  furniture and the people as separate planes, from the back to the front.
- **No outlines.** A shape is a fill. A stroke is rare, and a scene holds at
  most three, such as a rope.
- **Every colour is a role.** Every shape takes its colour from a named role in
  the pack's scene palette, and never from a literal colour. A new role is one
  line in the palette.
- **One accent.** The accent colours the thing the reader must notice, and it is
  the colour of light at night.
- **People as a few blocks of colour.** A person has no facial features. Vary
  the skin and hair roles from one scene to the next.
- **A scene answers a question.** Draw a scene only where the reader asks what
  an object is or what a choice does. Leave it out where it would only decorate.
- **A small size takes a symbol.** A scene needs a width of about 300 pixels. A
  smaller place uses a symbol from the sheet.
- **Night is a lit scene.** Draw the night as a lit scene, with an open doorway
  or a window in the accent colour and light falling across the floor. A
  dimmed day scene looks washed out or muddy, so the night values are chosen
  for the scene and are not a darkening of the day values.

Three kinds of drawing sit side by side. A symbol names a kind of thing. An
instrument shows an amount or a stage. A scene explains an object or a choice.
The three do not stand in for one another.

## Where the assets belong

Shared Label owns the creation and review rules. A pack owns its drawing brief
and reusable identity artwork. An app owns task-specific diagrams, factual data
and interactions. A useful shared pattern should be demonstrated outside the
first app before it becomes a supported component.

Keep experimental artwork with its example until reuse establishes a need for
shared delivery. The Backbar pack's scenes are the exception, and they are
served by `brands.Scene`. Organisation repositories may keep editable artwork beside
their design records, but the current consumer must explicitly support serving
it: adding an `illustrations/` folder does not make Gas or Block copy it. Any
future asset manifest or generation command needs a concrete consumer and a
reviewed contract. Start by reusing files and templates already supported.
