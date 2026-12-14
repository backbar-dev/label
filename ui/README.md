# Engineering interfaces

`engineering.css` is an opt-in stylesheet for apps that present measurements,
records and evidence. Label owns its appearance. The app owns the data, labels,
navigation destinations and the meaning of each state.

Add `bb-engineering` to the page's body. After the app's base styles, load
`common.css` and then `engineering.css`, both from the same Label release.
The [common layer](COMMON.md) owns spacing, focus, buttons and navigation tabs. It uses the existing app `--brand-*` tokens, including the
semantic success, warning and danger colours, and does not load fonts or scripts.
The stylesheet changes an app only when it opts in. Helm is the
operator pack in this design candidate; this stylesheet can also use an app's existing palette.

Go consumers read `ui/common.css` and `ui/engineering.css` from `brands.Files()` at generation
time, save exact copies among their versioned assets, and serve them from their
own origin. Pin the Label module release and include both copied files in the
generated-file check. A consumer never edits the copy.

| Structure | Classes | Meaning belongs to the app |
|---|---|---|
| Navigation | `bb-rail`, `bb-brand`, `bb-nav`, `bb-nav-label` | Use a labelled `nav` and `aria-current="page"` on the active link. |
| Page | `bb-topbar`, `bb-breadcrumb`, `bb-page`, `bb-page-head` | Include one heading and a skip link to `main`. |
| Metrics | `bb-metrics`, `bb-stat`, `bb-value`, `bb-unit` | Use a `dl`; put units beside values and distinguish missing values with `bb-stat--missing`. |
| Evidence | `bb-panel`, `bb-section-head`, `bb-panel-note` | Group related measurements without inferring an overall status. |
| Records | `bb-table-wrap`, `bb-table` | Use real tables with row/column headers, `num` for aligned figures and `data-label` on every cell after the first, which names the column when the row stacks. |
| Provenance | `bb-meta`, `bb-provenance`, `bb-details` | Use a `dl` for metadata and `details` for supporting explanation. |
| Links | `bb-button`, `bb-links` | Use real links or buttons, with destinations and actions supplied by the app. |

Spacing uses a shared 4/8/12/16/24/32 pixel scale at the default root size.
Page gutters adapt to viewport width; panels use 24 pixels on desktop and
16–20 pixels on small screens. Content is centred within the space beside the
navigation and capped at 1440 pixels. Use `bb-panel-head` for a panel title and
state, `bb-counts` for result summaries, and `bb-chart-grid`, `bb-chart` and
`bb-chart-title` for aligned chart panels. `bb-tabs` styles a time-window list.
These classes change layout only; status colours and values remain the app's.

The app must keep stale-data warnings, missing measurements and failed checks
visible. Explanatory text may fold into details; a failure or its qualification
must not depend on opening them. Colour always accompanies a label or symbol.
Do not draw a trend or gauge unless actual observations support it.

Navigation links wrap onto further lines on narrow screens and work without
JavaScript. Keyboard focus remains visible. A table wider than its wrapper stacks
its rows, each cell showing its `data-label`, and nothing scrolls sideways. Navigation links, buttons and disclosure targets are at least
44 pixels on narrow screens. Reduced
motion disables animation; forced colours retain the current navigation marker.

`bb-topbar--glass` adds an optional, lightly translucent navigation treatment
on wide screens that support it and allow transparency. Its fallback is opaque.
Data panels are always opaque. This is a CSS treatment, not Apple's native
Liquid Glass renderer, and does not claim its optical or adaptive behaviour.

Shared principles and the whitespace review live in
[Design principles and review](../design-docs/design-principles.md). The current
pack-support limits and next showcase trial live in
[the structure decision](../design-docs/label-structure.md).

## Design references

Material's layout principles inform the clear division between navigation and
content. Apple's materials guidance informs the separate navigation layer and
opaque content. Grafana's dashboard guidance informs the ordered measurements,
explicit units, consistent tables and links to supporting evidence.

- [Material layout](https://m3.material.io/foundations/layout/understanding-layout/overview)
- [Apple materials](https://developer.apple.com/design/human-interface-guidelines/materials)
- [Grafana dashboard practices](https://grafana.com/docs/grafana/latest/visualizations/dashboards/build-dashboards/best-practices/)

## Experimental language compositions

`languages.css` holds the six compositions exercised by the local
[showcase](../cmd/showcase/README.md). Each has overview and detail screens and
follows a [design-language brief](../design-docs/design-languages.md). These
compositions remain design candidates, not a supported replacement for an app's
semantic markup or a released runtime style-selection API. They share
`common.css` but do not require `engineering.css`.

## Helm operator panels

For a compact dashboard, load the optional `helm.css` after the shared styles.
Use `bb-helm-heading` on a heading with a familiar outline icon from the app
and a visible name. Use `aria-hidden="true"` on the icon. A shield names a
topic and cannot certify a result. Use the existing Share instrument for counts
of items meeting a condition and state that condition in words.

Use `bb-helm-fact` for a name, value and optional source or timestamp. Use a
native progress bar only for a measured fraction with a known denominator.
Always print the quantity and unit. Omit the bar when the denominator is
unknown. A high fraction conveys quantity alone.

```html
<div class="bb-helm-fact">
  <span>Memory available</span><strong>768 MiB</strong>
  <small>Of 1,536 MiB total</small>
</div>
<progress class="bb-helm-capacity" aria-hidden="true" value="768" max="1536"></progress>
```
