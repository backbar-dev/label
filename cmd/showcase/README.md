# Local Label collection trial

From the Label checkout, run `go run ./cmd/showcase` and open
http://127.0.0.1:8768/ on the same computer. The viewer binds loopback only,
uses synthetic content, reads embedded assets and writes no user data. It is a
local development tool, not a production deployment or an accepted app pattern.

Six candidates are offered: Sailcloth, Chartroom, Helm, Harbour Glass,
Drydock and Atlas. Neutral and Example remain starter packs. Helm replaces the earlier Datasheet candidate; Drydock and Atlas began as
Fieldwork and Folio. The design-stage names have no compatibility aliases. All
need review in the intended task, and Harbour Glass retains its cheap-device
measurement requirement.

The viewer now follows [six design-language briefs](../../design-docs/design-languages.md),
with overview and detail screens for each, plus an Atlas reference library. It applies real pack tokens to distinct
compositions in `ui/languages.css`; their source comments cite the brief's decision
IDs. The scenes are experimental patterns, not an automatically supported Gas or
Block style-selection contract. All content is synthetic.

For explicit dark mode the local CSS handler changes the pack's dark media
condition to `all`; for the root preview URL it resolves the existing shared-font
import to its served location. Original generated pack CSS stays unchanged.
Pack and theme inputs are allowlisted. No CDN, remote fonts, runtime build tool
or framework is used.

With JavaScript, switching preserves the note and keyboard focus and updates a
shareable pack/theme/screen URL. Without JavaScript, ordinary links and the GET form
still work, but navigation clears the note. The note is never included in the
URL, persisted or sent. Changing language selects its task-specific synthetic example. Theme changes
keep that example and its screen.

The scenes page, at `/illustrations`, shows each of the Backbar pack's scenes by day and by night side by side, at full size, at 300 pixels wide and inside a small panel. The handler for `palette.css` changes its dark media condition for explicit dark mode, as `pack.css` does.

## Design and review loop

Each direction has a [brief and review status](../../design-docs/pack-collection.md).
Use the same realistic records and states for comparison, then inspect a task
appropriate to that direction. Preserve first renders, independent findings and
the redesign. A local screenshot check and a passing pack contract are evidence
of implementation, not final visual acceptance or usability research.

For organisation/project ownership and how difficulties become issue drafts,
see [Adopting a style and learning from its use](../../design-docs/adoption-and-feedback.md).

## Controls and finder specimen

Open <http://127.0.0.1:8768/controls> to see every state of `ui/controls.css` and a
finder with fictional people rows that use the instruments. It opens on Backbar,
the pack these controls were drawn for, and offers the same pack and mode choices.
See [the controls guide](../../ui/CONTROLS.md) and [the finder](../../ui/FINDER.md).

## Shared-element specimen

Open <http://127.0.0.1:8768/specimen> to compare the same form, reading surface,
states, notice, table and confirmation dialog in all six packs. This is the
first common-element slice of the demo design work. It leaves the existing
task-specific screens intact. See [scope and sources](../../ui/SPECIMEN.md).

The form retains invalid input, exposes an inline error and reserves room for
feedback. Its actions only change the local example. With JavaScript, Apply
changes the appearance without replacing the form or moving focus. Without it,
the GET appearance form still works; editing and dialog actions are static.
No field contents enter the URL or a request.

If the default port is occupied, use `go run ./cmd/showcase -port 18768`.
The listener remains restricted to loopback on either port.

## Compare whole screens

Use the [whole-screen studies](../../design-docs/whole-screen-references.md)
to choose an interaction and a difficult state. The optional review utility
makes an offline HTML sheet from this local showcase. It uses Python 3.11+
with Playwright and its bundled Chromium headless shell. The normal showcase
and pack build need neither dependency.

Start the showcase from the checkout root with `go run ./cmd/showcase`.
In another terminal at the same root, using your Playwright environment, run

```sh
review=$(mktemp -d)
python3 cmd/showcase/review/capture.py "$review/compare.html"
python3 cmd/showcase/review/check.py "$review/compare.html"
echo "$review/compare.html"
```

If running on a different loopback port, pass `--port` to capture.py. Use a
fresh output path for each revision and keep the source revision with your
review notes. Only capture the local synthetic showcase. Keep generated HTML
outside the repository. The sheet embeds the screen images and works locally
with JavaScript, without a server or remote assets.

All six packs use the same two viewports (1280 × 900 and 390 × 844), light and
dark appearances and overview and detail views. The utility removes gallery
controls and the comparison note. It captures full pages with motion reduced.
The grid crops to the first viewport. Open a screen to see the rest or to
inspect at actual size. Escape returns to the opener. Compare hierarchy first,
then reveal names and notes and restore colour. Real app branding remains.
The Atlas-only library and the shared specimen are separate review tools.

The check exercises the sheet and its 48 captures. Study transitions in the
running showcase and verify actual work in the consumer. A successful capture
cannot tell you whether someone could complete a task.

## Compare one task across packs

Use the same synthetic records, viewport, task state and host layout for each
capture. Start with the closest existing pack. Then try the proposed tokens
alone and again with the proposed component styles. Give each run a fresh
directory outside the checkout. With `cmd/showcase` on the Python path and
a local Playwright page ready, use Playwright 1.41 or later.

```python
from review.structure import capture_structure

capture_structure(page, output_dir, artwork="header::before, .cover-art")
```

Choose selectors for decoration only. Leave controls and informative images
visible. The helper saves `full.png` and `structure.png`. The second image
keeps the space occupied by the artwork and removes colour. Check both at
phone and desktop widths. Inspect the same row, heading and action in each.
Which differences come from the tokens? Which ones depend on component CSS?
If only the example page supplies the distinctive styling, try moving those
rules beside the pack and repeat on a second task. Keep app behaviour in
the host. Use the originals to judge colour and illustration.

## Rendered layout checks

Run `CHROME=/path/to/chrome go test -count=1 ./cmd/showcase` from the
repository root. The Linux x64 job runs this test with its installed
Chrome. The test fetches the viewer's HTML and loads its stylesheets and
fonts in a browser. Six designs, two views, two colour modes and four
widths give 96 layouts. The controls and finder page adds 56 checks for
spacing, sizing, contrast and sideways scrolling across the same six designs plus Backbar.
Each controls check also renders the shared finder, list and editor partials
in a narrow column. It changes the filter, shows the retry message and
checks that the controls hold their positions. Run the separate
[frame check](#catch-movement-between-clicks) to catch temporary movement.

| Fault | What the browser compares |
| --- | --- |
| Choosing another view moves a link | Position, size, padding and gap of persistent navigation across overview and detail |
| A longer result moves another control | Navigation before and after inserting a paragraph in the work area |
| View tabs have different spacing | Computed padding across the visible tabs |
| The page scrolls sideways | Document width against the viewport |
| A form feels uneven | Compare field and button gaps with the shared spacing scale, including legends and wrapped actions. Compare single-line field sizes and button padding and heights within each row. |
| A multiline field shrinks | Measure its rendered height against the 6rem minimum |
| A target is too small | Links, selects and buttons in the example against 24 pixels, and view tabs against 44 pixels of height |
| Text or a field value is hard to read | Compare visible HTML text and form value colours with the combined background fills of the element and its ancestors. The minimum is 4.5 to 1. |
| Muted text blends into its background | Match the computed text colour to the pack’s muted colour. Require at least 5 to 1 in light mode and 6 to 1 in dark mode. A higher pack setting takes precedence. Drydock requires 7 to 1 in both modes. |
| Type is too small | Visible HTML text in the example against a 12 CSS pixel minimum |
| The rigging drawing gains a frame | Check the Drydock figure and SVG for a background colour, border, radius or shadow |
| A sentence sits inside two boxes | Count filled surfaces and four-sided borders around paragraph, list and definition text outside controls |
| Changing colour mode moves content | Navigation and example bounds between light and dark |

Chartroom places its navigation below the work on phones. Its links are
measured from the top of the navigation row so that a longer page can
move the whole row down. The colour check covers solid and translucent
fills. Inspect SVG text, images, gradients and overlapping layers by eye. The
paragraph exercise tests layout only. Apps still need to check real form
submissions and updates with their own server.

## Catch movement between clicks

With the local showcase running, use the Playwright environment from
`cmd/showcase`. Run both commands. Supply `--port` for a different loopback port.

```sh
python3 -m review.movement
python3 -m review.movement --browser webkit
```

The check selects and clears a Finder checkbox in each pack at 320, 390
and 1280 pixels. It measures the search field, checkbox, submit button and
window scroll on each sampled animation frame. A control that jumps and
returns before the action ends still fails if a frame catches it.

For a disposable local task, bring the control into view first. Use a
unique CSS selector for each element that should stay put. Include the
wait for the resulting state inside the check.

```python
from playwright.sync_api import expect
from review.movement import stationary

with stationary(page, search="#q", trigger="#review-only"):
    page.locator("#review-only").check()
    expect(page.locator("#results > li")).to_have_count(2)
```

The helper looks up each selector again after swaps. It fails on a missing
or ambiguous target, a change in its viewport rectangle or a page scroll.
For text inputs and textareas it also checks the combined border and
padding on each edge. A thicker error border can move the text inside
a fixed box. Reducing padding by the same amount keeps the inset steady.
Check the caret and the last line of a long draft separately.

Leave expanding content out of the measured set. Check its intended result
and focus separately. For a full navigation, compare the return position
instead. This check only covers frames sampled during a same-page action.

## Check that a control receives a press

A heading can cover part of a link with transparent padding. The link
still looks right and its centre can still work. Bring the whole control
into view on a local page, then check five points without pressing it.

```python
from review.movement import check_hit_area

back = page.locator(".bb-record-back")
check_hit_area(page, back)
back.click()
```

This samples the centre and four points towards the edges of one
rectangular target. It accepts a child of the target. Still exercise
the control, including by keyboard, and check the outcome. Try the
[readings page](../../examples/readings/README.md) at a laptop width
where its heading and return link share a line.

## Keep focus out of filtered results

Use this check when the search form stays outside the results. Start
with several rows. Place the submit button near the bottom of the
viewport. Choose a query with one result. Wait for the app to finish
its update inside the check.

```python
from playwright.sync_api import expect
from review.movement import filter_update

with filter_update(page, results="#records", search="#q", submit="#apply"):
    page.locator("#apply").click()
    expect(page.locator("#records .bb-record")).to_have_count(1)
```

Use one CSS selector for the results container. Keep the container
present for empty results too. The check watches focus events through
the swap, even when the row fits and the page stays still. Repeat with
the keyboard and a pointer in Chromium and WebKit. Check an explicit
return separately. That action should focus the originating row.

### Catch a late editor

Start with the list alone. In a disposable fixture, hold the response to
an edit link. Focus the search field. Run the check below with a query
that matches nothing. Release the older response inside the check and
wait for the fixture to finish. The editor must never appear, even if
another update removes it before the final assertion.

```python
with filter_update(page, results="#records", absent=".bb-record-detail", search="#q"):
    page.locator("#q").fill(missing)
    expect(page.locator("#records .bb-empty")).to_be_visible()
    fixture.release_editor()
    fixture.wait_for_idle()
expect(page.locator("#q")).to_be_focused()
```

Keep the same results container throughout. Use a selector that matches
the inserted element itself. The check observes inserted nodes inside
the container. It does not detect a class change on an existing node.

## Check single-choice Finder buttons

Run `python3 review/facets.py http://127.0.0.1:8080/requests` from this
directory with Playwright installed. Substitute the disposable local page
that uses the [Finder](../../ui/FINDER.md) markup. A local HTML path also
works. Supply `--browser webkit` to repeat in WebKit.

Use one visible toolbar with local filters. The check clicks each inactive
filter in order and returns to the initial selection. It dispatches window
focus during each press. Each JSON line
records the search field, trigger, selection and scroll position at three
instants. A changed rectangle or missed selection fails the run.
The synthetic event covers focus listeners. Also try real window switching,
keyboard operation, slow responses and the [task review](../../design-docs/task-review.md).

For a disposable list with local disclosures, add `--close-name Close`.
Use the exact accessible name of the close button. Each `bb-result-row`
needs a native toggle button with `aria-expanded` and `aria-controls`.
The last collapsed row should have enough content to put Close below the fold.
The check opens it with Enter, brings Close into view, then activates it.
It compares the opener's identity, focus and rectangle. It also reopens the
panel and tries Space on the same toggle. Use a fixture where these buttons
only affect local display. The check leaves drafts untouched.

## Check an in-place edit

Use a local fixture where the edit link requests its own destination
with HTMX and the form appears inside an existing Alpine component.
Start with the editor closed and both app scripts loaded.

```python
from review.records import check_in_place_edit

check_in_place_edit(
    page,
    link=page.locator('a[href="/edit/06"]'),
    scope=page.locator('main[x-data="drafts"]'),
    field=page.locator("#venue"),
)
```

The check presses Enter and leaves the editor open. It checks the
framework globals, the GET request and the identity of the container.
Check the pinned files separately. To test draft behaviour, start the
next check on a fresh page.

## Check an interrupted edit

Use a disposable local page with two similarly named records. Edits and
searches must stay in memory. The check types a temporary value, changes
records, returns to the draft and clears an empty search. Close the browser
context after each run. Use a fresh page at 320, 390 and 1280 pixels.

Load the app stylesheet too. The check compares the search field and both
rows with their original positions and sizes on opening and returning.
On narrow screens the editor may replace the list. On wide screens keep
the same columns and outer width even when the detail column is empty.

From this directory, adapt the locators to the fixture in a synchronous
Playwright test. Pick a heading that identifies the open record for
`detail`. An empty panel may stay visible. Supply `back` for a phone layout
with a separate list. Omit `edit` when the field is already open.
For a multi-field draft, pass the other free-text controls in `extra_fields`.
Each receives a different marker. Check that all return with the first
record and none follow the person to the second.

```python
from review.records import check_records

check_records(
    page,
    first=page.locator('[data-id="06"]'),
    second=page.locator('[data-id="04"]'),
    detail=page.locator("#detail .eyebrow"),
    edit=page.locator("#edit"),
    field=page.locator("#name"),
    extra_fields=(page.locator("#note"),),
    back=page.locator("#back"),
    search=page.locator("#search"),
)
```

Playwright can scroll a field into view before typing. The check looks
for the record heading in the viewport before that happens. A person
still needs to judge whether the result is easy to recognise.

Use a short fixture where opening a record should leave the page still.
The check measures vertical page movement after bringing the row into view.
It allows one pixel for rounding. Check longer lists and scrolling panels
separately. A phone can replace the list with the record and offer a return
to the same row. After Back, the check waits for both rows to reappear.
Scrolling down to a panel can hide the way back. If opening the editor
moves the page, measure the focused field against the viewport before
changing the layout. Keep the focus indicator in view.

## Open a record on a short phone screen

Try a long record title at larger text sizes. Open a row with the keyboard.
After the swap settles, check the return control and heading before any
action that might scroll them into view.

```python
from review.records import check_record_context

check_record_context(page, back=page.locator(".bb-record-back"),
                     heading=page.locator(".bb-record-detail h2"))
```

The check looks for the whole Back control and room for the start of
the heading. It allows a heading longer than the screen. Check separately
for overlays and a clipped focus outline. If focusing the first field
would hide the record title, try focusing the heading with `tabindex="-1"`.
If the return control, heading and field fit together, move only as far
as needed to show them. Leave the page still when all three are visible.

Press Tab from the heading. Before interacting again, check the field
label and the full focus outline. A browser can leave a partially visible
input at the edge even with scroll margins. Press Shift+Tab to reach
Back, check its outline too, then press Enter. Verify that the original
row regains focus at its previous position with the query still applied.

## Cancel a new record

Use a fresh copy of the local fixture with a short, nonempty list. Choose
row locators that include every record, even an untitled one. Each row
needs a stable key such as a record ID or a unique destination. A row
number changes when the list changes.

```python
from review.records import check_cancel_create

check_cancel_create(
    page,
    rows=page.locator("#records [data-id]"),
    create=page.locator("#create"),
    field=page.locator("#name"),
    cancel=page.locator("#cancel"),
    key="data-id",
)
```

The check fills one field and cancels the form. It expects the list to
return with the same keys in the same order. Use a fixture that keeps all
records in the page and returns directly to the list. Check persistence
separately in the app. A hidden write can leave the visible rows unchanged.

## Check live search spacing

Use the [single-column field](../../ui/FINDER.md#live-search-in-a-narrow-column)
above a short local list. Start with several records. Choose a query unique
to one record. Count only matching rows. Keep the empty message in the same
visible results container. Both the field and results span the same column.

```python
from review.records import check_live_search

check_live_search(
    page,
    search=page.locator("#people-search"),
    results=page.locator("#people-results"),
    rows=page.locator("#people-rows a"),
    query="East Harbour",
)
```

This checks focus, field size, position and clearance after filtering.
Inspect the focus outline against the selected row as well.

## Check a save after a lost reply

Open the editor on a disposable local fixture. Keep every write in memory.
Supply a function that returns a fresh mapping of record keys to field
values and a cumulative count of committed writes. Count every write,
including a second write of the same value. The fixture drops the first
reply after committing the change. The check inspects storage after each
attempt and checks that the draft survives until the retry.

```python
from review.records import check_save_retry

check_save_retry(
    page, field=page.get_by_label("Venue"), submit=page.locator("button[type=submit]"),
    alert=page.get_by_role("alert"), confirmation=page.locator(".bb-editor-saved"),
    record_id="04", value="New hall", snapshot=fixture.snapshot,
    drop_reply=fixture.drop_next_reply,
)
```

To start with a rejected edit, also pass `rejected=""` and
`error=page.locator("#venue-error")`. Choose a value the server rejects.
Use a separate locator for the missing reply, such as
`alert=page.locator(".bb-save-actions [role=alert]")`. The check verifies
that rejection leaves storage unchanged. After the correction, the field
error and its invalid state must clear before resubmission and stay clear
when the retry appears.

If the action changes its label, pass a locator for the visible retry,
for example `retry=page.get_by_role("button", name="Retry save")`.
Otherwise the check uses the original submit control. Keep the alert
locator specific to the missing reply. A stale validation message and
a second click on Save can conceal a broken retry handler.

While the reply is missing, click the label of another choice. Verify
that a locked choice stays put. If the draft remains editable, verify
that retry sends the original choice and preserves the later edit.
Compare both request bodies and count writes separately.

In separate disposable copies, write to the adjacent record and count a
second commit on retry. Expect the stored record check to catch the first
defect and the write count to catch the second. Restore the fixture and
repeat the passing case.

## Check a conflicting save in a second tab

Open the same record twice. Commit the first edit and drop its reply.
Keep the first tab open. Take a copy of the stored values and write count
before submitting a different draft in the second tab. Wait for the
server to confirm the conflict there.

```python
from review.records import check_save_conflict

check_save_conflict(
    second, alert=second.get_by_role("alert"), message=fixture.conflict_message,
    submit=second.locator("button[type=submit]"),
    retry=second.get_by_role("button", name=fixture.retry_label),
    retained=[(second.get_by_label("Note"), later_note)],
    snapshot=fixture.snapshot, before=before,
)
```

The later draft should remain available to copy. The stale form must
stop offering submission. Check the first tab separately. Retry its
original request and verify that the write count stays at one.

## Check the rendered Finder before opening a browser

Run the host renderer on a list, an open editor and a confirmed save.
Exercise both a full page and the response to an HTMX request.
The example assumes the search form stays outside the results swap.
Adapt the template names and field names to the host.

```python
from review.rendered import check_finder_render

for full in (True, False):
    name = "base.html" if full else "panel"
    for state in ("list", "edit", "saved"):
        html = render(name, state)
        check_finder_render(html, template=name, full=full, editor="venue",
                            editing=state == "edit")
```

Go can compile a program whose templates fail at execution. A file that
only defines a template named `base` can return whitespace when the host
executes `base.html`. Execute the name that holds the page. Give the
results fragment one definition. A second search input in that response
can duplicate the toolbar on every swap.

The check counts named inputs, text areas and selects in the markup.
It ignores hidden inputs that carry the filter through a save. Choose a
single edit field. Radio groups can repeat a name. Check visibility,
returned values, focus and movement separately in the browser.

For a [prepared record form](../../examples/records/host.md#prepare-one-edit),
run `python3 -B review/rendered.py data.json < rendered.html` here with the
fictional page data and its rendered edit page. The output lists each field
name and control type in the order shown on the page.

Run `python3 -B -m unittest review.test_rendered` from this directory.

## Compare Finder spacing and return focus

Start with the same unselected records at 390 and 1280 pixels. Select the
visible heading band and search form. An outer wrapper can touch the band
even when the form inside has ample space. Measure the gap to the form
separately from the search field's inset. Select the painted row, then
its title and optional identifier. Use a left-to-right vertical list.

```python
from review.spacing import measure_spacing, spacing_findings

report = measure_spacing(
    page, heading="header", finder="form[role=search]", search="input[type=search]",
    rows=".bb-record", marker=".bb-record-marker", title=".bb-record-text strong",
)
print(report)
print(spacing_findings(report, min_heading_gap=8, max_title_fraction=1/3,
                       max_marker_gap=64))
```

The example flags a gap below 8 CSS pixels, a title starting beyond
one third of the row, or more than 64 pixels between a leading identifier
and its title. Choose limits for the particular layout before reviewing
fresh builds. Inspect the raw measurements alongside the screen. A trailing
identifier has no leading gap. Larger gaps do not earn extra points.

After a save, find the unique control by its role and accessible name.
Include enough context to distinguish similar records. Allow the app to
return automatically. Use the return action only if the editor remains
open. Check focus on the control itself. Some part of the control must
also lie inside the viewport. The check leaves the scroll position alone.
Try a long title at double text size. A focused row can be entirely
below the screen after the text wraps.

```python
from review.records import record_has_focus

record = page.get_by_role("link", name=expected_name, exact=True)
assert record_has_focus(page, record)
```

Pass the live locator so the check can find a replacement after a swap.
Check the saved value, write count and retained filters separately.
A short field name beside a hint or a reference such as `C-12` can split
without the row overflowing. For text intended to stay on one line, use
a locator for the text itself. Check again with the longest nearby hint.

```python
from review.spacing import check_single_line

check_single_line(page, page.locator('label[for="field-note"]'))
```

The check uses the rendered text after fonts load. Let longer instructions
wrap and inspect their alignment separately. Avoid forcing a single line
with clipping or a smaller type size.

Run `python3 -B -m unittest review.test_spacing` with Playwright and Chromium.

## Check a native return

Disable JavaScript. Filter a long list to two or more identically named
records and enough other matches to scroll. Choose a visible record by
key near the start of the list. Capture its position before opening it.
Return through the app’s link and wait for the list and fonts to settle.

```python
from playwright.sync_api import expect
from review.records import record_has_focus

top = record.bounding_box()["y"]
record.press("Enter")
back.press("Enter")
expect(record).to_be_focused()
page.evaluate("document.fonts.ready")
assert record_has_focus(page, record)
assert abs(record.bounding_box()["y"] - top) <= 1
```

Use a fresh page at the top for this check. Verify the query and
neighbouring records too. For a row initially outside the viewport,
allow the browser to bring it into view.

With scripts on, tap Back from a record near the end of a long list.
If the app targets the [list item](../../ui/FINDER.md#return-with-scripts-off),
press Tab. Check that the first link with visible focus opens that
record. Repeat after a new entry has moved the record to another page.

## Check a rejected draft

Double the text size and use a short viewport. Enter a value the server
rejects. Scroll down until the field is above the viewport. Submit with
the keyboard. For a short correction that fits with the field, check
both together after the response settles.

```python
from review.records import check_rejection

check_rejection(page, field=field, error=page.locator("#email-error"), value=draft)
```

Check the first invalid field. The helper rejects a competing autofocus
control in the same form and focus scope, even if a script moved focus
to the expected field. On a rejected decision that needs a reason,
keep the selected choice and focus the reason. Check the full response
with scripts off as well as the enhanced swap.

With scripts off, submit a change to a second field alongside an invalid
value. The server should render both submitted values on rejection.
Repeat after clearing the second field. An empty string must survive even
when the stored record has text. Check the record key and filter too.

```python
check_rejection(page, field=field, error=page.locator("#email-error"),
                value=draft, retained=[(page.locator("#note"), submitted_note)])
```

For a submitted radio button or checkbox, pass the specific option and
its submitted value in `retained`. Both `check_rejection` and
`check_save_conflict` check that the option
remains checked. Its value alone stays the same when the selection moves.
Check an intentionally unchecked option separately with
`expect(option).not_to_be_checked()`.

Also edit the middle of a wrapped note and trigger an error on a
different field. After the swap, correct that field and Tab back to the
note. Compare `selectionStart`, `selectionEnd` and `scrollTop` with the
values before submission. Type a word and verify where it lands. Some
browsers reset the selection on focus. Checking immediately after the
swap can miss this. A pointer click should still place the caret where
the person clicked. On a full navigation, check the text and choices
separately from the caret.

Make each field the only invalid one in turn. Verify focus on the
invalid field, correct it and submit once. Check the final URL for a
stray field fragment and verify focus on the originating row. Use Back
and count POSTs separately from writes. A browser may offer to resubmit
a previous error page even when the app wrote only once. For a correction
served by GET, expect two POSTs total and one write through Back.

Also try a delayed rejection while typing in another field. Hold the
response until the new edit has focus. After the response settles, check
that the person can keep typing and that the error describes the original
field. Pass the active control and its expected text together. Repeat with
an empty string after deliberately clearing the control.

```python
check_rejection(page, field=field, error=page.locator("#email-error"),
                value=draft, active_edit=(page.locator("#note"), later_text))
```

If the error is taller than the viewport, test the reading path separately.
Use the keyboard to reach the last line and return to the field. Check
that the draft and selected options survive. A scrollable message can
pass a viewport check on its container while its last line is unreachable.

Keep the long hint in the example. Verify the correction appears before
the hint on screen and in the accessible description. Check storage
separately. Repeat with scripts off. Also try omitting the app script,
Alpine and HTMX one at a time. Use a non-empty value that passes native
validation and fails on the server. Check that the response preserves
the filter and submitted value. Correct it, submit once and reopen the
record. Expect one write in total and no change to its neighbour.

## Check an interrupted decision

Start with an empty local queue. Check that the empty message appears
without a retry or a confirmation. Add one pending record. Submit a
decision with a reason and have the fixture drop the response after
committing it. Wait for the app to finish handling the lost reply.

```python
from review.records import check_interrupted_decision

check_interrupted_decision(
    page, alert=page.locator("#retry-message"), retry=page.locator("#return"),
    alternative=page.locator("#accept"), empty=page.locator(".bb-empty"),
    confirmation=page.locator(".bb-editor-saved"),
)
```

Run both choices in a short viewport with enlarged button text.
The check expects at least 99.5% of each of the retry action and its
short alert inside the viewport, allowing for fractional pixel rounding.
Check before scrolling or clicking again. Playwright can scroll a target
into view during activation and hide the problem.

Use stable locators for the two actions even when their labels change.
The alternative can be absent, hidden or disabled. Verify the original
reason and retry with the keyboard. Count one write to the correct
record. Return to the empty queue and reopen the saved decision from
history. Check that the reason is still there and the count is unchanged.
Repeat with a long unbroken title at phone width and reduced motion.

## Check a focus ring above a sticky footer

Tab to each choice in a short scrolling pane. Check again after a lost
reply, before clicking or scrolling. Pass a control locator and CSS
selectors for its nearest pane and the footer inside that pane.

```python
from review.movement import check_focus_ring

check_focus_ring(page, control=action, pane=".decision-pane", footer="footer")
```

This checks the geometry of a CSS outline against the window, the
pane’s inner edges and the footer rectangle. Use an untransformed pane.
Check other overlays, contrast and shadow-based indicators separately.

Reserve the footer’s occupied height with `scroll-padding-block-end`
on the scroller. Leave a physical gap between the last action and the
footer too. At the end of the scroll range, scroll padding alone cannot
move the last action any farther.

## Retry while a later draft exists

Use an isolated local server. Take a copy of the saved values and write
count before submitting. Hold the first request. Type a second value
into the same field while the request is pending. Drop the connection
before the write in one run and after it in another.

For an editor with a separate retry button, check that retrying resolves
the earlier submission and leaves the later text ready to save.

```python
from review.records import check_draft_retry

check_draft_retry(
    page, field=field, retry=retry, save=save, original=first_value,
    draft=second_value, record_id=key, before=initial_snapshot,
    snapshot=fixture.snapshot,
)
```

Use the same snapshot format as the [lost reply check](#check-a-save-after-a-lost-reply).
Check the requests at the fixture too. The retry must carry the original
record key, value and submission token. Explicitly save the later draft
with a fresh token. Expect two writes in total and unchanged neighbours.
Repeat after filtering the record out of the list and opening it again.

## Reopen during a save

In the [draft trial](#retry-while-a-later-draft-exists), hold the first
request at the fixture **before** it writes. Start recording save requests
before submitting. Type a later value, filter to zero results and open
the same record again while the first request is still held.

- Check that the later text is visible and Save is disabled. Press Enter
  from the single-line field. Release the held request only after the
  attempted submission. Inspect the whole request log for an extra save.
  A server that rejects a duplicate can hide the mistake in a write count.
- Deliver a confirmation. Check that the later text remains editable.
  Save it explicitly. Expect the original value followed by the later
  value, each written once with different tokens.
- Repeat with a lost reply on either side of the write. Resolve the
  original submission before saving the later text. Compare every saved
  field in the retry with the first request. An omitted note can erase
  text when the first request never reached storage.
- Stay in the editor and change only a second field while the first
  request is pending. Try clearing it too. After confirmation, check
  its value and focus before interacting again. Save explicitly and
  verify that only the second write contains the later edit.
- Between filtering and reopening, edit a neighbouring record without
  saving it. Its Save action should remain available and its draft should
  survive confirmation of the first record.
- Reject the held submission on the server. Try this once with the
  original value still in the reopened field and once with a correction
  already typed. Only the unchanged value should carry the error and its
  description. Expect zero writes until the person submits a valid edit.
