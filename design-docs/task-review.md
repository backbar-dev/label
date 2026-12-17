---
title: Build and score a task
summary: A short brief for a first build and a repeatable review of the result.
weight: 11
---

# Build and score a task

## Give the author one job

For a list or form, [choose a record flow](record-flows.md).
Start with the layout and controls for one decision.

Supply the audience, the outcome, real or fictional records, the chosen
[language](design-languages.md) and the supported actions. Name the facts
that must survive a return. Keep the reviewer's route private.

Before writing markup, list what the person must **recognise, decide and do**.
For each visible item, finish “Without this, the person loses …”. A landmark
can identify the organisation. A sentence can explain a consequence. Cut a
second heading that repeats the first. Remove a control with no effect.
Keep example data inside the relevant task. Offer it only on a fresh draft.

Sketch the phone layout first. Choose one strong visual feature from the
brief. Carry it through the detail and return. Test without colour or logos.

| Language | Build around | Keep visible |
|---|---|---|
| Sailcloth | An illustrated invitation followed by a quiet date list | Time, meeting place and who can attend |
| Chartroom | A compact queue with an adjoining decision or inline detail | Reference, status and current filter |
| Helm | Readings aligned to a common scale | Unit, time and missing readings |
| Harbour Glass | A choice of times alongside the selected plan | Date, availability and consequence |
| Drydock | An equipment identifier and a sequence of inspection steps | Current step and unfinished work |
| Atlas | A reading column with a contents margin | Section, source and return link |

Use the pack stylesheet and [common elements](../ui/COMMON.md). Reuse the
same inset for related headings, text and actions. Start with 8 px between
related controls, 16 px inside groups and 24 px between groups. Adjust for
the pack. Keep a comfortable hit area when the text is short.

- A disclosure opens immediately below its trigger. Give each row its own
  control. Two records with the same name still have separate identities.
- A filter keeps the search width and its own position. Show a count or
  empty result. Keep the toolbar intact across [Finder](../ui/FINDER.md) swaps.
- Keep a short edit in the current view. Close preserves work. Make discarding
  deliberate. A failed save keeps the input. Confirm success once.
- Give a destination a real link and a return path. A return restores context.
  Highlight only an active choice. Keep persistent tools outside changing rows.
- Animate the part that changed. Respect reduced motion. Keyboard focus must
  stay visible. Let an offscreen keyboard destination come into view.

### Try the shortest useful window

At a short laptop height such as 720 px, check how far someone must scroll
to see the evidence, options and primary action together. Use spare height
for the evidence. Trim empty space before reducing type or touch targets.
Let longer content extend the document. Avoid making a second scroll area
just to fit a screenshot.

A [pinned bar](../examples/records/host.md#decide-what-stays-in-view)
earns space when its tools or context matter halfway through the task.
Try the page without it. If it helps, test a wrapped title, the keyboard,
an invalid field, double text size and a short landscape view. Scroll past
the first screen. Check the actual Tab stop and return target before a
browser test clicks them. A driver may scroll a covered control into view
and hide the defect.

### For a list with drafts

At 320 × 740 the first record and a way to inspect it should be visible.
Use one heading. Let masthead items wrap with flex and a gap. Avoid floats.
Check that both lines stay inside the coloured band. Keep the search label
beside or directly above its field. Cut a placeholder that clips or repeats the label. Cut repeated counts, decorative numbers, instructions that
repeat an action and invented steps. Let the pack shape the records themselves.
Chartroom can pair rounded tonal rows with status chips. Drydock can align
stamped references along a ruled work sheet with square edges.

Copy the HTML under “Narrow the current page” in [Finder](../ui/FINDER.md).
Keep the input inside its label. Put bb-facet on every status button.
Keep the same font weight, border width, text and padding when pressed.
Give the results and toolbar a shared bb-filter-view wrapper. Avoid a
second frame around the toolbar. Load
common.css, controls.css and finder.css inside a bb-ui root. Use bb-refine,
bb-facets and bb-refine-meta together. Set aria-pressed on every filter.
Keep the same buttons in the document when results change.

Show each fact once. Open a row's detail beside its trigger or immediately
below it on a phone. A filter that removes a row also removes its detail.
Zero matches means zero selected records. Key drafts by record ID.
Use a native button with aria-controls and aria-expanded on every row.
Keep the button mounted. Put the matching hidden panel just after it.
Include a labelled textarea and a visible Close button inside the panel.
Restore the draft only when that record reopens. Return focus to the opener
without scrolling. Omit unsupported actions, including disabled send buttons.
A draft held in memory lasts only until the page reloads.

## Give the reviewer an outcome

For example, ask “Which wheel needs a tyre? Find the other trolley request.
Return to the first and start a comment. Leave it unsent and come back.”
Supply no control names or route. Record the first click, detours, help,
completion and the state on return. Repeat with a new person for a revised
design. Record an assisted run separately.

## Score the observed screen

Use one point per passed check. Score each row out of four for each width.
Write down evidence for every point. Mark untested checks unknown.
Keep the four scores separate. These are local trial criteria.

| Area | One | Two | Three | Four |
|---|---|---|---|---|
| Visual design | The first glance identifies the task | The main action stands out | The layout identifies the language in greyscale | Detail retains that identity |
| Ease of use | First action advances the task | Finished unaided | No unnecessary page change | Recovery preserves the work |
| Spacing | Related edges align | Repeated insets agree | Long content wraps without overlap | Empty and filled states have complete edges |
| Movement | Press and release activate once | Trigger stays put | Only intended content moves | Focus and scroll return to the right place |

Check a narrow phone, a desktop, enlarged text and keyboard operation.
Compare the control rectangle and window scroll before pressing, after
window focus returns and after the view settles. Try one and zero results.
Check the background and the inner scroll area of a dialog separately.
Repeat with motion reduced. A lost draft, wrong record, inaccessible task
or missed click needs a fix regardless of scores.

## Test the guidance

Give a small model only the author brief, these instructions and the named
Label assets. Save its first output before coaching. Record the model, Label
revision, inputs, screenshots and observations. Change one instruction that
led to a failure. Have a fresh author rebuild from the revised brief. Repeat
with a second language on the same task. Review the two anonymous screens
side by side. Record what distinguishes them beyond colour and type.
Keep author checks, independent task results and owner acceptance separate.

### Return from below the fold

Open the last record with Enter. Move down to the end of its detail.
Close it from there. Check the record ID, keyboard focus and the position
of the opener in the viewport. A visible focus ring alone can hide a large
change in position. Reopen the record. Space on the original button should
collapse the same detail. Confirm its draft survives both paths.

Use the [local browser check](../cmd/showcase/README.md#check-single-choice-finder-buttons)
for an unchanged list. If the list has reordered or the viewport has resized,
find the same record by ID and keep it visible. Avoid replaying a saved page
offset on a filter change, background update or window focus.
