---
title: Six design languages
summary: Distinct purposes, composition rules and decision traces for the Label collection.
weight: 9
lastmod: 2026-12-10
---

# Six design languages

The first collection changed tokens inside a largely shared page. The owner found
it insufficiently distinctive. This iteration starts with purpose and composition.
These are design hypotheses, not claims that users already recognise the styles.
Keep the nautical names; do not impose sailing illustrations on unrelated apps.
Apply the [design-voice rules](design-voice.md) when composing and editing a screen.

Each language needs a repeatable visual grammar: a few choices that govern every
screen, with a task-related reason for each. Colour alone must not carry identity.
Shared focus, accessibility, clear controls and truthful state meanings remain
invariants. Do not recolour errors into brand accents merely to look different.

[Whole screens and interactions](whole-screen-references.md) pairs these decisions with annotated references and a working review method.

## Sailcloth — participation and belonging

**Actions:** Solid navy actions with generous padding; ordinary navigation uses an underline.

**Reading:** Warm open surfaces, an editorial image and ruled lists of facts.

**Status:** An edge flag with a written state; full events use a single warning rule, cancelled events a double failure rule. Neither uses the filled action form.

For membership, events, invitations and community services. Its organising idea
is an illustrated community event: show the activity, then help someone join it.
Airbnb’s welcoming and accessible DLS is the reference for this fuller pass.
Warm surfaces, a readable title and concrete participation details carry the
invitation; the original navy/yellow identity remains.

| Decision | Rule and reason |
|---|---|
| SC1 Composition | Use a compact community masthead and an event cover beside its date, audience, meeting point and next action. Put further events into a clear list. |
| SC2 Type | Use Source Sans 3 for clear, conventional headings and Atkinson for details. The owner found the earlier Unbounded face too playful and difficult to read. Avoid a giant generic welcome headline on every screen. |
| SC3 Colour | Use warm sail-white surfaces, navy identity and actions, and yellow within the event illustration. Keep text and control colours tested. |
| SC4 Elements | Give the event cover one coherent frame. Keep practical facts in aligned rows and additional events in ordinary lists; avoid duplicating the image treatment across every fact. |
| SC5 Interaction | Offer a clear participation action and explain practical commitments. The first-visit screen retains the image, event date and facts while making preparation easy to scan. |

The signature is original editorial vector artwork showing people preparing to
sail. Its mature cut-paper shapes differ from the workshop line plate and the
translucent harbour view. It represents the activity, not a specific real crew.

Avoid operator-style rails, tiny controls, clinical metrics as the main hierarchy,
and generic aspirational slogans. The page should feel like something to join.

## Chartroom — Material 3 coordination and decisions

**Actions:** Pill primary actions, outlined check-mark filter chips and clearly linked request rows.

**Reading:** Broad tonal containers and a ruled work log; category names remain text rather than avatar-like initials.

**Status:** A labelled short side rule on a record; state is separate from the filter-chip outline and selected-row tint.

For staff queues, projects, handovers and multi-step operational work. Its
organising idea is a working chart table: several related pieces of information
in view, with the selected item and its next decision unambiguous. The owner
chose Chartroom as the collection’s Material Design showpiece. Its reference
is Material 3’s tonal, adaptive list-detail workspace, given Label’s own brand
colours and type rather than a generic application skin.

| Decision | Rule and reason |
|---|---|
| CR1 Composition | Use a compact icon-and-label rail and a list-detail layout. Adapt the rail to a bottom navigation strip on phones. Keep the selected record visible in its working context. |
| CR2 Type | Use distinct display, headline, title, body and label levels with Plex Sans; reserve Plex Mono for codes. Size headings to show hierarchy without crowding the task. |
| CR3 Colour | Use a magenta-derived tonal background, opaque surface containers and a stronger selected container. Pair each with a tested foreground. Reserve solid primary for prominent actions. |
| CR4 Elements | Use a pill navigation indicator, rounded surface containers, filter chips, list avatars and a focused detail panel. Related rows stay together; shape expresses hierarchy. |
| CR5 Interaction | Use real filtering, native disclosure and dismissible team information. Hover, pressed and focus states remain distinct, with restrained transitions that respect reduced motion. Preserve local filter state when navigating. Generic pack radii stay within the pack contract; Material component shapes (rail indicators, pill actions and large surface containers) are scoped to those named components. |

Avoid confusing selection colour with failure, excessive whitespace that separates
related work, and novelty that changes familiar queue behaviour.

## Helm — measurement and diagnosis

**Actions:** Underlined links and a solid, modestly rounded navigation button.

**Reading:** Square, borderless metric surfaces and aligned, ruled tables with fixed columns.

**Status:** Labelled outlines, warning fills, dashed unknown states and severity edges; failed result cells have a tint and a strong lower rule, not merely bold digits.

For monitors, engineering consoles and evidence inspection. Its organising idea
is an engineering evidence workspace: quiet navigation, a clear reading hierarchy
and complete records. The owner selected Monitor’s timeline page as the concrete
reference, then asked to carry the earlier overview and its broader dashboard
components into the same language. Continuous evidence rows, Atkinson text,
neutral selection, labelled outcomes and fine rules guide both views.

| Decision | Rule and reason |
|---|---|
| HM1 Composition | Use a neutral navigation rail, compact context bar and continuous evidence tables on a plain surface. Keep timestamps, outcomes and qualifications together. The overview groups eight metric panels, audit results, a calibrated history plot and backup/availability summaries; the activity view prioritises complete event records. |
| HM2 Type | Use readable Atkinson headings and body text, with tabular numbers and Mono for record identifiers. Keep titles moderate and comparisons aligned. |
| HM3 Colour | Graphite and neutral surfaces dominate, including navigation selection and alternating table rows. Use semantic colour in labelled outcome badges; reserve blue for data series where needed. |
| HM4 Elements | Use fine rules, small outcome badges and restrained rounding. Keep each evidence group visually coherent. Use bounded metric panels and open evidence tables; avoid adding a card around every fact. On phones, stack each record with its outcome and evidence visible. |
| HM5 Interaction | Keep overview and activity navigation consistent. Offer native filters for audit failures, gaps in evidence, and failed or rolled-back activity. Preserve the filters when switching views. Make time window, data age, missing values and provenance findable without interpreting decorative gauges. |
| HM6 Attention | Lead with a compact summary linking to the affected readings. Use labelled warning and failure cues, with shape and line treatment as well as colour. Keep routine readings quiet. Distinguish a historical failed job from a current incident, and missing evidence from failure. The app supplies thresholds and state; the pack presents them. |
| HM7 Stable layout | At a fixed viewport, reserve room for expected values, status labels and error or freshness messages before they arrive. Keep numeric columns and row order stable through updates; do not automatically resize a panel when its state changes. Test the expected widest values and messages. Allow responsive adaptation and enlarged text, and do not clip unexpected content to preserve geometry. User-requested filtering and detail expansion are deliberate layout changes. |
| HM8 Motion | Keep measurements, status and charts static in this snapshot. Use short, optional interaction feedback for controls and opening evidence; never pulse a warning, count numbers up from zero or move rows as data arrives. Disable nonessential motion under reduced-motion preferences. |

Avoid hero copy, gradients behind data, unsupported trend lines and aggregate
success styling that hides individual failures. Diagnosis should be the obvious task.

The disk example marks 90% as a warning, with explicitly illustrative warning
and critical limits of 85% and 95%. These are not monitoring policy or universal
disk thresholds. The preview renders a fixed fixture; it does not implement a
live rule evaluator. Its bar repeats the reading and marks the two limits.
Backup age is compared with its stated 26-hour limit; the website's 50-hour age
is 24 hours overdue. Audit failure counts receive emphasis while freshness and
missing runs retain distinct labels. Do not infer health for unclassified metrics.

The audit table uses fixed columns, tabular figures, a consistent row allowance,
subtle alternating rows and tinted cells with a severity edge for nonzero failure/error counts.
Filtering changes the rows deliberately; it does not recalculate column widths.
The overview's table and the activity timeline keep essential evidence visible on phones.

## Harbour Glass — choosing and planning

**Actions:** Pill navigation/actions and outlined session links with explicit availability and a directional cue.

**Reading:** Opaque rounded information surfaces inside a quiet harbour frame; the frame is darkest in dark mode.

**Status:** A written availability label with a side rule; unavailable sessions are plain ruled records, without an action-card outline.

For bookings, calendars and personal plans. Its organising idea is a clear view
through a sheltered harbour window: approachable choices in the foreground,
with navigation visibly separate from the details of a reservation.

| Decision | Rule and reason |
|---|---|
| HG1 Composition | Use a compact floating navigation shelf, a date/availability chooser and a focused booking sheet. Avoid the staff queue silhouette. |
| HG2 Type | Source Serif lends calm to short titles; Public Sans keeps times, prices and conditions legible. |
| HG3 Colour | Teal/navy establishes depth around opaque content surfaces. Translucency is limited to navigation with an opaque fallback. |
| HG4 Elements | Rounded, comfortable selection tiles and a clear chosen state support comparison. A softly layered harbour illustration can establish the session setting, with translucent shores and reflections; it is not a weather report. Keep essential details on opaque surfaces. |
| HG5 Interaction | Put availability and booking conditions before commitment. A detail screen should continue the selected time/place context. |

Avoid ornamental blur everywhere, generic gradient blobs and hiding unavailable
options. Cheap-device measurement remains required before acceptance of glass.

## Drydock — inspect, repair and complete

**Actions:** Square checkboxes and a solid olive rectangular action.

**Reading:** Open job sections, technical drawings and strong section rules.

**Status:** Filled ochre stamps with clipped corners and written states; neither outline boxes nor empty checkbox-like shapes.

For maintenance, inspections, equipment checklists and work done away from a desk.
Its organising idea is a job sheet on a workshop bench. It is sturdy and explicit:
the work item, the current step, the safe next action and what still needs doing.

| Decision | Rule and reason |
|---|---|
| DD1 Composition | Use a job identifier, clear step progression and stacked task rows. Keep the main action close to the work on a narrow screen. |
| DD2 Type | Strong Figtree headings and readable Atkinson body. Short labels and generous line height help scanning in interrupted work. |
| DD3 Colour | Olive/ink and ochre establish workshop character. A solid structural band differs from a soft dashboard background. |
| DD4 Elements | Pair an illustrated parts plate with robust checklist controls and numbered steps. Use strong rules, functional labels and a clear held state. |
| DD5 Interaction | Match illustration numbers to the checklist. Keyboard focus and pointer hover highlight the relevant callout. Keep local check marks separate from a recorded inspection or release. Do not claim outdoor or glove usability until tested. |
| DD6 Illustration | Use original workshop line drawings: substantial ink outlines, section marks, leader lines and numbered callouts, with sparse ochre emphasis. Illustrate separate parts rather than imply an exact rigging arrangement. |

Avoid glass, floating decorative surfaces, long introductory copy and dense staff
navigation. A person should recognise an app for doing a concrete job.

## Atlas — reading and understanding

**Actions:** Underlined titles or links; disclosures put the plus/minus at the start of the title control.

**Reading:** Editorial columns and fine rules, without card containers.

**Status:** Written review states with accent emphasis, kept in a dedicated status column and distinct from underlined actions.

For publications, reports, guides and reference collections. Its organising idea
is an atlas or pilot book: an ordered body of knowledge with a clear route through
it. The mood is considered and editorial, with strong hierarchy and a readable pace.
The owner asked to test this restraint in app work too. The reference library
adds searchable records, review states and editable draft notes while retaining
the journal’s type, rules and numbered contents grammar.

| Decision | Rule and reason |
|---|---|
| AT1 Composition | Use a publication masthead, contents/index and asymmetric title/body spread. The article, not metrics, is the centre of the page. |
| AT2 Type | Source Serif for titles and reading emphasis; Source Sans for navigation and supporting labels. Limit text measure and use meaningful sections. |
| AT3 Colour | Warm ink and restrained rust or map-green accents. Use rules and typographic contrast more than coloured containers. |
| AT4 Elements | Fine lines, minimal rounding and visible section numbering. Tables and annotations belong within the reading flow; the library uses compact ruled records and in-place disclosure instead of dashboard cards. |
| AT5 Interaction | Help readers find a section, follow references and retain position. Use direct descriptive links instead of action-heavy dashboard controls. |
| AT6 Metadata | Keep an article's archive identifier and source note with its introduction, aligned with the reading column. Do not isolate a short note in an otherwise empty margin or force line breaks into it. |

Avoid turning every paragraph into a card, attention-grabbing motion, faux aged
paper or arbitrary ornamental maps. Navigation is a metaphor for understanding,
not a requirement for geographical content.

## Decision trace and review

Each implemented scene or component cites the relevant IDs above in its source
comments or review record. When a choice conflicts with the brief, revise the
choice or record a reason to change the brief. Do not append a rationale after the
fact merely to defend whatever was generated first.

For each language, show at least two task-appropriate screens, plus a common
component reference to reveal inconsistent controls. A blank label should not
remove the visual identity. Inspect grayscale and reduced-size captures as design
diagnostics, then ask representative people separate questions:

1. Without a style name or explanatory tagline, what kind of app is this and what
   would you do first? Record the answer and the cues used.
2. After a short introduction to the six families, which family does a previously
   unseen screen belong to? Record confusions between pairs.
3. Can the person complete the intended task and understand its result?

Do not claim a human recognition result from an agent review, a screenshot or an
image classifier. Record actual participants and conditions before making that
claim. No published study supplies an acceptance threshold for these novel packs.

The owner’s “AI feel” criterion is a design judgement, not an origin detector.
For this collection, inspect repeated generic compositions, interchangeable copy,
unmotivated effects and choices unsupported by the brief. Remove those causes;
do not introduce random imperfections, fake provenance or decorative eccentricity
to imitate human authorship. Research and its limits are recorded in
[Design evidence](design-evidence.md).

## Illustration belongs to the language

The owner liked Chartroom’s vector illustration and asked for comparable care in
other suitable packs. A shared quality bar should not produce a shared drawing
style. Each illustration needs a job, consistent line/shape rules and a readable
small-screen version. Keep its meaning available in text; colour alone must not
identify a part or state.

[Illustration creation](illustration-creation.md) records the drawing rules for
each language, the authoring cycle, SVG delivery checks and ownership boundaries.

Chartroom uses a rounded tonal spot illustration to establish the selected
equipment’s context. Drydock uses an original workshop parts plate whose
numbered callouts connect to actual controls. Sailcloth’s editorial community
scene serves invitation and participation. Helm’s charts must represent
observations and expose units; decorative linework must never look like measured
data. Atlas may use diagrams where they explain the text, not as filler.

Drydock’s drawn parts are illustrative, not a manufacturer’s equipment diagram.
The native checklist and focus relationship work without JavaScript; with
JavaScript a local count updates. Neither interaction clears the held state,
saves an inspection, or certifies equipment.
