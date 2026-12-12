---
title: The first pack collection
summary: Six distinct directions and the design, review and redesign process for each.
weight: 8
lastmod: 2026-12-10
---

# The first pack collection

Current decision, 10 December 2026: the owner accepted the six visual designs and
asked to integrate both the designs and the lessons into Backbar. This accepts
the reviewed appearance and wording; it does not claim usability results for
every task or complete consumer support. The release and consumer checks remain
separate. The sections below preserve the iteration history.

The owner asked for five to ten distinctive, cohesive styles, developed through
repeated design, review and redesign. Start with six. Neutral and Example are
starter packs, outside this collection. Keep the set small enough to maintain
and test each direction rather than add names for minor colour variations.

| Candidate | Intent and audience | Coordinated choices | Review focus |
|---|---|---|---|
| Sailcloth | Sociable, expressive member apps | Clear Source Sans 3 titles, readable Atkinson body, navy/yellow, layered rounded surfaces, top navigation | Avoid oversized titles crowding phone content; keep warmth with clear actions |
| Chartroom | A Material 3 workspace for staff | Plex type, chart-magenta tonal surfaces, compact rail, rounded containers and chips | Dense comparisons, mixed long labels and useful navigation |
| Helm | Precise operator information | Atkinson, graphite, neutral rail, open evidence tables and labelled outcomes | Scan values and states accurately; never imply success from freshness |
| Harbour Glass | Calm depth for a polished member experience | Source Serif titles, Public Sans body, teal, rounded surfaces and optional translucent navigation | Keep content opaque; reduced-transparency fallback and cheap-device performance |
| Drydock | Practical volunteer work away from a desk | Figtree titles, Atkinson body at 18px, olive/ochre, comfortable controls and stronger rules | Real task controls, long working notes and outdoor/device usability; gloves not yet tested |
| Atlas | Reports and considered reading | Source Serif titles, Source Sans body at 19px, warm ink, fine rules and minimal rounding | Reading measure, editorial hierarchy, text enlargement and keyboard access |

All use a fictional club identity. Drydock and Atlas reuse its flag drawing
with their own coordinated palette, not a copied unrelated colour scheme. They
are new candidates in the existing version-2 format. The owner explicitly waived backward-compatibility obligations for the initial
design trial. Canonical names replace their earlier candidates without aliases.

The two new candidates were initially called Fieldwork and Folio. Before release,
the owner chose nautical names: Drydock and Atlas. Earlier trial archives retain
the original names so the evidence remains reproducible. Helm replaces Datasheet. The earlier sources remain in the trial archive only.

## First iteration

The [local showcase](../cmd/showcase/README.md) initially applied all six to the same sample
workspace. Its shared foundation is separate from its trial composition. The
first independent review identified an undefined text-on-primary token, a
misleading note-retention promise without JavaScript, and a fixed current-section
marker. These were corrected. The redesign enlarged Drydock's main controls
and task rows, strengthened Atlas's editorial hierarchy and coordinated both
new packs' logo palettes. Atlas's initial corner hierarchy also failed the pack
contract; its control radius was corrected before acceptance of the source check.

The new shared layer separately exposed a long-button reflow fault and a tab
hover cascade change. Those were fixed in common CSS, with standalone examples
and the Monitor consumer used to check the result.

At this stage these were local design candidates for owner comparison. Automated browser and pack
checks, independent review findings and screenshots are retained in the private
trial record with exact source trees. None of the six is accepted for every task
or consumer merely because it appears in this viewer. No release or deployment
was asserted at this stage; the current decision is recorded above.

## Design-language redesign

The owner found the first collection insufficiently distinctive. The second
iteration follows [six explicit language briefs](design-languages.md), informed
by the [published research and design precedents](design-evidence.md). Each brief
states an app purpose, composition, typography, colour roles and interaction
principles. CSS comments reference the corresponding decision IDs.

That iteration had twelve screens: overview and detail for each language.
Sailcloth uses an event noticeboard; Chartroom a queue and inspector; Helm an
engineering evidence workspace; Harbour Glass a booking planner; Drydock a numbered
job sheet; Atlas a journal and reading column. These are experimental Label
compositions, not a released app configuration contract. The phone review led to
a wrapping Sailcloth masthead and larger Drydock step labels. Atlas uses a
concrete fictional archive story rather than generic prose about design.

Independent review identified stale scene-link theme destinations and a
Drydock current-step mismatch; both were corrected. The selected booking date
and instrument page also now have explicit accessible states. Review of all
twelve phone screens found no remaining design-review blockers.

At this point, browser checks and independent review supported another owner
comparison. They did not demonstrate recognition or task success with
representative people. The later owner acceptance is recorded at the top of
this page.

## Repeatable acceptance loop

1. Record intent and supported tasks, including what distinguishes the direction.
2. Render real assets on common comparisons and task-specific synthetic examples.
3. Review independently for visual cohesion, usability, compatibility and truthful
   states. Check keyboard interaction, responsive behaviour and reduced settings.
4. Redesign from concrete findings. Preserve the earlier evidence and explain the
   resulting choice rather than only recording that a review passed.
5. Obtain owner visual/copy acceptance and observe representative tasks when
   making usability claims. Keep device measurements and unresolved cases explicit.
6. Publish a reviewed release, then verify each pinned consumer. An accepted pack
   does not mean every app integration or every pattern is accepted.

Use [the common review guidance](design-principles.md), [the evidence notes](design-evidence.md)
and [the adoption workflow](adoption-and-feedback.md). Future packs should answer
a distinct need revealed by these trials; the upper bound is not a quota.

## Owner refinement: Helm and Sailcloth

The owner preferred elements of the earlier Monitor dashboard and found
Sailcloth’s Unbounded heading font too playful and hard to read. Helm now brings
back the neutral rail, metric panels, grouped evidence tables and spacing of
that dashboard. Sailcloth uses Source Sans 3 headings with more open tracking;
its noticeboard composition and navy/yellow identity remain. These changes are
also recorded in the language briefs and pack definitions.

The owner also chose Chartroom for a Material Design showpiece. It now uses
a tonal rail, responsive list-detail workspace, rounded surface hierarchy,
filter chips, clear selected states and native disclosures. The small controls
work locally: filtering four sample requests, opening summaries and viewing
the fictional duty team. No approval or other live action is implied.

The owner then supplied Monitor’s `/monitor/timeline/` as Helm’s exact reference.
That iteration used an activity overview and a separate rollback record: plain surfaces, alternating evidence rows, modest headings and labelled
outcomes. Records stack on phones so failure and missing-data qualifications do
not disappear beyond the initial columns. Chartroom’s Material direction received
positive owner feedback; Sailcloth’s composition still needs more character.
Airbnb’s welcoming, accessible community language is proposed as Sailcloth’s next
reference; the recommendation is not recorded as an approved redesign.

The owner liked Chartroom’s vector illustration and found Drydock too generic.
Drydock now centres an original workshop parts drawing, with numbered callouts
matched to a native checklist. Hover or focus identifies the relevant callout; a
local count records marked checks without clearing the boat’s held state. The
overview gives the equipment identity, reported problem and next step together.
The illustration’s shape and line rules are distinct from Chartroom’s Material
spot art and are recorded in the language brief.

A further owner correction asked Helm to include the earlier Monitor overview,
not only the timeline. Its two screens now cover a dashboard overview and
activity history: eight measurements, complete audit categories, a native failure
filter, a calibrated response-time plot, backups and availability, followed by
the continuous event record with expandable rollback evidence. Failure counts
and missing-run labels stay visible on phones. The goal is denser useful
information without hiding qualifications, rather than adding decorative charts.

## Design voice pass

The owner asked for a measured pass over repeated labels, slogan headlines,
page narration and decoration. The [seven design-voice rules](design-voice.md)
record the corrections. Keep the six structures and the owner-endorsed Material
and Harbour Glass directions. Chartroom and Drydock retain purposeful original
illustrations; Harbour Glass gains a restrained layered harbour scene.

The gallery now identifies example data once and leaves more room for the work.
Headings name their subjects, decorative eyebrows and forced hero line breaks
are removed, and workspace titles are sized for scanning. Sailcloth’s date card
remains useful calendar information with no tilt; Atlas retains its reading
structure with useful archive metadata instead of a repeated edition ornament.
Before/after captures and a seven-rule matrix belong in the private trial record.

The owner identified Sailcloth as the weakest direction and asked whether the
Airbnb reference had been applied. The earlier font/copy changes had not been
a full composition change. Sailcloth now uses the community-event direction:
an original editorial illustration, warmer surfaces, event facts and a first-visit
flow. Its date is ordinary useful metadata rather than the main graphic device.
The earlier noticeboard stays in the before captures for comparison.

Atlas also now includes a third, working reference-library view, with title
search, a native needs-review filter, expandable records and a local draft note.
This tests its restrained style in app work while preserving the journal views.

## Design creation workflow, 10 December

The owner asked to formalise the process for five starting points: an app using
an existing design, an app with a new design, a standalone design, changes to
global rules, and feedback about difficulties. The [creation guide](design-creation.md)
connects those routes to the existing ownership and feedback guidance. It records
the brief, representative screen, review, revision, harder second screen and
adoption cycle, with separate implementation, check and acceptance evidence.

The owner also asked whether vector illustrations need a system. The
[illustration guide](illustration-creation.md) records each language's drawing
rules, asset ownership and an SVG creation and review cycle. These are maintainer
instructions in the local candidate, not a new generator or a supported asset
distribution contract. The existing collection capability links both guides;
neither document is counted as a new implemented runtime feature.

An independent maintainer-voice review approved the guides and entry links, with
one clarification that routine asset budgets are chosen and recorded rather than
sent for another approval. Local links in the new guides and agent entry point,
and whitespace checks, passed. This documentation review does not establish UI
acceptance or release readiness.

## Accepted shape and spacing pass

The owner's second full review superseded the earlier feedback: keep the
illustrations, remove GOV.UK as a design reference, and define separate forms
for actions, reading surfaces and status in each language. Each brief now has
those three rules. The creation workflow, illustration guidance and agent entry
point make the lessons available for later work.

Helm now distinguishes a 90% disk warning, missing CPU evidence, overdue backups
and failed audits. Its table has centred count headers and values, a dedicated
symbol gutter, quieter row tracking and tinted failure cells with a severity
edge. Expected values and error messages have reserved space. The chart's labels
are HTML text so shrinking the plot does not shrink the labels with it.

The review also moved Atlas's archive note into its introduction and its library
expanders to the start of the title control; removed Chartroom's category avatars;
separated outlined filters from selected rows; gave Drydock's statuses a filled
stamp; corrected Harbour Glass's dark frame and action shapes; and simplified
Sailcloth's copy. A native phone selector replaces the gallery's expanded pack
list. No JavaScript is needed to choose a pack and apply it.

The spacing/padding pass is now a recorded part of design creation. It covers
icon gutters, table cells, wrapped labels, state messages, focus and target space,
themes and accessibility settings. Independent review caught the mobile audit
symbol overlap, two small labels and the unavailable-state caption gap; all were
corrected before the final capture.

Final local evidence: 52 views cover all six overview/detail pairs plus Atlas's
library, light/dark, at 1280 and 390px. Every view returned successfully, had no
document overflow or JavaScript error, and passed the visible 12px minimum text
check. A separate 35-case pass covered Helm/Atlas at 320, 390, 768 and 1280px,
state substitutions, enlarged and respaced text, forced colours, reduced motion
and native controls without JavaScript. Expected state substitutions preserved
the tested metric, audit and activity geometry. These are implementation and
visual-review checks, not an accessibility certification or user study.

The local fixture remains synthetic. The plan for a public Backbar showcase is
separate from this source integration; no production deployment is asserted here.
