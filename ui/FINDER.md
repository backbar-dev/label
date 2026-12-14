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
  <div class="bb-list-wrap" role="region" aria-labelledby="cap" tabindex="0">
    <table class="bb-list">
      <caption id="cap">People, with those needing attention first</caption>
      <thead><tr><th scope="col">Person</th><th scope="col">Reach</th></tr></thead>
      <tbody>
        <tr data-attention>
          <th scope="row"><a href="/people/amira">Amira Haddad</a>
            <span class="bb-list-sub">amira.haddad@example.com</span>
            <span class="bb-list-flag">Invitation expired</span></th>
          <td class="bb-list-fact"><span class="bb-ins">...</span></td>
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
instrument the class `bb-list-fact`, which keeps it on one line. A `bb-list-sub`
line beneath the main cell's name holds the second detail, such as an address.

## Classes

| Class | Holds |
|---|---|
| `bb-finder` | The whole pattern. |
| `bb-finder-search` | The search form. It holds a `bb-field` from [`controls.css`](CONTROLS.md) and a button. |
| `bb-facets`, `bb-facet` | The list of filters, and one filter. |
| `bb-facet-label`, `bb-facet-count` | A filter's label and its true count. |
| `bb-list-count` | The count line. |
| `bb-list-wrap`, `bb-list` | The scrolling region and the table. |
| `bb-list-fact`, `bb-list-sub`, `bb-list-flag`, `bb-missing` | A one-line cell, a second detail, the reason a row needs attention, and a fact that is missing. |
| `bb-pager` | The previous and next page links. |

## Why not `bb-table`

`bb-table` and `bb-table-wrap` live in `engineering.css`, which styles only
`bb-engineering`. The finder must also work under `bb-ui`, so `bb-list` and
`bb-list-wrap` carry their own table rules, with the same markup conventions: a
real table, `th scope`, and a `num` class for aligned figures.

## Small screens

The table scrolls inside `bb-list-wrap`, which is a keyboard-focusable region,
and the rest of the page reflows. At about 400px the facets take a full row each
and nothing is clipped. Targets are at least 44px at widths up to 800px.
Forced colours keep the chosen filter's thick edge and the attention bar.
