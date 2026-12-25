---
title: Build a record screen
summary: Choose a layout, assemble the controls and check the return to work.
weight: 12
---

# Build a record screen

Start with one decision the person makes often. Give the author one row
from each table below, the chosen pack and two records with the same title.
Keep the rest for later. A small app may only need a list and one form.

For a list and editor, [run the example](../examples/records/README.md)
and try the return before changing the fields.

## Choose what stays in view

| Decision | Wide screen | Phone | Example |
|---|---|---|---|
| Which request needs a reply? | Keep the filtered queue beside the conversation. Align references and unread counts. | Open the thread in place of the queue. Return to the same reference and filter. | [Chartroom](whole-screen-references.md#chartroom--decide-which-request-to-handle) |
| Which check remains on this item? | Put the equipment mark and numbered drawing beside the checks. Update the remaining count in the item list. | Keep the mark and next check together. Collapse the equipment chooser. | [Drydock](whole-screen-references.md#drydock--connect-the-drawing-to-the-work) |
| Which value needs a correction? | Show the current value and its edit action together. | Open a short form immediately below the value. | [Fields](../ui/CONTROLS.md#fields) |

Draw the selected state first. Cover the logo and remove colour. Ask a
reader to point to the next decision. A coordinator should be able to
compare two requests. A maintainer should be able to match a check to
a part. If both screens still read as a list of titles, revise the layout.

For a Chartroom schedule, try covering the titles of two classes. Put
the date in a fixed column and line up the places left at the other edge.
Repeat the selected date and venue in the detail heading. A coordinator
should be able to pick the right session and judge whether a group fits.
Drop any badge that repeats a fact without helping that choice.

## Assemble one flow

Use the pack stylesheet and the [shared scope](../ui/COMMON.md#tokens-and-scope).
Copy the linked markup for the controls the app supports. The app supplies
the routes, permissions, wording and storage. For live filtering, start
with the [complete Finder example](../ui/FINDER.md#live-search-in-a-narrow-column).
Check the field and empty state before adding filters or detail panes.

Use the app’s own stack for interaction trials. In a Backbar app, exercise
the server response through HTMX and keep local controls in Alpine CSP.
Check focus and unsaved values after a real swap. A static study can show
the layout. It cannot establish that a draft survives a server response.

| Task | Start with | Show the result | Try the interruption |
|---|---|---|---|
| Find and read | [Live search](../ui/FINDER.md#live-search-in-a-narrow-column) or [Finder filters](../ui/FINDER.md#narrow-the-current-page) and a stable record reference | Keep the toolbar in place. Clear the detail when its row leaves the results. | Search to zero, clear the query and reopen the same record. |
| Create | [Fields](../ui/CONTROLS.md#fields) in an empty form | Show the saved reference. Explain when the active filter hides the new row. | Submit an invalid value. Keep the other values. Cancel and check that no row appeared. |
| Edit | [Standard editor](../ui/FINDER.md#use-the-standard-editor) with prefilled fields | Update the matching row after the save succeeds. Return focus to its edit action. | Edit two records in turn. Keep each draft with its own reference. Show a conflicting change alongside the draft. |
| Remove | [Danger action](../ui/CONTROLS.md#buttons) beside the named record | Show the consequence before commitment. Focus the next row after removal, or the list heading when empty. | Cancel once. Check that the same record stays selected. Then remove the last result. |
| Change several | [Choices](../ui/CONTROLS.md#fields) and a selection count | Identify the affected set before applying the change. Show which rows still need attention. | Change the filter. Check that hidden records cannot enter the action unnoticed. |

## When several inputs share one result

Use one form for one allocation. For example, a theatre divides 18 radios
among three teams. Show the remaining count beside the quantities. Check
all three quantities on the server and save them together.

Hide the old count as soon as an input changes. Keep its space while HTMX
updates the result. A failed read should keep the draft and offer another
check. With scripts off, a normal form action can check without saving.

An earlier reply can arrive during the delay before the next request.
`hx-sync="this:replace"` only cancels the earlier request when the next
one starts. At `htmx:beforeSwap`, reject a reply if the inputs have changed
since the request. The [records script](../examples/records/records.js)
checks search this way. A separate preview needs its own check.

[Hold a reply](../cmd/showcase/README.md#catch-a-late-editor) for 18.
Change the total to 19 and release the reply during the input delay.
Check that the page never shows 19 as valid, even briefly. Measure focus,
control positions and scroll throughout.

## Return to an edit after a server update

For a short list with an editor in the same space, keep one container
mounted. Let HTMX replace its contents with the list or form. Keep filters
outside the swap. Use ordinary links and a POST form inside it.

```html
<main x-data="drafts" x-on:input="remember"
      hx-boost="true" hx-target="this" hx-push-url="false"
      hx-swap="innerHTML settle:0ms show:none focus-scroll:false">
  <section x-init="mount" data-record="06">
    <!-- The server renders the current form here. -->
  </section>
</main>
```

Here the form needs no transition. With a delay, Alpine can focus a new
field before HTMX has attached the submit handler. Try pressing Enter as
soon as focus arrives. Check that the server receives an HTMX request and
the other record’s draft survives. If a transition needs time to settle,
move focus after `htmx:afterSettle`.

The app registers drafts with Alpine CSP. Its remember method keeps input
by record ID and field name for this page. Each response includes a fresh
section. Its mount method restores any draft, including an intentionally
empty string. A visit to the list keeps the draft. Cancel discards only
that record’s draft. Save clears it only after the server confirms success.

For this in-place task, leave the URL alone. Give a destination that people
need to bookmark its own URL. Keep focus visible after each swap. Focus
the invalid field on rejection and the originating edit action on return.
Use `focus({preventScroll: true})` only when the target is already in view.

Try two records with the same title. Start edits on 06 and 04. Reopen 06,
cancel and check the original value. Submit an empty required field and
correct it. Save, then change the saved value in the fixture. Reopen 06.
The later correction should appear and 04 should still have its draft.
Repeat using Enter. With scripts off, check the ordinary edit, rejection,
correction and return without assuming in-memory drafts survive navigation.

## Recover an interrupted save

Keep the form in place while saving. Mark it busy and use
`hx-disabled-elt="find button"` on a form with one submit button. If the
connection drops, clear the busy state and keep the draft. Tell the person
when the outcome is unknown. The server may have saved the change before the reply was lost.

Offer a retry only when the server can recognise a repeat submission
and prevent a second write. Send the original token and the exact values
submitted the first time.

Without a token, keep the draft open and let the person check the saved
records. A shared list may show only the latest 50 notes. A missing note
could be older, filtered out or still on its way. Someone else may have
written the same words. Tell the person when the save is still uncertain.
Keep the draft out of the lookup URL. If the app allows a second copy, ask the
person to confirm that choice before sending the same text again.

If the submitted choices stay locked until confirmation, include their
labels in the locked region. A click on a label can still change a radio
button when only the input is inert. Keep the retry action outside that
region. If editing can continue, [keep later edits separate](#when-typing-continues-during-a-save).

Test these cases against a disposable server and count writes.

| Interruption | What to check |
|---|---|
| Press Enter twice during a slow save | One submission reaches the server. |
| Disconnect before a write with a token | The draft stays visible. Retrying with the same token saves it once. |
| Lose the reply after a write with a token | Retrying with the same token leaves one write in total. |
| Someone else corrects the record before retry | Show the current value and preserve the correction. |
| Lose the reply without a token, then add 50 newer notes | Checking the list keeps the draft and sends no write. Pressing Enter again cannot silently add a copy. |

### When a search overlaps a save

Delay the save, then change the search. Test each order of the replies.
A confirmation can arrive while the old editor is still on screen.
Check whether the search has changed since submission before replacing
the panel or moving focus. The current editor may also contain a later
draft. Clear only the draft the server confirmed. Keep a later edit
separate from a retry of the original submission.

Use the [filter check](../cmd/showcase/README.md#catch-a-late-editor)
to catch a stale confirmation even if the newer results soon hide it.
Repeat with a lost save reply. Reopen the record and check that retrying
the original action cannot add another write.

### When typing continues during a save

For a retry, keep the submitted value and its token separate from the
editable draft. After a lost reply, show which value the retry will send.
Keep the later draft visible. Enable its save only when the first outcome
is known.
A successful retry confirms the first value. Leave the newer text alone
until the person saves it with a fresh token.

Keep track of outstanding requests outside the replaceable editor.
An editor can leave the page before its request finishes. Check recovery
both in place and [after reopening](../cmd/showcase/README.md#retry-while-a-later-draft-exists).

### When a report includes a photo

Send a report with a photo. Change the description or choose another
photo while the server is still saving. Try three replies.

| Reply for the earlier report | What the person sees |
|---|---|
| A receipt | Confirmation of the earlier save. The new draft stays open and unsent. |
| A possible duplicate | A choice to send a separate report only if the details and photo still match. |
| No reply | A way to check the saved reports without losing the current draft. |

Keep the file input outside the HTMX swap. Replace only the feedback on
a correction. A receipt sent with `HX-Redirect` can still take the person
away before a swap. For an edited draft, handle that receipt in
`htmx:beforeOnLoad` on the form. Cancel only the obsolete navigation.
Keep sign-in and other redirects working.

Try the same correction with scripts off. A full page clears the file
picker. If someone chose a photo, ask them to choose it again or explicitly
continue without it. Check that an empty picker alone cannot save a report
without the photo.

After a receipt, send the second draft with the replacement photo. Open
both reports and check which photo belongs to each.

### Reopening a record before the reply

A replacement form has its own submit button. Disabling the original
button for the duration of the request leaves the new one available.
Keep the outstanding request with the record key on the persistent
ancestor. When mounting an editor, look up its key before enabling Save.
Guard submission too, including Enter from the field. Other records
can still be edited.

When the request finishes, match both the record and the outstanding
submission before changing anything. Handle completion even if the
original form has left the document. On confirmation, give any later
draft a fresh token. On a missing reply, keep the original submission
available for recovery. The server still owns duplicate detection.

On validation failure, check whether the current draft still matches
the rejected value. If it does, restore the field error even when the
original form has been replaced. If the person already corrected it,
leave their text and focus alone. A validation failure with a known
outcome needs no retry of the rejected value.

After an explicit discard, give a fresh edit its own submission token.
Test by retyping the rejected text before the old reply arrives. Matching
the text and record alone can attach the old error to the new draft.
Discarding local text cannot cancel a write already sent to the server.
If it commits after reopening, refresh untouched fields from the saved
record. Test with an input the server reformats so that copying the
submitted text back into the field would fail. Preserve any newer input
and its submission token. Discard the newer draft too. Reopening should show the confirmed
value and the server should have recorded just one write.

[Try reopening while the save is held](../cmd/showcase/README.md#reopen-during-a-save).

### When the queue runs out

For a form with two outcomes, use the [decision pair](../ui/CONTROLS.md#two-decisions-with-a-retry).
Keep the action values stable when the labels change. Try the longest
translation for each action. Check the accessible name before and after
a lost reply and compare the submitted field name and value on both attempts.

A missing reply leaves the final decision unresolved for the person who
sent it. Keep the reason and offer the same action for retry when safe.
Wait for confirmation before showing that the queue is empty.

Open the same item in two tabs. Lose the first reply after the server
records the decision. Try the other action in the second tab. On a
confirmed conflict, keep the reason visible, remove any retry label,
disable both actions and focus the explanation. A safe retry in the
first tab should recover the recorded decision without a second write.

Keep the retry explanation and action in view together. Check both
choices at double text size on a short screen. If an editing hint no
longer applies while the field is read-only, its space can hold the
explanation. Reserve room for the longer message. A tall stack of
buttons can still push the message above the viewport. Check for
unnecessary padding that makes a label wrap again.
[Check the final decision](../cmd/showcase/README.md#check-an-interrupted-decision)
and reopen the saved result from history.

## Keep a new draft separate

Open an empty form from the list. Keep the draft outside the saved rows
until the save succeeds. On a phone, cancelling creation returns to the
list. Cancelling an edit returns to the existing record. Preserve the
query on both paths. Return focus to the action that opened the form.

Bind a record action when its control appears. An empty detail has no edit
button. Check that the list loads before opening a record. Then try
[cancelling a new record](../cmd/showcase/README.md#cancel-a-new-record)
before and after a search.

## Hand the author a concrete brief

> Two requests are titled Trolley wheel. Request 04 concerns the front
> tyre. Request 06 concerns the rear axle. A coordinator needs to read
> both and correct a note on 04. Only reading and editing are available.
> Use Chartroom, Finder and the edit row above. Keep unsaved notes for
> the life of this page. Show the phone return and the failed save.

For an inspection, keep the two records. Give the maintainer a drawing
and two reversible checks per trolley. Replace the conversation with
the work sheet. Show progress for each trolley after switching twice.

Use the [task review](task-review.md#score-the-observed-screen) at phone
and desktop widths. Try a keyboard change while the field has focus.
A replacement that drops focus or resets the caret fails the edit.
An open detail below a full phone list can leave the person looking at
an unchanged screen. Check the visible result immediately after activation.

## Further reading

[Carbon data tables](https://carbondesignsystem.com/components/data-table/usage/)
show how selection changes the available actions.
[GOV.UK check answers](https://design-system.service.gov.uk/patterns/check-answers/)
shows how to return to an earlier answer with the value filled in.

## Check the first build

Run the [interrupted edit check](../cmd/showcase/README.md#check-an-interrupted-edit)
on a disposable local list. Save the result before coaching the author.
Try the same two records with a keyboard. Check where focus lands after
a change. Ask a fresh reader to recover the draft without naming a control.
