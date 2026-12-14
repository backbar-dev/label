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

## Rendered layout checks

Run `CHROME=/path/to/chrome go test -count=1 ./cmd/showcase` from the
repository root. The Linux x64 job runs this test with its installed
Chrome. The test fetches the viewer's HTML and loads its stylesheets and
fonts in a browser. Six designs, two views, two colour modes and four
widths give 96 layouts. The controls and finder page adds 56 checks for
spacing, sizing, contrast and sideways scrolling across the same six designs plus Backbar.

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
