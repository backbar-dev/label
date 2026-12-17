---
title: Creating and improving a design
summary: Five starting points, one review cycle, and records that keep design decisions with their owners.
weight: 8
lastmod: 2026-12-10
---

# Creating and improving a design

Use this guide when adopting a design, creating one, changing shared guidance or
reporting a difficulty. It is a maintainer workflow for the current design trial.
It does not add an app wizard, a new pack schema or automatic issue submission.

[Build and score a task](task-review.md) gives authors a short brief.
Reviewers can score the result from a task alone.

## Design the decision before the fields

Start with one populated record. Complete the sentence “Before I can
___, I need to see ___.” Put those facts beside the action. If removing
an element leaves the task, orientation and identity intact, leave it out.

| What the person needs to see | What to prepare | Example |
|---|---|---|
| Two comparable facts | A labelled pair with units, still visible after rejection | [Frame width and wall space](../examples/records/README.md#put-the-comparison-beside-the-decision) |
| Fine detail | A large view, a way to inspect it closely and a recognisable thumbnail on return | [Atlas print gallery](../examples/collection/README.md) |
| A pattern over time | Comparable scales, exact values, a target and the time of observation | [Helm sound check](../examples/readings/README.md) |
| What someone said | The conversation, including new arrivals, beside the unfinished reply | [Replies](../examples/replies/README.md) |

Set the page hierarchy and the rhythm of rows in the project template.
Pick a detail worth repeating. In the gallery it is the print silhouette
on the list, at full size and on the review sheet. In the studio it is
the channel number beside the microphone position. Remove colour and
artwork briefly. The task and its next action should still be legible.

Hand the next author a working page, the host's field objects and one
unfamiliar task. Let them change the field list. Have them try two records
with the same title and return from a rejected edit. If they have to
rewrite the layout, identify which design choice the project left open
before asking for more instructions.

## Start with the material you have

Start from the person's task and the records already available. An agent should
recommend a suitable route, prepare a concrete example and ask only for missing
information that changes the outcome. Do not make the person complete a design
questionnaire or choose individual tokens before seeing their application.

Use [whole screens and interactions](whole-screen-references.md) to select a precedent for the task and one difficult return path. Preserve sound spacing and record the principle you adapt.

## Choose the starting point

| Starting point | Work to do | Result and destination |
|---|---|---|
| New app, existing design | Read the pack brief and project needs; check that the consumer supports the intended pattern; build a representative task and review its states. Keep the accepted identity unless the task supplies a reason to change it. | Project records its pack/release, composition, checks and any local exceptions. No new pack repository is needed merely to use a kit pack. |
| New app, new design | Establish the app's task and a short design brief together. Create a candidate pack and one working screen; revise them before extending the app. Test a second screen with different demands. | Reusable identity and its brief belong in the organisation's Label repository; workflow and app-specific layout belong in the project. Record both source revisions and pin the eventual release. |
| New design, no app yet | Choose a plausible audience and intended tasks. Use synthetic examples to build a representative screen and a harder second screen. State which patterns were actually exercised. | Candidate pack, brief and review evidence belong in its owning repository. A showcase establishes a candidate, not proven adoption across Gas and Block. |
| Improve global design rules | Identify whether “global” means this organisation or Backbar. Preserve the problem example; propose the narrowest correction; compare affected and contrasting examples. | Organisation-wide identity guidance stays with its packs. Shared requirements, elements or review guidance go to Label; consumer behaviour goes to its adapter. Record affected consumers and the adoption path. |
| Report a challenge or problem | Record the blocked task, expected result and observed result. Find the responsible layer and prepare a small synthetic reproduction when possible. | Keep the original finding with the trial or project, link an existing issue or prepare an issue draft for the responsible component, and verify the eventual fix in the original task. |

For supported configuration and ownership, use [Choosing a pack](choosing-a-pack.md),
[Adding a pack](adding-a-pack.md) and [Adoption and feedback](adoption-and-feedback.md).
Describe a desired but unsupported combination as a limitation or proposal; do
not invent settings or silently drop pack preferences.

## The creation and review cycle

1. **Write the brief.** Name the audience, first task, expected content density,
   constraints and intended character. Identify the closest existing language
   and what, if anything, must differ. Explain the composition, type, colour,
   spacing, shapes and illustration choices against actual content. Link a few
   relevant references and distinguish published guidance from local hypotheses.
2. **Build one representative screen.** Use realistic synthetic content and real
   interactions. Include a difficult state appropriate to the task: missing data,
   a long title, an empty result or a recoverable error. The first screen should
   exercise the main job, rather than stand alone as a promotional landing page.
3. **Review and revise that screen.** Apply the [design principles](design-principles.md)
   and [design voice](design-voice.md), including a deliberate whitespace pass.
   Record the spacing/padding checks and any corrections before extending the
   pattern to more screens; include state changes, wrapped labels and focus.
   Compare the result with its brief and preserve the first render and findings.
   For a new language, [compare one task across packs](../cmd/showcase/README.md#compare-one-task-across-packs).
   Hide decorative art and remove colour for one pass. If the closest pack
   already gives the same hierarchy, spacing and shapes, consider a variant.
   Show alternatives side by side when a meaningful owner choice remains; routine
   spacing corrections do not need a new approval round.
4. **Try a second, harder screen.** Change the demands: an event and first-visit
   flow, a queue and detailed record, or a journal and searchable library. Keep
   the language recognisable while allowing a different composition. For an
   established design, focus this step on the new app's unfamiliar demands.
5. **Check the working result.** Run applicable pack checks, inspect supported
   themes and viewport sizes, and exercise keyboard use, enlarged text, reflow,
   relevant reduced preferences and real controls. Check input and focus during
   appearance changes where supported. Use the detailed review recipe rather
   than making a second checklist with different standards.
6. **Record the decision and adoption.** Separate implementation checks, visual
   judgement, independent review and observations from representative users.
   Record the owner's decisions where needed under the charter. Pin a reviewed
   release through the consumer's existing workflow; retain comparison evidence
   and the previous pin so updates can be assessed and reversed.

Stop expanding a weak direction and revise its representative screen first.
Conclude “use the existing design” or “no shared change needed” when the evidence
supports it. A small correction needs only the affected checks and a short record;
it need not repeat the entire creation cycle.

## Keep status precise

Use these terms with a source revision and evidence link. They are documentation
conventions, not a new automated approval system.

| Term | What it establishes |
|---|---|
| Proposed | A direction or change is described; it may have no implementation. |
| Implemented | The named source contains the change; identify the preview if one exists. |
| Checked | List the checks actually performed, their results and remaining gaps. |
| Accepted | Name who accepted what, at which revision, and any qualifications. A liked screenshot does not imply release approval. |
| Released | Name the published version; this does not establish that an app consumes it. |
| Adopted | Name the consumer revision and repeat the affected task there. Record deployment separately if relevant. |

These facts may coexist. An implemented pack can have passed contract checks
while its visual review remains open. A revision after acceptance needs an
assessment of what changed; acceptance does not silently transfer to new work.

## A small design record

Keep one record with the work and link existing briefs, findings and evidence.
Do not copy an organisation's design manual into every app. For a small change,
the PR description can hold this record; a reusable pack can use `design/intent.md`
and `design/decisions.md`. These are suggested filenames, not contract fields.

```markdown
Task and audience:
Starting point: existing app design / new app and design / design only / rules / feedback
Scope and owner: personal / project / organisation / Backbar
Sources: pack, shared UI and consumer revisions; brief and relevant references
Decision: what changes, why, and which existing choices remain useful
Examples: representative task, harder case and relevant failure or empty state
Evidence: before/after, viewport/theme, check results, reviewer and observations
Status: proposed / implemented / checked / accepted / released / adopted, with evidence
Open findings: limitation, responsible component and next action
Adoption: consumer support, release pin and way to restore the previous result
```

Keep screenshots and larger trial artifacts in the established evidence location,
with links and source revisions in the record. Include licences and provenance
for visual assets. Follow [Illustration creation](illustration-creation.md) when
the brief calls for drawings.

## Changing a global rule

Distinguish a shared requirement, a useful default and an identity preference.
Preserve clear focus and truthful state meanings across all packs; a preference
for warm surfaces is not a universal requirement. The [ownership model](label-structure.md)
assigns shared elements, patterns, packs and apps different responsibilities.

For a proposed rule, record the concrete failure, its intended scope, affected
examples and the simplest correction. Compare a contrasting language or task so
that a fix for a dashboard does not impose dashboard density on a reading page.
One demonstrated accessibility failure can justify a correction; repeated uses
are useful evidence for generalising a preference, not a prerequisite for fixing
a defect. Use independent review where the charter requires it, including changes
to shared APIs, and its voice review for maintainer guidance.

Prefer a shared implementation or a reliable check when it removes repeated
work. Keep matters of judgement in concise review guidance. Update or replace an
existing rule instead of accumulating contradictory instructions. Document the
effect on existing packs and consumers; shared updates still pass through their
normal pinned release process.

## Feedback and closure

The person reporting a problem need only describe what they tried and where it
became difficult. The agent can collect versions, reduce the example, check for
duplicates and prepare a useful draft. Follow the routing and privacy guidance
in [Adoption and feedback](adoption-and-feedback.md#reporting-difficulties-to-backbar).

Link the finding to the existing project trial or feature-request record rather
than starting a separate design tracker. Distinguish a defect, a missing
capability, unclear guidance and a local preference. A workaround can unblock
the app while the upstream finding stays open. Close the loop by adopting the
fix and repeating the original task; a merged upstream PR alone is insufficient.

The workflow sends no feedback automatically. Issue publication follows existing
authorisation, and private material stays in its authorised destination.
