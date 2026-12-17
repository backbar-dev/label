---
title: Improve a task across design languages
summary: Compare first builds, measure movement and carry a proven correction into the next task.
weight: 13
---

# Improve a task across design languages

Start with finding and editing one record. Use the same content and actions
in two contrasting packs. Once the flow works, repeat it across the collection
and test whether another author can assemble it without help.

## 1. Choose the parts

Give the author the task, the pack, the data fields and the allowed actions.
Include one long record and two easily confused records. Supply approved
labels and state exactly which facts must come from the data. Omit any
control that has no outcome in this task.

| Need | Start with | What the app supplies |
| --- | --- | --- |
| Find one record | [Search and filters](../ui/FINDER.md#search-and-filter-records) | Search route, choices and selected values |
| Compare results | [List and detail](../ui/FINDER.md#list-and-detail) | Stable keys, row URLs, summary and empty state |
| Change one value | [Editor](../ui/FINDER.md#use-the-standard-editor) | Form fields, validation, save and confirmed result |
| Read a static collection | [Rows in Hugo](../ui/FINDER.md#use-the-rows-in-hugo) | Real destinations and prebuilt category pages |

For a complete application example, [prepare one edit](../examples/records/host.md#prepare-one-edit).
The host can freeze the layout once and give each author the form,
the same fictional data and a local check.

Keep appearance and markup in Label. Let the host render HTML and process
ordinary links and forms. In an enhanced app use HTMX for server changes
and Alpine CSP for local state. Give each draft a record key. Keep the
component that owns it outside the swap. Test saving twice after a lost
reply with a server that can identify a repeated operation.

## 2. Establish the language

Choose a [design brief](design-creation.md) and state the first decision.
Give a designer or a model working on a new pack the whole task once,
including empty, selected and failure states. Keep the type, colour,
spacing, line, illustration and motion decisions with the pack. Keep an
illustration only where it helps the person recognise or understand the work.

Keep a simple form familiar when the task calls for it. Judge the identity of
the whole task. Compare the same screen [without colour or artwork](../cmd/showcase/README.md#compare-one-task-across-packs).
Look at hierarchy, grouping, numbering and available actions. Repeat with
a denser second task. If the two designs remain interchangeable, try a
variant of the existing pack before adding a language.

## 3. Measure the interaction

Write down what should move before testing. A filter can replace every
result. Its search field and submit button should stay still. A disclosure
can push later rows down. The opener should stay under the pointer.

- Run the [frame check](../cmd/showcase/README.md#catch-movement-between-clicks)
  with the light and dark appearances the host supports. Record peak
  changes in position and size in CSS pixels, plus window scroll.
- Exercise many, one, zero and restored matches. Check the first and last
  rows, a slow response, an interrupted save and a retry. Verify the record
  and write count as well as what the screen says.
- Try a narrow phone, a desktop, both sides of the layout change, double
  text size, reduced motion and keyboard operation. Try ordinary submission
  without scripts. A simulated viewport still needs a real phone check.
- Keep a failing example. Introduce a temporary shift in a disposable copy
  and verify that the check catches it even if the final image is unchanged.

## 4. Test what a smaller model can assemble

Decide what counts as an unaided first success before the first build.
For an edit, the person must find the intended record, save once, see
confirmation and return to the filtered list. Check the saved values on
both records. Count a build that fails to start among the attempts.

| Run | Author | Material |
| --- | --- | --- |
| A | Small model | Pack tokens and typography |
| B | Same small model | A plus shared component styles |
| C | Same small model | B plus the search, row, layout and editor partials |
| D | Same small model | C plus a working arrangement of those parts with form and draft hooks |
| E | More capable model | The identical A kit |

Compare adjacent small-model runs to estimate what each addition buys.
Compare E with A to see how much the author matters with the same kit.
Comparing D with E answers a purchasing question. Both the kit and author
change, so that comparison alone cannot explain a difference.

Use fresh sessions and a fixed time allowance. Keep the brief, host,
assets, tools and data identical. Record the model version and settings.
Randomise the order and repeat each condition independently. Preserve
the first submission before help. Save later corrections separately.
A single round tests the procedure. It cannot establish a winner.

### Check the host before assigning a brief

Use a disposable task with the same host and editing limits. Keep the
unseen brief separate. Give every author the same description of the
available data, the expected behaviour and the files they can change.
Verify these paths using only the files each author may edit.

1. **Return without scripts.** Give two records the same title. Open the
   second one and follow the app’s Back link. Check the filter and
   [focus on the originating link](../cmd/showcase/README.md#check-a-native-return).
   A query alone cannot distinguish the two records. For the partials,
   supply the [return fields](../ui/FINDER.md#return-with-scripts-off)
   in the host. Try removing the record before returning. Focus should
   reach search.
2. **Recover after a lost reply.** Use the actual form field names.
   Reject a change, correct it and drop the successful reply after the
   write. Check that the old error clears. Locate the retry action by
   its accessible name and reach it by keyboard. Activate it and
   [check the stored values and write count](../cmd/showcase/README.md#check-a-save-after-a-lost-reply).
   Record a successful replay separately from a visible way to retry.

If a path requires changing a locked file, correct the host or editing
limits for all affected conditions before freezing the inputs. Keep
diagnostic changes separate from author submissions. Report the number
of builds that passed every required path. Count repeated browser runs
under their original build.

### Record one observation per attempt

| Stage | Keep alongside the build and fixture version |
| --- | --- |
| Build | Minutes, cost if known, missing or invented data, overrides, build errors and help |
| Task | Outcome, elapsed seconds, actions beyond the shortest valid path, page changes, prompts and lost work |
| Recovery | Record key, number of writes, draft value, focus, scroll and peak displacement |
| Correction | Minutes, cost, changed files, local overrides, retries and remaining defects |

Use synthetic data. Mark unknowns explicitly. Time a person from seeing
the task to recognising success. Record a timeout separately. Browser
execution time measures the test. Only a person can report when the
outcome became clear.

Give representative users the goal alone. Hide the author and condition.
Vary the order. Observe the first action before offering help. Keep the
[four scores](task-review.md#score-the-observed-screen) separate.
A wrong or duplicate write, lost draft, missed activation or inaccessible
action blocks adoption. Report failures alongside successful timings.

### Prove the checks can fail

Start with a passing disposable fixture. Change one thing at a time.
Require the intended assertion to fail. Restore the fixture and run it
again. A broken setup gives no evidence about the assertion.

| Temporary change | Evidence to check |
| --- | --- |
| Move a button for two frames | Peak displacement while the final position agrees |
| Drop focus after a swap | Active element on return |
| Clear a draft on close | Exact value on reopening that record |
| Save the neighbouring record | Both stored values after reload |
| Accept a repeated save twice | [Write count after a lost reply and retry](../cmd/showcase/README.md#check-a-save-after-a-lost-reply) |
| Remove a link from the tab order | Keyboard path from the previous control |

## 5. Carry one improvement forward

Fix the smallest shared cause. Put a spacing correction in the component,
a visual distinction in its pack and a retry rule in the app. Replay the
original failure and a contrasting use before extending the fix. Record
the version tested in the consumer and keep the previous pin for rollback.

Keep development examples, regression fixtures and unseen tasks separate.
Store unseen briefs and expected outcomes away from the author materials.
Freeze the kit before opening a brief. Give a fresh author only the task
and the assigned kit. Retire the brief into regression coverage after use.

Report three outcomes separately. Did the original app improve? Did the
same fix work in another use of the pattern? Did a new author succeed on
an unfamiliar task without coaching? Claim transfer only for the last.

Keep the simplest option that works. If partials increase correction time
or obscure ordinary HTML, simplify or remove them. Add a shared arrangement
when a second real task needs it. Use these questions as gaps arise.

| Task | What to verify before moving on |
| --- | --- |
| Create and cancel | A deliberate discard clears only this draft and returns to the list |
| Conversation | An incoming reply preserves the draft and does not change the request status |
| Approval | The person can identify the record, consequence and confirmed outcome |
| Settings | Validation retains other edits and the saved values survive a reload |
| History | Returning from an entry restores the same filter and position |
| App navigation | Identity and persistent tools keep their places as the task changes |
