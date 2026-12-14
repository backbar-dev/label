# Shared UI elements

`common.css` is the first, deliberately small shared layer. It supplies a spacing
scale, radius aliases, scoped box sizing, keyboard focus, reduced motion, secondary
buttons and navigation tabs. It does not style a whole page or provide form logic.
[Design principles and review](../design-docs/design-principles.md) explains how to
use and review it; [the structure decision](../design-docs/label-structure.md)
explains its boundary with packs and patterns.

Load the app's semantic brand tokens, its own base CSS, then `common.css`.
Use `class="bb-ui"` on the body for these elements alone. The engineering pattern
uses `class="bb-engineering"` instead and loads `engineering.css` after this file.
Use one root per page. Both files are copied unchanged from the same Label pin;
no runtime import, script, remote font or framework is needed.

## Tokens and scope

Shared elements consume `--brand-surface`, `--brand-ink`, `--brand-muted`,
`--brand-rule` and `--brand-primary-tint`. Focus uses `--brand-focus`, falling back
to `--brand-highlight` for older consumers; check the resulting contrast. Radius
aliases use `--brand-radius-l` and `--brand-radius-m`, with 12px and 6px fallbacks.
The app supplies its font and page colours. A pack-only consumer may need its
existing adapter to expose these app semantic tokens; merely loading a pack does
not prove support for the complete interface.

The layer defines `--bb-space-1` through `--bb-space-6` as .25, .5, .75, 1, 1.5
and 2rem. All selectors are scoped to the opt-in root. Reduced motion suppresses
animation, transitions and smooth scrolling inside that root.

## Secondary button or action link

```html
<button class="bb-button" type="button">Clear filters</button>
<a class="bb-button" href="/records/">View records</a>
```

The app owns the action and destination. Use a real button for an action and an
anchor for navigation. A decorative SVG is hidden from assistive technology.
Primary, destructive and disabled buttons, form fields, notices and tokens are in
[`controls.css`](CONTROLS.md). Busy styles are not part of the shared layer.
Labels wrap within the available width, including with enlarged text. The default minimum height is 40px and becomes 44px at widths up to 800px.

## Navigation tabs

```html
<nav aria-label="Time window">
  <ul class="bb-tabs">
    <li><a href="?window=1h">Last hour</a></li>
    <li><a href="?window=24h" aria-current="page">Last day</a></li>
    <li><a href="?window=7d">Last week</a></li>
  </ul>
</nav>
```

These are page links, not an ARIA `tablist`. The app marks exactly one current
link when a view is selected. The list wraps; a 2px underline marks the current
link and uses Highlight in forced colours. Links are at least 44px high. The
component resets list spacing and link margins so a consumer's old tabs cannot
clip that marker. It requires no JavaScript or app-specific `.tabs` class.

## Stacked lists and tables

A table inside `bb-list-wrap` or `bb-table-wrap` never scrolls sideways. When the
wrapper is narrower than 800px, `common.css` turns each row into a block. The
first cell is the heading, and every other cell is a line with its column name on
the left, taken from the cell's `data-label`, and its value on the right. Every
cell after the first must carry `data-label`. The header row is hidden from the
eye and stays available to assistive technology. [`finder.css`](FINDER.md) and
[`engineering.css`](README.md) supply the table's own appearance. Where the
browser has no container queries, the same rules apply at a screen width of 800px
or less.

## Check an adoption

Render the elements with semantic tokens and this file alone before combining
with app styles. Check keyboard focus, current state and wrapping. Then check the
real consumer for cascade conflicts, enlarged text and reduced preferences. Keep
existing app state tests and verify that the served assets exactly match Label.
The source does not certify every pack, browser or assistive-technology pairing.

## Controls, instruments and the finder

[`controls.css`](CONTROLS.md) adds actions, fields, notices and tokens.
[`finder.css`](FINDER.md) adds one pattern for long lists.
[`symbols.css`](SYMBOLS.md) sizes the shared symbol sheet and draws the lettered
app tile.

[`instruments.css`](INSTRUMENTS.md) adds five small shapes that show state
beside a word: reach, proof, path, share and time. Load it after `common.css`.

## Keep the header steady

Use the same header for every page and role. Keep the page title in the main
column. A visitor sees the same logo in the same place when an account appears.
Omit the account block when signed out. A long address shortens on screen, so
give the reader the full address on the account page.

```html
<header class="bb-app-bar">
  <a href="/"><img src="/logo.svg" alt=""><span>Equipment Log</span></a>
  <div class="bb-account"><span>Jo Ellis</span><small>Administrator</small></div>
</header>
<div class="bb-workspace">
  <nav aria-label="Sections">
    <a href="/equipment" aria-current="page">Equipment</a>
    <a href="/loans">Loans</a>
  </nav>
  <main><h1>Equipment</h1></main>
</div>
```

The header reserves four rem. Set `--bb-bar-size` once for a taller design.
The navigation scrolls with the page, even on a short laptop screen.
Below 44 rem the links wrap above the content. Keep this list short.
Load the pack's colours and put `bb-ui` on the body as above.

The app bar uses version 2 pack colours. Keep the same font weight on
selected and unselected links. A change in weight can move adjacent links
when the navigation wraps into a row. Use the underline and surface colour
to mark the current page.

To run the browser check locally, set `CHROME` to the Chrome executable
and run `make check`. The Linux x64 job uses the installed browser.
The check moves the selection in both the app navigation and the showcase
view picker. It compares each link's position, size and padding at eight
widths in both colour modes. A separate check compares the header with
and without the account details.
