# Progress checklist

Use the checklist for an ordered set of steps with one work area. Label lays
out the work and progress panels. The app owns step order, status, permissions,
links, forms and recovery.

Use the app’s `bb-ui` or `bb-engineering` root. Load `ui/common.css`, then
`ui/checklist.css`, from the same Label release after the app’s styles. Add
`ui/controls.css` after `common.css` if the work area uses Label controls.

Copy `ui/_checklist.html` from that release and parse it with `html/template`
before the app’s work block. In Gas, put both files in `internal/web/templates/`
and name the app’s file `_zchecklist.html` so Gas parses it later.

```gotemplate
{{define "checklist-response"}}{{template "bb-checklist" .Data.Checklist}}{{end}}
{{define "bb-checklist-work"}}{{template "checklist-controls" .Work}}{{end}}
```

Call `checklist-response` from the page’s `content` with the same view passed
to `s.renderPartial`. Define `checklist-controls` in the app.

- Give each checklist a stable, unique `ID` and supply `Heading` and
  `ProgressHeading` strings. `Context` and `Progress` are optional strings.
- Supply `Rows` in display order with `Label` and `Status` strings. A row
  with an empty `URL` renders as text. Set the `Current` flag on the row
  whose step is shown in the work panel.
- `Work` holds the app’s fields for the work panel.

The [clubhouse example](../examples/checklist/close_test.go) reopens one
check and keeps the other check complete. Run the example with
`go test ./examples/checklist`.

Use ordinary links and forms with `method` and `action`. To enhance a POST
with HTMX, set `hx-post` to the same action and `hx-target` to the checklist’s
ID selector. Return `checklist-response` to HTMX. Redirect a successful plain
POST to the resulting page. Render refusals and recovery actions in both paths.

Use `hx-swap="outerHTML settle:0ms show:none focus-scroll:false"` for an
in-place update. Keep control sizing steady through the request and swap.
Let the controls wrap on narrow screens. Keep keyboard focus visible after
replacement. If a keyboard action removes the focused button, use the app’s
`htmx:afterSwap` handler to focus the next action with
`focus({preventScroll: true})`. If a field needs correction, focus that field.
Keep focus where the user moved it while waiting. Scroll only as far as needed
to reveal the new focus. Try success and refusal with scripts on and off.

## Layout

`bb-checklist` puts `bb-checklist-work` before `bb-checklist-progress` on
small screens. The work panel starts with `bb-checklist-context` if supplied.
The progress panel groups `bb-checklist-summary` and `bb-checklist-rows`.
Each `bb-checklist-row` pairs a `bb-checklist-label` with its
`bb-checklist-status`. Selection keeps the same space for the border.
