# Finder

`finder.css` is the one pattern for every long list: people, apps, groups and
cards. The owner approved it on 14 December 2026. Label owns the appearance. The
app owns the data, the counts, the links and the order. Load `common.css`,
`controls.css` and `finder.css`, and `instruments.css` when a filter or a row holds
an instrument, inside a `bb-ui` or `bb-engineering` root.

## The rules

- **One search box.** It is a `role="search"` GET form with a real label.
- **Filters are counted steps.** Each filter is a link, or a checkbox in a GET
  form, with a label and a true count taken from the same query as the list.
- **The chosen filter is chosen by shape as well as colour.** A link takes
  `aria-current="true"` and a checkbox is `:checked`. A chosen filter has a thick
  edge, a filled marker, a bar along its lower edge and a bold label.
- **Every row has the same cells in the same places.** A fact that is missing
  appears as missing, in a `bb-missing` mark that says so in words.
- **A row has at most five cells, the same on every row.** A list page picks its
  five and keeps them in the same places for every row. Facts that do not fit
  belong on the item's own page.
- **Rows that need attention come first.** The app sorts them first and gives the
  row `data-attention`, which adds a bar and a tint. A `bb-list-flag` under the
  name says why, in words.
- **A count line says how many are shown and how many exist.**
- **Paging is two plain links,** previous and next, with no script.
- **Nothing scrolls sideways.** On a narrow screen each row becomes a block, so
  the list needs no horizontal scrolling at any width.
- **The list works with no script.** Nothing here needs one.

## Markup

```html
<div class="bb-finder">
  <form class="bb-finder-search" role="search" action="/people" method="get">
    <div class="bb-field"><label for="q">Search people</label>
      <input id="q" name="q" type="search"></div>
    <button class="bb-button bb-button--primary" type="submit">Search</button>
  </form>
  <nav aria-label="Filter people by state">
    <ul class="bb-facets">
      <li><a class="bb-facet" href="/people?show=attention" aria-current="true">
        <span class="bb-facet-label">Needs attention</span><span class="bb-facet-count">2</span></a></li>
      <li><label class="bb-facet"><input type="checkbox" name="g" value="guest">
        <span class="bb-facet-label">Clubhouse network</span><span class="bb-facet-count">212</span></label></li>
    </ul>
  </nav>
  <p class="bb-list-count" role="status">Showing <strong>50</strong> of <strong>247</strong> people</p>
  <div class="bb-list-wrap">
    <table class="bb-list">
      <caption>People, with those needing attention first</caption>
      <thead><tr><th scope="col">Person</th><th scope="col">Reach</th></tr></thead>
      <tbody>
        <tr data-attention>
          <th scope="row"><a href="/people/amira">Amira Haddad</a>
            <span class="bb-list-sub">amira.haddad@example.com</span>
            <span class="bb-list-flag">Invitation expired</span></th>
          <td class="bb-list-fact" data-label="Reach"><span class="bb-ins">...</span></td>
        </tr>
      </tbody>
    </table>
  </div>
  <nav class="bb-pager" aria-label="Pages of people">
    <span class="bb-button" aria-disabled="true">Previous</span>
    <span>Page 1 of 5</span>
    <a class="bb-button" href="/people?page=2" rel="next">Next</a>
  </nav>
</div>
```

Checkbox filters belong in a GET form with a button that applies them. A facet
may hold an instrument from [`instruments.css`](INSTRUMENTS.md) before its label.
Give a cell that holds a figure the class `num`, and a cell that holds an
instrument the class `bb-list-fact`. A `bb-list-sub`
line beneath the main cell's name holds the second detail, such as an address.

## Classes

| Class | Holds |
|---|---|
| `bb-finder` | The whole pattern. |
| `bb-live-search` | A full-width search field above live results. Use with `bb-field` directly inside `bb-finder`. |
| `bb-finder-search` | The search form. It holds a `bb-field` from [`controls.css`](CONTROLS.md) and a button. |
| `bb-facets`, `bb-facet` | The list of filters, and one filter. |
| `bb-facet-label`, `bb-facet-count` | A filter's label and its true count. |
| `bb-list-count` | The count line. |
| `bb-list-wrap`, `bb-list` | The bordered container, which also decides when rows stack, and the table. |
| `bb-list-fact`, `bb-list-sub`, `bb-list-flag`, `bb-missing` | A one-line cell, a second detail, the reason a row needs attention, and a fact that is missing. |
| `bb-pager` | The previous and next page links. |

## Why not `bb-table`

`bb-table` and `bb-table-wrap` live in `engineering.css`, which styles only
`bb-engineering`. The finder must also work under `bb-ui`, so `bb-list` and
`bb-list-wrap` carry their own table rules, with the same markup conventions: a
real table, `th scope`, and a `num` class for aligned figures. The stacked form
is written once, in `common.css`, and serves both.

## Small screens

When `bb-list-wrap` is narrower than 800px, each row stacks. The first cell is the
row's heading. Every other cell becomes a line with its column name on the left
and its value on the right. A row that needs attention keeps its bar, its tint
and its reason. The header row is hidden from the eye and stays available to
assistive technology. The breakpoint follows the width of the wrapper, not the
screen, so a list in a narrow column stacks on a wide screen. A browser without
container queries stacks the rows when the screen is 800px wide or less.

The column name comes from `data-label`, which every cell after the first must
carry and which repeats the text of that column's `th`. A cell without
`data-label` shows its value with no name. The first cell is normally the row
`th`, and carries no `data-label`. Long names and addresses wrap at any point
and are never truncated, and the page does not scroll sideways at 320px.
At about 400px the facets take a full row each and nothing is clipped. Targets are at least 44px at widths up to 800px.
Forced colours keep the chosen filter's thick edge and the attention bar.

## Narrow the current page

Use `bb-refine` for optional controls that act on rows already loaded.
Keep the Finder GET form and paging links intact. Leave all rows and links
available when scripts are off. Reveal the controls once the app is ready.

```html
<div class="bb-refine" hidden>
  <label>Search <input type="search" aria-controls="results"></label>
  <div class="bb-facets" role="group" aria-label="Status">
    <button type="button" class="bb-facet" aria-pressed="true">
      All <span class="bb-facet-count">6</span>
    </button>
    <button type="button" class="bb-facet" aria-pressed="false">
      Open <span class="bb-facet-count">4</span>
    </button>
  </div>
  <div class="bb-refine-meta">
    <span role="status">6 of 6 on this page</span>
    <button type="button" class="bb-facet" hidden>Clear</button>
  </div>
</div>
```

Keep the controls outside the results that HTMX replaces. The app can use
Alpine to store the search and selected status. After each swap, apply the
search to the new rows, count each status, then apply the selected status.
Update the pressed states and announce how many rows remain. Keep a way to
clear both choices when no rows match. Keep detail links usable as ordinary
links and return focus to the control or the chosen detail after a swap.

Group the count and reset button in `bb-refine-meta`.
Keep the reset button in the markup and toggle its hidden attribute.
The count and button have their own space so choosing a filter leaves
the search field in place.

Use `bb-identity` around the account name and its `bb-identity-role` label.
Give each result the `bb-result-row` class. Group its controls in `bb-row-actions`.
Use a button for a local disclosure. A link can open a real page when
scripts are unavailable. Keep each disclosure beside the record it affects.

```html
<li class="bb-result-row">
  <h3>Trolley wheel · REQ-024</h3>
  <div class="bb-row-actions">
    <button type="button" aria-expanded="false" aria-controls="detail-024">Description</button>
  </div>
  <div class="bb-row-detail" id="detail-024" hidden>
    <p>The front wheel needs a tyre.</p>
  </div>
</li>
```

The app toggles `hidden` and `aria-expanded` together. For private text
load the detail only on demand. Hide the detail when filtering out its row.
Keep the action label stable while the indicator turns.

For a disclosure, connect the control to a `bb-row-detail` panel with
`aria-controls` and update `aria-expanded` when the content arrives or closes.
Keep the record status on the row. The panel shows the requested detail.
Use `bb-reveal` for a newly selected preview. Reduced motion skips the entrance.

Keep the same `bb-tabs` navigation on each destination with an ordinary link
back to the list. Mark the current page with `aria-current="page"`. When
replacing a section, preserve search, filter and drafts in the current page
and keep the initiating control in view.

Use `bb-results` on the changing list. Reserve `bb-list-option` for an
action that applies to the whole list. Keep filters outside the
replaced list and retain focus without scrolling.

For a short task opened from a row, call `showModal()` on a native
`dialog` with class `bb-task`. Put a labelled heading and close button in a direct
`header`, followed by a `div` with class `bb-task-body`. Only the body scrolls as
entries arrive. Restore focus to the initiating row with `preventScroll`
and keep unsent text with its original record. The [cue sheet example](../examples/short-task/README.md)
keeps an edited note when the dialog closes. Its link also opens a full
page with scripts off.

Wrap the toolbar and results together in `bb-filter-view` to keep a
viewport of space available when a filter hides the last row.

For a toolbar joined to the results, set `--bb-refine-radius` to its top
corner radius. Toggle `data-empty` on `bb-filter-view` when no rows match
so the toolbar closes at both bottom corners.

### Keep the control under the pointer

Let Alpine own the toolbar and filter state. Give HTMX a separate results
target. Reapply the filters after the results swap. Refresh after a confirmed
write or a relevant server event. A window focus event can arrive between
pointer down and pointer up. Replacing content then can move the control
before the click lands.

Keep row fragments out of subsequent swap URLs. A fragment can scroll the
document even with `focus-scroll:false`. Use explicit selection state for
a preview and preserve keyboard focus indicators. Avoid global scroll resets.
When a dialog closes, return focus with `preventScroll`.

Test by returning from a record, pressing a facet, restoring window focus
and releasing the pointer. Check that the facet toggles once, the toolbar
stays put and no list request fires. Repeat with zero matches and a narrow
viewport. Test keyboard activation and Back separately.

## Live search in a narrow column

Start with the whole example. Adjust the paths for your app. If the page
already has a [shared root](COMMON.md#tokens-and-scope), keep it and copy
only the Finder inside it. Without the root the browser draws its default
search field even when all four stylesheets load.

```html
<link rel="stylesheet" href="brands/chartroom/brand.css">
<link rel="stylesheet" href="ui/common.css">
<link rel="stylesheet" href="ui/controls.css">
<link rel="stylesheet" href="ui/finder.css">
<body class="bb-ui">
  <div class="bb-finder">
    <div class="bb-field bb-live-search">
      <label for="people-search">Find a person</label>
      <input type="search" id="people-search" aria-controls="people-results">
    </div>
    <div id="people-results">
      <div id="people-rows"></div>
      <p id="people-empty" hidden><!-- App supplies the empty message --></p>
    </div>
  </div>
</body>
```

Keep the field and people-results mounted. Replace the rows in people-rows
and show people-empty when the last match disappears.

For an app using HTMX and Alpine CSP, put bb-finder on the GET form.
Give the input a name. Keep the Alpine component on the form and let the
server render the results. Use `hx-target="#people-results"` and
`hx-swap="innerHTML focus-scroll:false"` on the form. The response
contains the rows or the empty message. Leave the outer container in
place. Check that submitting the form still works without scripts.

At the default 16px text size, check for a full-width field at least 48px
high and a 16px gap before results. If the gap disappears at zero matches,
check that the empty message is inside people-results.

Tab to the input and test several,
one, zero and restored matches. Check the entire focus ring, the gap
above the first result and the position of the caret. A selected row's
tint must end clear of the ring.

## Search and filter records

Use [the record finder](_record-finder.html) when the task needs a search
field and at most one group of mutually exclusive choices. The partial
renders the controls inside your GET form. Omit Filters for search alone.
Use the same pack, common, controls and finder styles as the list below.
Set `data-pack` to the pack name on the `bb-ui` root.

```html
<div class="bb-record-workspace">
  <form method="get" action="/records" hx-get="/records"
        hx-target="#records" hx-sync="this:replace"
        hx-swap="innerHTML settle:0ms show:none focus-scroll:false">
    {{template "_record-finder.html" .Finder}}
  </form>
  <div id="records">{{template "bb-records" .}}</div>
</div>
```

When results contain boosted links, the search form controls when HTMX
attaches their handlers. A visible link can still follow its ordinary URL
during the settle delay and lose a draft held in memory. Use zero settle
time on the search swap as well as the [editor swap](../design-docs/record-flows.md#return-to-an-edit-after-a-server-update)
when neither needs a transition.

Test with a draft open. Filter to zero results, then bring the record
back. Press Enter on its link as soon as it appears. Check that the
request carries `HX-Request`, the document stays mounted and the field
contains the draft. Waiting for `htmx:afterSettle` before pressing Enter
would miss the gap.

[Check the rendered page and fragment](../cmd/showcase/README.md#check-the-rendered-finder-before-opening-a-browser)
before testing interactions. Give any illustration above the form explicit
width and height in the markup. Verify the first result remains in reach
when a host stylesheet changes.

Give Finder these fields. Use the app's own labels.

| Field | Meaning |
| --- | --- |
| SearchLabel, Query | Visible label and current value of the search input named `q` |
| FilterLabel | Legend for the radio group named `filter` |
| Filters | Entries with Label, Value and a boolean Selected. Select one, including an all-records choice when useful. |
| SubmitLabel | Visible action for applying both values |

Keep `bb-record-finder` outside the results swap. Use `bb-record-workspace`
for a page where the list can shrink below the viewport and pull the search
field down. It reserves a viewport of height from the start of the workspace.
Include the header inside the workspace. A border above a full viewport
adds its own height to the page. Use an inset shadow for a decorative band
or subtract the measured space above the workspace from its minimum height.
Check that a short list has no scroll range and a tall editor still scrolls.
Omit it for embedded lists. The form above leaves 16px before results at the default text size.

On a full GET render the page. On an HTMX GET return the content inside
records. Include the active query and filter in row and return URLs.
Give the app ownership of the result count and its live region. Keep any
Alpine draft state on a persistent ancestor. If a save is pending, avoid
cancelling it with a search. Use a separate form for the editor.

Decide where to move focus from the action that requested the update.
A click on Apply can leave the document body active in WebKit. Reading
`document.activeElement` after the swap can mistake that click for a
return from an editor. In an HTMX host, identify the initiating control
from `event.detail.requestConfig.elt` during `htmx:beforeSwap`. Restore
the editor’s original row only for an explicit return. [Test filtering with a low submit
button](../cmd/showcase/README.md#keep-focus-out-of-filtered-results)
and with the first row already visible.

Someone may tab into the old results while a filter request is pending.
Just before the swap, check whether focus is inside the rows being
replaced. If so, remember the focused record’s stable key for that
request. If removing the row leaves focus on the body, focus the same
key in the replacement list or the search field if the key disappeared.
Leave any other focused control alone. Avoid scrolling an already visible
target. Test both outcomes, then go Back twice and check the query,
selected filter and scroll position on each page.

Start with a search that has one result. Type a different query that
matches two records. Open the second record and use browser Back.
Check the address, field, both rows and focus together. Try another
live search to check that the page still has its scripts.

For a search with a shareable URL, the app can use
`history.replaceState` to keep the list entry in step with the results.
Keep existing history state. Use the query and filters that produced
the rows. The field may already contain a newer, pending query.
Typing should not add a history entry for each letter.

If the same URL serves a full page and an HTMX fragment, include
`HX-Request` in the response’s `Vary` header on **both** responses.
Keep any other fields already listed there. Otherwise Back can restore
a cached fragment on its own. Check for the page heading and navigation
as well as the results.

Repeat with two identically titled rows in reverse order. A list refresh
has no return target unless the request supplied one. A default record
key used to render the page can make a newly mounted component take
focus back from the correct row. Activate the focused link and check
the record it opens.

In Hugo use `{{ partial "_record-finder.html" .Finder }}` only with a real
GET endpoint. On a static site without search, use prebuilt category links
and [the shared rows](_record-rows.html). Leave the unused controls out.

## List and detail

[Try the complete example](../examples/records/README.md) for a live search,
a form and a return to the same row in Gas. A static Block index can use
the same row template.

For a short list beside an editor, take [the layout](_records.html),
[the rows](_record-rows.html) and the three stylesheets above from the same
Label pin. In Gas, copy both HTML files from `brands.Files()` into
`internal/web/templates/` at generation time. Keep both filenames.
Keep the app layout and its scripts. Use the shared root on the body.

For [Atlas](../design-docs/design-languages.md#atlas--reading-and-understanding),
load the Atlas pack and put `data-pack="atlas"` on the `bb-ui` root. The same
rows become a ruled index with numbered entries and underlined serif titles.
The marker is optional. Wrap the page heading and an optional illustration
in `bb-atlas-title` outside the swap target. A long title wraps beside the
image or stacks above it. Omit the image when it adds nothing.

```html
<div class="bb-atlas-title">
  <h1>{{.Title}}</h1>
  {{with .Decoration}}<img src="{{.}}" alt="">{{end}}
</div>
```

Define the page content and the detail in the app. Here the page passes
its data to the layout and the layout passes Detail to the form.

```html
{{define "content"}}{{template "bb-records" .Data}}{{end}}
{{define "bb-record-content"}}{{template "edit-form" .}}{{end}}
```

Supply Rows in display order. Each row has URL, Title, Marker, Summary,
Meta and Current. Current is a boolean. Use empty strings to omit the
marker, summary or metadata. Supply Empty for zero rows. Use a nil Detail
for the list alone. With Detail, supply BackURL and BackLabel to return to
the same filtered list. Include a way to cancel inside the form at any width.
With no detail selected, the optional `bb-record-overview` block receives
the page data. Use it for useful context such as a tally of work left.
It is empty by default.

Check the layout before selection, with detail open and after return.
A scrollbar can narrow the container enough to hide a previously visible
column. Test just above and below the split with a tall detail and a
scrollbar that takes up space. If the page started with two columns,
verify the list stays visible and its controls keep their positions
throughout. A matching final layout alone misses this failure.

The `bb-records` container measures the space available to `bb-record-layout`.
At 46rem the `bb-record-list` and `bb-record-detail` sit side by side.
Reserve the same list width when the detail closes. Opening, selecting
and closing should leave each row in place. In less space an open detail
replaces the list. Use `bb-record-back` to return to the list. For a
separate action such as closing an editor into a summary, define
bb-record-secondary in the app and show the appropriate link at each width.

For an ordinary GET on the current path, include `_record-finder.html`
and use the whole page as the argument to `bb-record-search`.

```html
{{define "bb-record-tools"}}{{template "bb-record-search" .}}{{end}}
```

The form reads the labels, query and filters from `.Finder`. It sends
the current search without the selected record ID. Check that the search
field still shows the query after returning to the matching row.

For a different action or live filtering, supply your own form inside
`bb-record-tools`. Pass `.Finder` to `_record-finder.html` inside it.
For live filtering replace the `bb-record-rows` list with `_record-rows.html`. When a
filter removes the current record, return the whole layout with no Detail.

For a persistent search form with radio filters, scope each HTMX trigger
to its own control. Wrap selectors containing spaces in parentheses.
For example, on a form with `id="find"` use

```html
hx-trigger="submit, input changed delay:180ms from:(#find input[type=search]), change from:(#find input[type=radio])"
```

Type a query, wait for the results and Tab to a row. Count the requests.
Leaving the search field should not send the query again. A second swap
can replace the row while the person is moving focus to it. Change a
radio filter and check that it sends one request with the current query.

When search and edit links both replace the same panel, coordinate their
GET requests. For example, give the search form above `id="find"` and
keep its `hx-sync="this:replace"`. Use `hx-sync="#find:replace"` on the
links that fetch the editor. A later search can then cancel a slow read
before it reopens the editor and takes focus. Keep saves outside this
group. If a parent supplies the link behaviour, override it on the save
form with `hx-sync="this:drop"`. Preserve the draft until the app confirms
the write. [Test the delayed response](../cmd/showcase/README.md#catch-a-late-editor)
with the actual app scripts.

A delayed search leaves a gap between typing and sending the GET.
An earlier editor response can still arrive in that gap. In the app,
count changes to the search as soon as the input event fires. Remember
the count for each panel GET at `htmx:beforeRequest`. If it has changed
by `htmx:beforeSwap`, set `event.detail.shouldSwap = false` for that
outdated read. Test by releasing the editor response immediately after
typing and again after the results arrive. Keep writes separate.

Each `bb-record` is one link. Use `bb-record-marker` for a short identifier,
`bb-record-text` for the title and summary, and `bb-record-meta` for a
supporting fact. The `bb-empty` row takes the place of the links.
Keep the Alpine component outside the replaced region. Before opening a record,
remember its link and its top edge in the viewport. On return, restore
that row to the same position if it still exists. Focus it without another
scroll. When opening the editor, check both edges of the field before
suppressing focus scroll. On a long list the field can be above the viewport.
Test from a later row near the top of the screen as well as the first row.

### Return with scripts off

Include the originating record key and filters in the Back link.
Match the key against the filtered rows on the server. Two rows can
share a title.

For Go templates, add these definitions to the app’s page template.
The shared partials leave both blocks empty by default.

```go-html-template
{{define "bb-record-row-focus"}}{{if .ReturnFocus}} autofocus{{end}}{{end}}
{{define "bb-record-search-focus"}}{{if .ReturnSearch}} autofocus{{end}}{{end}}
```

Supply a Boolean `ReturnFocus` on each row and `ReturnSearch` on
the Finder. Set both to false for initial loads, searches, open
editors and HTMX fragments. On a full page return, set `ReturnFocus`
only on the matching row. If that row has left the filtered list,
set `ReturnSearch` instead. Check that another row with the same title
stays unselected. Repeat with scripts off.

Keep only one autofocus target. A fragment link can scroll an already
visible row to the top. [Check both focus and position](../cmd/showcase/README.md#check-a-native-return)
on a list longer than the screen.

Some apps already return to a fragment instead of using autofocus.
Keep the record link’s unique ID in the Back link for keyboard use,
modified clicks and visits without scripts. If a tap or click leaves
a focus ring around the whole row, send just that plain pointer
activation to an ID on the enclosing list item. Keep the same filters
and page. Tab should reach the record link first, with visible focus
and no jump. If the record has moved off the page, give the return
target a link to that record. Leave keyboard outlines intact.

For a multi-field editor, leave the fragment off the form action.
A fixed target such as `/save#venue` can take focus from another
invalid field and follow a redirect back to the list. Choose the
first invalid field after validation. On a full error page give
that field autofocus. If the app redirects to a correction page,
target the field on that GET and keep submitted values out of the URL.
Return to the filtered list after success with no field fragment.

## Use the rows in Hugo

In a Block site, keep the site's base layout. Copy the same
`ui/_record-rows.html` to `layouts/_partials/_record-rows.html` and load
the same stylesheets. Map the site's pages to the row fields above.
For a section list, pass false for Detail and supply the site's empty
message. Render inside the shared root.

```go-html-template
{{ partial "_record-rows.html" (dict "Rows" $rows "Detail" false "Empty" $empty) }}
```

A row links to an ordinary page. The site can build this list without
an editor or any JavaScript.

## Use the standard editor

Start with [the list and detail files](#list-and-detail) and
`ui/_record-editor.html`. It defines bb-record-content. The app supplies
bb-record-form with its own route, fields and validation. Reuse the row's
Marker, Title, Summary and Meta on Detail so the person can confirm the
record before saving. The `bb-editor-marker` shows its short reference.

```html
{{define "bb-record-form"}}
<form{{template "bb-record-save" .Action}}>
  {{template "fields" .}}
  {{template "bb-save-actions" .}}
</form>
{{end}}
```

Pass a nonempty, same-origin application route in Action. The optional
`bb-record-save` attributes send a normal POST without scripts. With HTMX
the same route must return one complete `bb-records` root, including the
list, for both validation and success. HTMX replaces the nearest such root.
The save uses `settle:0ms` so HTMX processes the replacement form before
the next input event. To test this, submit a correction immediately after
validation and check that both POSTs carry `HX-Request`. A delayed settle
can let the second submit navigate away from the editor.

A boosted Cancel link inside the form inherits the form’s swap settings.
The form repeats `show:none focus-scroll:false` so the link leaves a visible
target in place. Check the scroll position after HTMX settles. Returning
focus to a visible search field can still leave it off screen if the
boosted link then scrolls to the results.

Keep any outer page wrapper outside the response. If the app returns a
different fragment, keep the app’s own target and swap.

The form uses `hx-sync="this:drop"` to discard a second activation while
the first request is pending. Try pressing Enter twice, then double-clicking
in a separate test. Delay a failed reply and count requests before offering
a retry. A busy style alone can leave a second request in the queue.

Check the first save in this order.

| Try | Verify |
|---|---|
| [Reject one field](../cmd/showcase/README.md#check-a-rejected-draft) | Focus the invalid control. Keep other values and choices. For HTTP 422, explicitly allow the expected validation fragment to swap. |
| [Correct it and lose the reply](../cmd/showcase/README.md#check-a-save-after-a-lost-reply) | Keep the submitted token and values. Clear the corrected error. Show the missing reply alert. [Check whether retry is safe](../design-docs/record-flows.md#recover-an-interrupted-save). |
| [Save from a stale tab](../cmd/showcase/README.md#check-a-conflicting-save-in-a-second-tab) | Keep the draft accessible and explain how to reconcile it. |

### Put the error on the control

The editor also defines two optional attribute templates. On rejection,
give the first enabled control that needs correction `bb-first-invalid`.
Use `bb-invalid` for any other invalid controls. Each takes the ID of
the visible error, followed by any hint IDs separated by spaces.

```html
<label for="reason">{{.Label}}</label>
<textarea id="reason" name="reason"{{if .Error}}{{template "bb-first-invalid" "reason-error reason-hint"}}{{else}} aria-describedby="reason-hint"{{end}}>{{.Value}}</textarea>
<p id="reason-hint" class="bb-hint">{{.Hint}}</p>
{{if .Error}}<p id="reason-error" class="bb-error">{{.Error}}</p>{{end}}
```

Use unique IDs per field. On a full response the first template supplies
autofocus. For an HTMX response, check where the person is working before
the swap. If another editor now has focus, omit autofocus from the
incoming fragment and leave focus in the active editor. Otherwise
check focus inside the updated form after the swap. Focus the first
enabled invalid control there if needed.

When the value becomes valid, remove the error and its ID, `aria-invalid` and `autofocus`. Keep the hint. Test this with two
errors so correcting one cannot hide the other.

### Check where the next keystroke goes

Delay a rejection while you select text in a second editor. Let the
reply arrive and type one letter. Only the selection in the second
editor should change. Check both drafts.

For a long note, select a word before submitting. After rejection,
change the window width and tab back into the unchanged note. If the
app restores the selection, check that you can see the end you moved.
A saved scroll offset can point to a different line after the text wraps.
Repeat with a backward selection. Click somewhere else in the note
and check that typing starts at the new position.

### Keep the save action available

Supply SubmitLabel and Unconfirmed. The `bb-save-actions` group places
the alert after the button so the action stays put when the message
appears. If Unconfirmed is empty the template omits the alert. The app
handles lost replies and retries. On confirmed success set Saved and
provide Confirmation. To let the person check the result, define
`bb-saved-values` in the app. The block receives the saved Detail
after the confirmation. Use the values read back from storage.

```html
{{define "bb-saved-values"}}<p>{{.Caption}}</p>{{end}}
```

The block is empty by default. If the person is still working in this editor, focus the
`bb-editor-saved` status when it replaces the form. Keep a way back
available at every width. The field leaves 12px between
label and control, including space for the focus ring, and 24px before
the next action.

A form control named `id` can mask `form.id`. Use `form.matches()` to
identify the form in the app’s HTMX handlers.

Try the longest translated error at double text on a narrow phone.
If reserving it leaves a large empty gap before the buttons, try the
message after the actions. Keep it beside the field if moving it puts
the explanation out of sight. Focus the invalid field and include the
message in its `aria-describedby` alongside the hint. Check that a
keyboard user can find the error, correct it and submit again. Keep
short field errors beside the field where possible.

When an error appears above the actions, reserve its space while the
person corrects the field. Remove the error from the field’s description.
Keep the action in place as the reply arrives. Put the retry message
below the actions. For two decisions, use a [button pair](CONTROLS.md#two-decisions-with-a-retry) and
disable the alternative until the outcome is known. Leave room for the
retry label. [Measure both buttons](../cmd/showcase/README.md#catch-movement-between-clicks) with
`stationary` from correction through the missing reply.
