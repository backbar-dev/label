---
title: Whole screens and interactions
summary: Six annotated studies for composing, moving through and reviewing a working application.
weight: 10
lastmod: 2026-12-13
---

# Whole screens and interactions

Start with the [language brief](design-languages.md) and a specific task. Sketch
two ways to arrange the real content before studying other products. Use the
references below to resolve a particular question. Keep good spacing and familiar
navigation. Spend the design effort where a person needs to choose, act or return.

[Compare the six languages locally](../cmd/showcase/README.md#compare-whole-screens).
The overview and detail pairs use Label's own work. The links below point to
external studies, products and examples. They are starting points for judgement.
Use original assets and wording. Keep third-party screens at the source unless
you have permission to redistribute them. The proposed behaviours below are
design experiments. Verify each one in a working consumer before claiming it.

## Sailcloth — invite someone to take part

**SC1–SC5 · Event to first visit.** Start with an invitation. Put the meeting
time, place and who can join close to the next action. Let an editorial image
give a sense of the people and place. Use the same facts in a compact ruled list
for subsequent events. A daylight interpretation can get warmth from faces,
materials and local detail. Keep the yellow accent selective. Record any change
from SC3's warm ground with the consuming site.

- [Airbnb design study](https://design.google/library/airbnb-invites-you-in) — look for the point where a visitor stops browsing and needs practical reassurance.
- [Luma discovery](https://luma.com/discover) — compare the featured event with the next few dates. Give them different visual weight.
- [Luma themes](https://help.luma.com/p/event-themes-and-customization) — vary artwork while keeping date, organiser and attendance easy to locate.
- [Partiful invitations](https://partiful.com/invitations/rsvp-websites) — find the shortest path from the occasion to an answer. Keep the primary action visible without a large greeting.
- [Label first visit](design-languages.md#sailcloth--participation-and-belonging) — follow the invitation into practical instructions. Repeat the chosen event's identity.

**Try a changed time and a cancellation.** Replace the invitation action with a
written outcome when participation closes. Keep the event title in place. Return
to the same date in the list. No animation is needed to communicate the change.

## Chartroom — decide which request to handle

**CR1–CR5 · Queue to work log.** Give the selected row a distinct surface and
an explicit current marker. Use a separate vocabulary for a filter, a record's
status and the action that changes it. Carry the record reference into the
detail heading. Make the decision easy to find with a clear verb.

- [Material expressive research](https://design.google/library/expressive-material-design-google-research) — compare the prominent action with the experimental playlist. Preserve familiar task order.
- [Adaptive list and detail](https://developer.android.com/develop/ui/compose/layouts/adaptive/list-detail) — keep the list alongside details when there is room. On phones provide an ordinary way back.
- [Material chips](https://developer.android.com/develop/ui/compose/components/chip) — study selection feedback. A passive status must never suggest filtering.
- [Material theming and Reply](https://developer.android.com/develop/ui/compose/designsystems/material3) — follow emphasis across navigation, list and detail. Choose one dominant action per decision.
- [Label team inbox](../cmd/showcase/README.md) — compare a filtered queue with the opened work log. Check the selected row in greyscale.

**Try two requests with the same title.** Filter, open the older one, reply and
return. Preserve the filter, scroll position and focus. If the item leaves the
filter, explain why and move focus to a useful neighbour. A short selection
transition may connect row to detail. With reduced motion, update directly.
A saved reply and a status change need distinct feedback.

## Helm — explain a reading

**HM1–HM8 · Overview to evidence.** Lead with the exception, affected service
and observation time. Keep the rest quiet. Reserve room for the longest
reasonable value and state at each text size. Align units and numbers so a
reader can compare down a column. Spend colour on what warrants attention.

- [Linear's redesign](https://linear.app/now/how-we-redesigned-the-linear-ui) — trace the joins between sidebar, header and panel. Remove a rule only if alignment still groups the content.
- [Grafana examples](https://play.grafana.org/) — start at a summary and identify which detail would explain an anomaly.
- [Grafana dashboard guidance](https://grafana.com/docs/grafana/latest/visualizations/dashboards/build-dashboards/best-practices/) — ask which question each panel answers before adding another metric.
- [Carbon data tables](https://carbondesignsystem.com/components/data-table/usage/) — compare headings, row actions and expansion. Keep the record identity visible when inspecting evidence.
- [Label activity view](../cmd/showcase/README.md) — move from the attention list to one failure, then back to its reading.

**Try a stale reading, an unknown value and measured zero.** Keep these
distinguishable in text. On refresh, preserve keyboard focus and the reader's
place. Avoid moving measurements or counting digits upwards. Keep the last
observation time truthful when a refresh fails.

## Harbour Glass — keep the chosen time in sight

**HG1–HG5 · Session to details.** Keep the date, place and actual availability
on an opaque reading surface. Reserve a light floating layer for controls.
Carry the selected day and time into details. A shelf should earn its space by
keeping a frequent action reachable without covering the final item.

- [Apple's materials guidance](https://developer.apple.com/documentation/technologyoverviews/adopting-liquid-glass) — separate controls from the content being explored.
- [Tide Guide in Apple's gallery](https://developer.apple.com/design/awards/) — study how time and changing conditions remain legible over rich imagery.
- [Linear on Liquid Glass](https://linear.app/now/linear-liquid-glass) — test the simplest treatment that preserves depth and legibility over dense content.
- [Things](https://culturedcode.com/things/features/) — examine how a task opens in context and returns to its place.
- [Label session chooser](../cmd/showcase/README.md) — compare the shelf and detail on a narrow screen. Test opaque controls first on inexpensive devices.

**Try the last place becoming occupied.** Keep time columns stable and clock
values readable at enlarged text sizes. Use a small directional cue on the
existing inbox opener. Only the control takes focus. Opening may reveal the
panel from that edge. Closing returns visible focus to the opener and preserves
the selected week. Provide an immediate alternative to movement and transparency.

## Drydock — connect the drawing to the work

**DD1–DD6 · Job to inspection.** Give the equipment identifier and hold reason
a stable position. Use one numbered drawing beside matching, plainly labelled
checks. On a phone, keep a useful identifying detail near the active step.
Give the working control a generous target.

- [iFixit guide method](https://www.ifixit.com/Info/Repair_Guide) — pair a short instruction with the image that resolves the ambiguity.
- [Bicycle tape guide](https://www.ifixit.com/Guide/Bicycle+Handlebar+Tape+Replacement/89015) — compare adjacent steps and notice when the view must change.
- [SafetyCulture](https://safetyculture.com/) — inspect the difference between performing an inspection and reviewing its result.
- [Vitsœ on Rams](https://www.vitsoe.com/gb/about/good-design) — use legibility and restraint to decide which dividers or labels can go.
- [Label drawing guidance](illustration-creation.md) — check the leader line, numeral and control as one relationship.

**Try an interrupted inspection.** Match keyboard focus and pointer emphasis
to the same part. Keep identifiers readable without hover or motion. Show which
changes are local, which were recorded and whether the equipment remains held.
A completed checklist alone never authorises release.

## Atlas — follow a thought and return

**AT1–AT6 · Contents to article to reference.** Establish the publication with
type, measure and fine rules. Give the article one clear reading column. Keep
source notes beside the passage they explain. Separate site sections, parent
context and optional on-page navigation. Expose one clear route back.

- [Readwise Reader](https://readwise.io/read) — compare finding a document with reading it. Lower the visual weight of library controls inside the article.
- [Readwise appearance](https://docs.readwise.io/reader/docs/faqs/appearance) — vary type size and line width together. Check citations after reflow.
- [Stripe documentation](https://docs.stripe.com/) — trace a topic into a specific reference without losing its parent section.
- [The Pudding](https://pudding.cool/) — ask which idea becomes clearer through interaction. Preserve a meaningful reading order without effects.
- [Visual Vocabulary](https://ft-interactive.github.io/visual-vocabulary/) — choose a figure for the relationship a reader needs to understand.

**Try a long heading, footnote and return.** Follow the note after increasing
text size. Return to the passage by anchor with visible focus. Preserve browser
Back and the selected section. Keep the contents available without forced
scrolling or animated page turns.

## Compare, decide and feed back

1. Use the same content and state before and after a change. Start with the
   whole screen at the same viewport in greyscale, with family names hidden.
   Ask what draws attention first and what looks actionable. Then restore
   colour, inspect dark mode and check the result at actual size.
2. Different tasks are a clue. To test whether the language itself carries
   identity, compare the **same task** in two plausible languages. For example,
   show the same cancelled sailing session to a visitor and to a planner.
   Hold the facts constant. Compare the invitation and the time chooser.
   Remove product identifiers when testing recognition separately. A still
   with the gallery label hidden cannot establish recognition.
3. Walk the real interaction by keyboard and touch. Include a difficult state,
   reduced motion, larger text and the return path. Compare with the existing
   [review cycle](design-creation.md#the-creation-and-review-cycle). Use local
   sample scenes only to study composition. A consumer must demonstrate real
   saving, delivery and permissions.
4. In the [existing feedback record](adoption-and-feedback.md), keep the task,
   decision ID, source and principle borrowed, original and revised captures,
   unexpected result, reviewer and next owner. Record an intentional variation
   with its reason. Put a repeatable check at the layer that owns the behaviour.
   Test another consumer before changing a shared default. Keep visual judgement,
   user findings and automated checks distinct.
