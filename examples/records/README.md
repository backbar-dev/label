# Build a records screen

Use this when someone needs to find a particular record, act on it and
return to the same place. For a single setting, use a [plain field and
a button](../../ui/CONTROLS.md#fields).

## Try it

From a Label checkout with Go, Python 3 and a sibling Gas checkout, run

```sh
python3 -B examples/records/testdata/fixture.py ../gas --pack chartroom
```

Open the local address it prints. Search for Willow. Defer the exhibit in
the east wing where the frame is wider than the wall space. Try saving
without a reason, then correct it. Return to the list and check both Willows. Revise the decision. Stop with Ctrl+C.
The example keeps fictional records in memory. Never use this test server
for real work.

Try `sailcloth` for a welcoming illustrated list, `helm` for aligned readings,
`harbour-glass` for comparing alternatives, `drydock` for numbered work or
`atlas` for a reading column. Chartroom keeps the decision beside the queue.
Choose the [language](../../design-docs/design-languages.md) that suits the job.

## Put the comparison beside the decision

Before opening an editor, ask what someone would have to look up on
another page. In this example it is the width of the frame and the
space on the chosen wall. The app supplies them once on the record.

```json
{
  "Evidence": [
    {"Label": "Frame width", "Value": "63 cm"},
    {"Label": "Wall space", "Value": "60 cm"}
  ]
}
```

Set `Detail.Evidence` to those facts. They stay with the decision through
a rejected edit and a save. For room bookings, give the party size and
the room capacity. For an inspection, give the last reading and its date.
When a change to the form affects the comparison, follow
[the steps for a live result](../../design-docs/record-flows.md#when-several-inputs-share-one-result).
Omit the comparison when nothing needs checking. Use the overview for
help choosing a record, the detail for help acting on it.

## Add a form to a prepared page

Use a [prepared folder](host.md#prepare-one-edit) if the app has one.
It contains the page layout and fictional data in `data.json`.

1. Read the job. Match each label to its key under `Detail.Fields`.
   For example, if the key is `Route` and its `Name` is `way`, pass `.Route`.
   The control uses `way` when posting the form.
2. Edit [fields.html](fields.html) alone. Keep one definition of
   `record-fields`. Replace the field comments with one template call per
   field. Follow the task order in `order.json` when supplied. Otherwise
   use the job to decide what comes first. Keep the field expression.
   For example, `{{/* .Route */}}` becomes `{{template "record-choice" .Route}}`
   to show both routes together.
   Each call gets the field object, including its label, current value,
   hint, options and any error.
3. Check how people choose. For two or three visible alternatives, use
   `record-choice`. Each option has its own label. For a longer list in a
   dropdown use `record-select`. A choice the app left blank must stay
   blank until the person selects it.
4. In a prepared folder, run `sh check.sh`. Compare the printed control
   types and order with the job. Use the extra template name if the
   project supplies one, for example `sh check.sh readings.html`.
5. Run the app. Test the second of two records with the same title.
   Interrupt the edit, correct a rejected entry and check the saved
   values in the detail and the outcome in the list.

For example, show both rooms together, then a date and a number of places.
For fields named `Room`, `Day` and `People`, use

```html
{{define "record-fields"}}
  {{template "record-choice" .Room}}
  {{template "record-date" .Day}}
  {{template "record-number" .People}}
{{end}}
```

| Use | For |
|---|---|
| `record-text` | A short line |
| `record-notes` | A longer answer |
| `record-number` | A quantity. The server checks its units and limits. |
| `record-date` | A calendar date |
| `record-choice` | Radio buttons for comparing options at a glance |
| `record-select` | A dropdown for a longer list |

The page already supplies the form, save, cancel, error messages, focus,
drafts, saved values and return. Keep those in the page. If a field is
missing from the app, change the host data before using it here.

## Set up the first page

Follow [the host instructions](host.md) once. Use the app's existing
templates and local scripts. A static site can just take the
[linked rows](host.md#use-a-list-in-block).

A designer can [make a language](../../design-docs/design-creation.md)
and [a family of illustrations](../../design-docs/illustration-creation.md)
before handing over the fields. Choose the layout around the decision
first. See the [gallery invitation](testdata/art/collection.svg) and
[queue marker](testdata/art/catalogue.svg) for two treatments of the same
collection. Keep the task legible with the art covered.

Compare the [Atlas print gallery](../collection/README.md) with the
[Helm sound check](../readings/README.md). One needs a large image, the
other a history with exact values. Both keep this form and return path.

For a conversation, [keep incoming replies separate from the draft](../replies/README.md).
That example reuses this page and replaces the fields file.

## Check the result

From the Label root, use the [showcase browser setup](../../cmd/showcase/README.md)
and the Gas checkout above. Run all four examples in Chromium and WebKit
with `make check-examples`. Set `GAS` to the path of the Gas checkout if it
is elsewhere. For one browser, use `make check-examples BROWSERS=chromium`.

To check just the records page, run

```sh
go test ./...
python3 -B examples/records/testdata/check.py ../gas --browser chromium
python3 -B examples/records/testdata/edges.py ../gas --browser chromium
```

Repeat with `--browser webkit`. Add `--screens /tmp/label-review` to save
the views. The first script runs the example across all six languages,
including touch emulation and ordinary forms without scripts. Use
`--pack atlas` to try one. The second checks late reads, input composition,
long labels and doubled root text size in dark mode. Use the same
[task review](../../design-docs/task-review.md) on the actual app.
