# Give a collection its own design

Alder House is a fictional print gallery. A curator needs to distinguish
two works called Willow, inspect one at full size and decide whether to
display it. The picture is evidence for that decision. The thumbnail,
room and artist help a curator avoid changing the wrong record.

## Try the desk

From a Label checkout with Go, Python 3 and a sibling Gas checkout, run

```sh
python3 -B examples/collection/testdata/gallery.py ../gas
```

Open the printed address. Enlarge the print. Press Escape and compare
the two Willows. Defer the work in the east wing, first without a reason.
Correct the missing note, save, edit and cancel. Check the review sheet.
Repeat on a phone. With scripts off, use the search button and follow
the ordinary image and sheet links. The local server
forgets all decisions when it stops. It only serves fictional data.

Compare the [plain records example](../records/README.md) with
`--pack atlas`. Both use the same search and save routes, versioned drafts,
validation and [two calls for the fields](../records/fields.html).
The gallery adds a project design and its own art.

## Design one real task first

1. Choose what the person must inspect. Here a print needs the full width
   beside a narrow list. Fit the whole image inside a mount on short screens.
   Keep the choices and save action close to the caption.
2. Decide what stays still. Reserve one column for the queue even when no
   work is open. Keep the return link below the list on a desktop. A
   phone uses one view at a time, with the return link above the work.
   Reserve space for images before the first download.
3. Give the record a recognisable shape. Atlas supplies the type and
   colours. A small arch, the show name, a serif title and a line between
   prints carry the same identity through search, detail and the review sheet.
4. Supply real destinations. The large image and sheet are ordinary links.
   With Alpine CSP each opens its own native dialog. Escape returns to
   that link. The sheet includes all four works even during a search.
5. Give the next author the finished page, field objects and task.
   Let them choose the [controls](../records/controls.html) in reading order.
   Give them the browser check as well. Keep the design files separate
   from the field list.

For a repair assessment the evidence might be a photograph and serial
number. For a reading it might be a scale, time and unit. Start with a
plain form when seeing those facts together would add little.

## Use the project in an app

Follow the [host instructions](../records/host.md). Keep the app's
permissions, routes, form protections, data and words. The example assumes
one choice and a note with one current record. Its sheet suits a small
collection that the reader can see in full.

- Parse the shared files, `page.html`, `controls.html`, then
  [collection.html](collection.html) and finally `fields.html`. In Gas,
  name the project file `_zzcollection.html` to load it after the base.
  Keep field names separate from the project definitions.
- Use the Atlas pack and its fonts. After common, controls and finder,
  load [symbols](../../ui/SYMBOLS.md) and [collection.css](collection.css)
  in place of the ordinary records stylesheet. Serve the symbol sheet
  locally. Set the page icon and stylesheet links in the host layout.
- Keep the records script. Load [collection.js](collection.js) alongside
  it, after HTMX and before Alpine CSP. The application has one owner
  for every decision. A dialog only changes how someone inspects it.
- Supply the page and row data shown in [the test host](testdata/gallery.py).
  Give each record a thumbnail, an accessible description, the large
  image and the facts needed to distinguish it. Supply the decision and
  its tone from storage. Supply Next only when there is another undecided
  item in the current results. Keep the full sheet and filtered rows
  distinct. Serve `page` for a full request. For HTMX render
  `collection-response` from the same model. It returns `bb-records` and
  updates the tally and sheet contents out of band. The bar, opener and
  dialog stay in place during a search. The [bar is optional](../records/host.md#decide-what-stays-in-view).

## Check the handover

Use the [browser setup](../../cmd/showcase/README.md), then run

```sh
python3 -B examples/collection/testdata/check.py ../gas --browser chromium
python3 -B examples/collection/testdata/check.py ../gas --browser webkit
```

Add `--screens /tmp/collection` to inspect the results. The checks include
a short laptop screen, touch emulation, doubled text, ordinary links and
forms, focus on return from each dialog, and the stored decision after
cancelling an edit. Use the [task review](../../design-docs/task-review.md)
to assess the actual screen.

The [four print studies](testdata/art) were generated with OpenAI's
image generator for this example. The curving willow, blue leaves, red
jug and green orchard make different silhouettes at thumbnail size.
The titles, artists, dates, dimensions and records are fictional.
Keep the 240 × 160 thumbnails in the list. Only the chosen work needs a
1200 × 800 image. The app and site packs contain none of this artwork.
