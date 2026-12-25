# Prepare a records page

Use a single Label version for the pack, partials and example.
The app supplies the routes, words, access checks, validation and writes.
The server returns HTML. The [test host](testdata/fixture.py) illustrates
the data with fictional exhibits and disposable writes.

## Prepare one edit

Give a new author the task, the approved labels, the field order and
a single file to edit. From the Label checkout with Go and Python 3,
try the exhibit example in a new directory.

```sh
python3 -B examples/records/testdata/prepare.py ../exhibit-form
sh ../exhibit-form/check.sh
```

The result should list `decision radio` and `note textarea`. Inspect
`data.json` for the page model and `rendered.html` for the rendered markup.
The folder needs no server or browser for this check. Keep it local.
It includes a test renderer built for this computer.

For a new task, use `--data sample.json` with a fresh folder. Supply
a fictional open editor in the [page format](#supply-the-data) below.
Keep real records and tokens out of the sample. With `--data` the new
`fields.html` starts with a comment per field. Even when two tasks use
the same controls, each needs the keys from its own app. A key such as
`handling-notes` gets an `(index . "handling-notes")` expression.

If the job specifies a reading order, supply it once. For example, a
loan form asks how a print should travel before it asks about handling.

```sh
python3 -B examples/records/testdata/prepare.py ../loans --data sample.json --order Route Handling
```

Use every field key once. The starter puts the comments in that order.
The local check compares the rendered controls with `order.json`. The app
needs no extra file. Omit `--order` if the author should choose the order.

Copy in any extra project template. Give the author the
[one-file instructions](README.md#add-a-form-to-a-prepared-page) and
the extra template name for `sh check.sh`. The check will report
missing fields until the author replaces the comments with controls.

The check compares the rendered record ID, editable field names, choices
and initial selections with the sample. It assumes the six standard
controls. The author still needs to decide whether a list of options
belongs in a dropdown or on the page. Check the result in the app for
layout, keyboard operation, validation and writes.

## Wire up a Go page

Parse the shared files first. Separate files let the app replace the
empty parts of the layout without defining a template twice in one file.

```go
parts := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
template.Must(parts.ParseFiles("page.html", "controls.html", "fields.html"))
```

Use `html/template` and import `github.com/backbar-dev/label` as `brands`.
The [test renderer](testdata/render.go) does this. Serve the chosen
pack and its fonts with their relative paths intact. [page.html](page.html)
shows the standalone layout, local files and script order. It opts the
example app into a version 2 pack with dark colours.

Render `page` for an ordinary request. For `HX-Request: true`, render
`bb-records` with the same data. Preserve any existing `Vary` fields and
include `HX-Request` on both responses. On rejection return 422 with the
entered fields and the first error marked. Return 200 with the new rows
and confirmed values after success. Keep a real GET route for every link
and a native POST for each write. The enhanced page keeps the location
unchanged. Use a normal link outside this workspace for a new destination.

## Decide what stays in view

Start by opening a record on a small phone and on a short laptop screen.
Look for the facts, the primary action and the return link before clicking
anything. A browser test can scroll a hidden target into view when it
clicks. Use [check_clear](testdata/viewport.py) to look first.

The example puts short comparisons side by side and gives longer facts
their own lines. A wide screen can start the detail beside the search
field. A tall screen can leave room for a broader introduction. Keep the
list in the same place as records open. Let longer forms grow down the page.

The ordinary page scrolls as one document. Pin a short bar when a person
needs something in it during the task. For example, the [gallery](../collection)
keeps a review sheet within reach and the [studio](../readings) identifies
the session. An organisation name alone can scroll offscreen.

For a standalone page, put this in the project template after `page.html`.

```html
{{define "record-header-options"}}data-pin-if-room{{end}}
```

With Alpine, the bar stays at the top if it fits in one sixth of the visible
height and the window has at least 560 CSS pixels of height. These are
example choices. A wrapped title or an onscreen keyboard can change the
space available. The script measures the bar, gives focus targets that
much clearance and leaves ordinary clicks alone. Without scripts it
scrolls with the page. When a host already provides navigation, let the
host own its position and clearance.

Give the workspace the width left beside any navigation. It uses a
container query, so a parent that shrinks to the width of its content
can collapse to almost nothing. For example, a grid can give the list
and editor a shared `minmax(0, 1fr)` track next to the menu.

If a bar covers part of the window, set `scroll-padding` on `html` for
the space it takes up. Account for the bottom of the screen as well
as the top. The example uses that space when revealing a result. Leave
it at the browser default when the whole screen is available.

Scroll far enough to reveal any shortcut back to the top. Try the last
button in the bottom navigation. If the shortcut covers it, reserve a
place for the shortcut in the header instead. Keep that space while
the shortcut is hidden so the title stays still. Use `visibility: hidden`
to keep a hidden button out of the tab order.

## Use the existing Gas layout

1. Pin Label in the app and [copy the chosen pack](../../README.md).
   Read the example files from that checkout. Copy `ui/_record*.html` to
   `internal/web/templates/` under their own names. Copy `controls.html`,
   `fields.html` and `page.html` there as `_zcontrols.html`, `_zfields.html`
   and `_zpage.html`. Gas loads underscore files into every page in name
   order. These definitions must follow the shared blocks.
2. In `records.html` define
   `{{define "content"}}{{template "record-workspace" .Data}}{{end}}`.
   In `_records-response.html` define
   `{{define "results"}}{{template "bb-records" .Data}}{{end}}`.
   Pass the same model to the full page and the `results` partial.
   Leave Organisation empty when the app masthead already identifies it.
3. On this page load the Label styles in order after the pack and app
   styles. Use `ui/common.css`, `ui/controls.css`, `ui/finder.css`, then
   [records.css](records.css). Copy [records.js](records.js) into the app
   and load it with `defer` between Gas's HTMX and Alpine CSP scripts.
   Use Gas's asset helper for these files. Keep the existing layout,
   script policy, dark mode settings and form protections.
4. Open the signed-in layout with the actual pack. With the sidebar
   visible, check that the list keeps its width when the editor opens.
   On a short phone, reject an edit, correct it, save and return.
   Before each next click, check the field and error, confirmation and
   original row against both bars. Repeat with scripts off.

The example enhances one workspace. HTMX replaces the results and
detail. Alpine keeps drafts in memory for the life of the page, keyed
by record and version. Searching or using the return link keeps them.
Cancel drops the current draft. A changed version shows the old input
beside the current fields. After a missing acknowledgement, check the
stored record before another save. The app owns any retry guarantee.
Without scripts, use the submit button and ordinary links. Leaving an
unsaved native form can lose the draft.

## Supply the data

The following keys match the [example](testdata/fixture.py). Maps may
omit optional entries. With Go structs, supply zero values for optional
fields that a template reads.

| Where | What to supply |
|---|---|
| Page | Language, Pack, Title, ResultLabel, Empty and ReadError. Optional Organisation, Mark, Purpose, Illustration and Create. |
| Finder | URL for a GET, SearchLabel, Query, SubmitLabel and optional FilterLabel and Filters. Each filter has Label, Value and Selected. Select one. Use the names `q` and `filter` for these parameters. |
| Rows | Title, URL and a distinguishing Summary or Marker. Put the stored outcome in Meta. Use Current only for the open record. Include the active query and filter in links. |
| Overview | Optional Title, Text, Image and Values shown before selection. Use a tally or context that helps choose. |
| Detail | Omit for the list alone. Otherwise supply ID, Version, Title, Marker, Summary and Meta. Use stable IDs and change Version when the saved record changes. Give a new draft its own ID. |
| Detail.Evidence | Optional read-only Label and Value pairs for this record. Include units and the observation time where they matter. Keep them separate from form controls and from the values being edited. |
| Edit | On Detail set Action to the POST route, Hidden to Name and Value pairs, Fields to the named field objects, and supply SubmitLabel, Cancel, Unconfirmed and Changed. Hidden includes the submitted key and the app's required form data. |
| Field | Name, Label and Value, plus optional Hint, Error and First. Set First on the first invalid field only. Use distinct names. Values are strings, with dates as YYYY-MM-DD. Choices and selects take Options of Value and Label. Use Value for an intentional default. Supply an empty option with a label for a dropdown prompt. A missing or unmatched selection otherwise leaves the dropdown blank. Check required answers and current options on the server. |
| Read | Set Detail.Saved and return Values from storage. Use Confirmation once on success. Include Edit and Remove only if available. Values is a list of Label and Value pairs. |
| Remove | The Remove link opens a confirmation with Removing true, Saved false, Warning, Values, SubmitLabel and Cancel. Only the final POST removes a record. |
| Return | Supply BackLabel and BackURL on the page. On return mark the originating row with ReturnFocus. When it disappears choose a surviving neighbour or set Finder.ReturnSearch. |

Create, Edit, Remove and Cancel each take a Label and a URL. Keep controls
and fields out of the response when the action is unavailable. Validate
each request against current server state.

## Use a list in Block

Keep the site light. On a static index use the same pack and copy
`ui/_record-rows.html` to `layouts/_partials/`. Load the three shared
styles above with the site's asset pipeline. In the section template,
pass the published pages in the order the section already uses.

```html
{{ $rows := slice }}
{{ range $i, $p := .Pages.ByWeight }}
  {{ $row := dict "Title" $p.LinkTitle "URL" $p.RelPermalink "Marker" (printf "%02d" (add $i 1)) "Summary" $p.Description }}
  {{ $rows = $rows | append $row }}
{{ end }}
<div class="bb-ui" data-pack="{{ hugo.Data.site.brand }}">
  {{ partial "_record-rows.html" (dict "Rows" $rows "Empty" .Params.empty) }}
</div>
```

Use the site's existing return links. Leave out the editor and scripts.
Check the first click after a navigation. A cross-document transition
can intercept it. When that happens, turn the transition off on both
pages. For example, with scripts off or reduced motion, load this last
on both pages.

```css
@media (scripting: none), (prefers-reduced-motion: reduce) {
  @view-transition { navigation: none; }
}
```
