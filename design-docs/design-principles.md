---
title: Design principles and review
summary: Shared requirements, useful defaults and a practical review of whitespace and interaction.
weight: 5
lastmod: 2026-12-14
---

# Design principles and review

Use this guidance when changing a Label element or pattern and when reviewing a
consumer that adopts it. The app's task determines its content and workflow.
A structured engineering dashboard and a supportive member form need different
compositions. Sources, evidence types and limits are in [Design evidence](design-evidence.md).

## Requirements

Keep state truthful. Missing is distinct from zero, stale from current, and
collection freshness from a successful result. Keep failures and qualifications
visible where a reader makes a decision. Pair colour with words or symbols.
The app supplies the state; Label must not infer it from appearance.

Use semantic HTML and accessible names. Preserve visible keyboard focus and a
logical reading and focus order. A link navigates; a button performs an action.
Do not turn navigation links into an ARIA tab widget without its interaction
contract. Keep validation messages next to their inputs and explain recovery.

Content must remain available at narrow widths and with enlarged or respaced
text. No page or region scrolls sideways at any width, and a list or table
stacks its rows on a narrow screen instead; the owner set this rule on
14 December 2026. Avoid fixed text heights and clipping. Respect reduced motion, reduced transparency and forced colours.
Check the applicable pack contrast requirements on the surfaces actually used.
These checks contribute evidence; they do not certify an app's accessibility.

## Distinctive and cohesive appearance

Shared usability principles do not prescribe a government-service aesthetic.
Borrow useful structure and evidence from published systems, not their visual
identity. Label's packs should have a recognisable character made from coordinated
typography, colour, shapes, spacing, density and materials. Changing only an accent
colour is not enough to demonstrate a distinct style.

A pack needs a short design intent: who it serves, how it should feel, and which
choices make that character coherent. Helm's instrument-like precision,
Chartroom's working-desk character and Sailcloth's warmer expression can share
clear focus and truthful states without looking alike. Prefer a few coordinated
choices over a collection of unrelated effects. Glass, texture or expressive type
should support the character and the task, with usable fallbacks.

The showcase review asks both whether the styles remain usable and whether each
one looks intentional, recognisable and consistent across its supported pages.
The shared spacing scale is a vocabulary, not a requirement for identical padding
or composition in every pack.

## Defaults

Use the shared spacing scale: 4, 8, 12, 16, 24 and 32 pixels at a 16px root size.
The CSS uses rem units. This is a maintainable convention, not an experimentally
optimal scale. Keep related items closer together than separate groups. Align
repeated labels, values and actions before adding borders or backgrounds.

Give sections a clear hierarchy. Use whitespace to establish groups, then add a
surface or separator when it improves understanding. Keep text lines readable
and let the content determine height. A compact display can still be clear;
adding empty space everywhere can separate information that belongs together.

For the engineering pattern, start with 24px desktop panel padding and 16–20px
on phones. These are pattern defaults, not requirements for every pack or app.
Its navigation, secondary buttons and disclosure targets use a 44px minimum on
narrow screens. This is a Label convention; do not describe it as the universal
WCAG minimum. Compact density must not hide content or make controls unusable.

## Contextual advice

Use aligned values and tables for measurements people compare. Use prose when
people need explanation, reassurance or guidance through a decision. Supporting
methodology may be expandable; a failure, warning or essential instruction may
not depend on opening it. Decorative glass belongs only where contrast remains
reliable, with an opaque fallback; engineering data panels remain opaque.

## A whitespace and UX pass

[Build and score a task](task-review.md) gives authors a short brief.
Reviewers can score the result from a task alone.

For engineering interfaces, stable placement is part of readability. At a fixed
viewport, pre-size the expected value, status and message regions so a wider
reading or a new error does not resize its enclosing panel or displace adjacent
content. Use tabular figures, explicit table columns and space for the expected
message lengths. Check healthy, warning, unavailable and error variants against
the same geometry. Avoid automatic reordering on refresh. Intentional filtering,
detail expansion and viewport or accessibility changes remain distinguishable
from unsolicited movement as data arrives. Do not hide or truncate essential
error text to enforce a size; revise the allowance when real content exceeds it.

1. State the task. Identify what the reader should find, compare or do first.
   Check that the hierarchy supports that task with realistic content.
2. Check grouping. Keep a heading with its content, a label with its value and
   an action with its target. Compare internal padding and the gaps between
   groups; inconsistent distances should have a reason.
3. Check alignment. Inspect shared gutters, table columns, repeated card headers,
   units, wrapped labels and action baselines. Use long names and large values.
4. Check adaptation. Inspect a narrow phone, tablet and wide display. Exercise
   320 CSS-pixel reflow, enlarged text and user text-spacing overrides. Keep
   related content together when columns stack. Look at every page at 320 and 390
   CSS pixels before it is shown. Render it at each width and confirm that
   `document.documentElement.scrollWidth` is no more than `clientWidth`, and that
   no element inside has a `scrollWidth` above its `clientWidth`. A scrolling
   region is a defect to fix and not a pattern to review.
5. Check interaction. Tab through controls; find focus and the active view. Open
   disclosures. Verify selected, disabled, error and loading states when present.
   Check light/dark, forced colours and reduced preferences where supported.
6. Check evidence. Compare fresh, stale, missing, empty and failed examples.
   Verify that styling did not alter labels, values or the reader's interpretation.
7. Record the result. Name the source revision, examples, viewport/theme settings,
   automated results, visual observations and unresolved findings. Distinguish
   author inspection, independent review and actual user observation.

The spacing pass is a recorded step in every new or materially changed UI, not
an optional final polish. Include a short result for each of these checks:

- Icon and text: reserve a separate gutter; check symbols, disclosure marks and
  checkbox labels at their actual sizes. An icon must not touch a wrapped label.
- Containers and cells: compare inner padding, section gaps and aligned edges;
  inspect the smallest cells and adjacent states, not only the page outline.
- Content extremes: compare short and long labels, wide values, missing data and
  error messages. Engineering panels reserve the expected space before updates.
- Interaction: give focus outlines room, distinguish controls from reading
  surfaces, and check targets at least 24px with primary phone actions at least
  44px. Keep visible text at least 12px; dense layouts still need readable labels.
- Adaptation: inspect desktop, phone, enlarged and respaced text in supported
  themes. Geometry and font-size checks supplement visual inspection; neither
  replaces reading the screen at its intended size.

For each finding, keep the before/after example, correction and recheck result.
A known spacing defect stays open until the revised rendering is inspected.

For a WCAG text-spacing check, override line height to 1.5 times font size,
paragraph spacing to 2 times, letter spacing to .12em and word spacing to .16em,
together. These are resilience-test settings, not required authored defaults.
See [W3C's explanation](https://www.w3.org/WAI/WCAG22/Understanding/text-spacing.html).

## One frame deep, and drawings on the page

These rules came from the first admin pages built on the Backbar pack. The
owner found them boxed in: a tinted box sat inside a dark header inside the
page, every drawing had its own rectangle, and an empty list held a full scene.

- **One frame deep.** Between the page and the words there is at most one
  bordered or tinted box. Count the boxes around any sentence. Where a second
  box would go, use a heading, space, a thin divider or a rule on the left
  edge. The shared forms are in [the controls guide](../ui/CONTROLS.md).
- **A confirmation is a section, not a box.** A serious act is confirmed in a
  section on the page surface with a danger rule on its left edge. A header or
  a tinted panel never holds the confirmation.
- **A drawing sits on the page.** A page gives a drawing no frame, tint,
  shadow or radius. The drawing is placed beside the words it explains and is
  aligned with them as one group, so that a wide screen cannot push the
  drawing to the far edge.
- **Size the drawing to the place.** An empty list takes a spot. A
  confirmation or an explanation inside a page takes a vignette. A scene with
  its own rectangle is for a first screen. [The illustration
  guide](../ui/ILLUSTRATIONS.md) gives the sizes.
- **Night is lit, not dimmed.** A drawing on a dark page takes night colours
  and a lit doorway or lamp. A day drawing with a softened line looks muddy.
- **Look at other design systems before inventing.** GitLab, SAP Fiori,
  Sprout Social and Atlassian size and place drawings in tiers, and those
  tiers settled this question faster than three attempts of our own.

## How a lesson becomes shared

First fix the concrete problem and preserve an example that exposes it. Prefer a
complete shared implementation when one can remove a repeated decision. Put a
rule in automated checks when it can be measured reliably. Use this review recipe
for matters that still need judgement. Keep a task-specific decision in its
pattern, and an identity choice in its pack. Do not require every agent to carry
an expanding list of visual instructions in every task.

Promote a component when its markup, tokens, behaviour and states are understood,
and demonstrate it without the first app's CSS. Record what remains untested.
A successful snapshot or a passing contrast check is not user research.
