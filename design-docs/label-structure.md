---
title: Shared design and brand packs
summary: Where Label keeps design principles, shared elements, interface patterns and brand choices.
weight: 4
lastmod: 2026-12-14
---

# Shared design and brand packs

Status: owner-approved direction and visual designs, with release and consumer
adoption tracked separately. This first extraction has one app consumer under
integration, Monitor, and a local six-language
showcase. The showcase now exercises experimental overview/detail compositions;
it does not establish compatibility between every pack and every app pattern.

## Problem and evidence

The Monitor preview needed two passes to make its panels, chart summaries,
spacing and mobile evidence consistent. Guidance in the app still described an
older decorative interface. A shared tab inherited an app-specific negative
margin, which hid its selected marker. These are concrete reasons to keep common
rules and complete component styles together instead of repeating them per app.

Label already owns pack contracts, colour derivation, fonts and status assets.
Its existing repository can also hold guidance and opt-in shared presentation.
No new runtime service, package manager or design framework is needed.

## Ownership

| Part | Owns | Does not own |
|---|---|---|
| Principles and review guidance | Requirements, defaults, contextual advice and a repeatable visual review | One visual identity or one layout for every task |
| Shared elements | Spacing scale, focus treatment and complete styles for reusable controls | App routes, permissions, validation logic or data |
| Interface patterns | Composition for a task; the engineering dashboard and experimental language scenes | The meaning or truth of an app's evidence |
| Packs | Brand identity and existing declared appearance preferences | A second copy of shared elements or weaker accessibility requirements |
| Consuming app | Content, task flow, semantic markup, interaction behaviour and state | A hand-edited fork of Label's copied CSS |

The shared foundation protects usability while packs retain distinct, cohesive
visual identities. The owner explicitly asked to take ideas from published
systems without making Backbar look like a government website. The showcase
must demonstrate coordinated typography, shape, density and materials as well as
colour; a palette switch alone cannot stand in for a complete style.

The first shared extraction is intentionally small: spacing and radius aliases,
box sizing, focus, reduced motion, a secondary button and navigation tabs live in
`ui/common.css`. The engineering shell, panels, metric grids and chart composition
remain in `ui/engineering.css`. Forms and primary and destructive actions were extracted on 14 December 2026,
once Interlock's administration pages needed them: see
[the controls guide](../ui/CONTROLS.md) and [the finder](../ui/FINDER.md).
The symbol sheet and the lettered app tile were extracted on 14 December 2026,
once Interlock's pages were found to draw about fifty symbols of their own, with
the same card drawn six times and line weights from 1.8 to 3: see
[the symbols guide](../ui/SYMBOLS.md). The sheet is `ui/symbols.svg`, and
`ui/symbols.css` sizes it and draws the tile from six tile colours that every
version 2 pack generates. The Backbar pack's illustration set, with its six illustration colours and
`ui/illustrations.css`, was added on 14 December 2026, once Interlock needed
drawings that explain an object or a choice: see
[the illustrations guide](../ui/ILLUSTRATIONS.md). A symbol names a kind of thing,
an instrument shows an amount, and an illustration explains an object or a choice.
Interactive ARIA tab widgets have not been extracted. Their app implementations remain in
place until a real consumer and examples establish the shared contract.

## Existing pack choices and precedence

The owner waived backward-compatibility obligations for this initial design
trial. Candidate names and composition APIs may change without aliases. The
existing version-1 and version-2 parsers remain available; this work does not
require removing useful starter packs. Consumers that do not load the new UI
assets receive no new CSS rules. The new CSS does not
rewrite a pack's tokens or shared status colours.

Version-2 packs already declare density, motion, material and navigation. Do not
add another public setting for those choices during this extraction. The eventual
consumer resolves them once: shared requirements constrain the result, the chosen
pattern supplies its supported structure, and pack preferences apply where that
pattern supports them. App overrides require a documented task need and review.
Unsupported combinations must be named as such rather than silently advertised
as complete pack support.

The current engineering preview uses Monitor's own palette and font tokens,
optional pack radius tokens, compact controls, a sidebar on wide screens and an
explicit optional navigation glass class. It does not yet consume the complete
version-2 pack contract: body sizing, density, navigation, material, texture,
state shapes and unit formatting are not automatically selected from a pack.
The showcase must make these limits visible. No new `style:` configuration key is
introduced or claimed to work here.

## Distribution and compatibility

Consumers copy `ui/common.css` and `ui/engineering.css` from the same pinned Label
release, serve both locally and load them after their app CSS, in that order.
An app moving from the earlier single-file preview must regenerate both assets
and add the common stylesheet link. Its existing
`bb-engineering` markup continues to work. A standalone shared-element example
opts in with `bb-ui` and needs only `common.css` plus its semantic brand tokens.

The namespace uses `:is(.bb-ui, .bb-engineering)` to preserve the earlier selector
specificity while sharing the rules. Do not nest or combine different opt-in
roots; scope a page once. Component markup and token requirements are documented
in [the shared-elements guide](../ui/COMMON.md).

## Obligations, verification and reversal

This adds one shared CSS asset and a documented component contract. It adds no
runtime service, external dependency, privileged executable, operator action or
configuration key. Maintainers must preserve the opt-in boundary, publish both
assets together and review their behaviour in consumers. A token contract test
cannot by itself verify a rendered page.

Verify the extraction against the preceding Monitor preview, then exercise the
shared elements without Monitor's CSS. Check keyboard focus, active tabs, narrow
screens, enlarged text and forced colours. Continue existing pack checks and
exact-copy checks. Broader release validation remains separate from local design
review. The extraction can be reversed by restoring the previous engineering
stylesheet and removing the common asset link and generator entry; no data or
pack migration is involved.

This follows the charter's preference for settling repeated styling decisions in
shared code. The review recipe addresses the visual judgement code cannot settle.

## Current local trial: a Label showcase

The local development viewer in `cmd/showcase` serves real embedded Label assets
on loopback before any production demo change. Use the existing pack catalogue; distinguish full pack behaviour
from a palette-only preview. Start with these shared elements and the engineering
pattern. Keep form and content patterns listed as proposed until implemented.

The trial switches supported appearance choices in place, retains a visitor's
selection in a shareable URL, and demonstrates light/dark behaviour, long text,
missing values and failures. Switching appearance must preserve data, input and
focus. The default works without JavaScript. Harbour Glass retains its existing
experimental status pending its cheap-device measurement.

Acceptance requires a tested pack/pattern matrix, keyboard operation, responsive
checks and a short task trial: find a failure, distinguish stale evidence from a
failed result, and compare two records. Record errors and observations; do not
claim a usability improvement from screenshots alone. A named style-selection
contract comes after these compatibility findings, not before them.

The [six-pack collection](pack-collection.md) records intent and iteration.
[Design creation](design-creation.md) provides the entry routes and review cycle;
[illustration creation](illustration-creation.md) extends it to artwork.
[Adoption and feedback](adoption-and-feedback.md) assigns organisation preferences,
project decisions and upstream issue reporting to their owners.

Sources and limits are in [the evidence notes](design-evidence.md). Common guidance
is in [Design principles and review](design-principles.md).
