# Add a note without leaving the list

A stage manager adds a note to cue 17 during rehearsal. The cue stays
in view. Close the form and choose **Resume draft** to carry on writing.
Closing an untouched form lets the next visit fetch fresh defaults.

## Use this in an app

1. Start with a link to a page containing a short form. Give the form
   an ID and use an ordinary POST. The app checks access, validates the
   submission, saves the note and shows the result.
2. Copy [task.html](task.html), [task.css](task.css) and [task.js](task.js)
   into the app. Load the brand, common, controls and Finder styles before
   the task styles. Load the app’s pinned HTMX, `task.js` and Alpine CSP in
   that order. See the [cue sheet](testdata/sheet.html).
3. Render `{{template "short-task" .Task}}` beside the relevant item.
   Keep the opener and dialog outside any part of the page that a refresh
   replaces. Give each task its own `ID`, `FormID` and same-site `URL`.
   Use IDs that work as CSS selectors. The [sample data](testdata/sheet.py)
   supplies the labels.

HTMX reads the form by ID. The same URL can return just the form for
`HX-Request: true` with `Vary: HX-Request`. A failed read offers the full
page. With scripts off, the link opens that page directly.

Alpine keeps the edited form and its hidden fields in this document.
Leaving the page ends the draft. Use a full page with saved progress for
longer tasks. Keep validation messages and submitted values together on
the ordinary page if a save needs a correction.

## Try the example

From the Label checkout, run the browser check with Go, Python Playwright
and a local Gas checkout. The sample keeps notes in memory.

```sh
python3 -B examples/short-task/testdata/check.py ../gas --browser chromium
```

The check uses Atlas with a keyboard and Chartroom on a narrow screen.
It also saves with scripts off. Pass `--screens /tmp/cues` to see the forms.
