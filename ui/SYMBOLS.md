# Symbols and tiles

`symbols.svg` is one sheet of interface symbols, and `symbols.css` sizes them and draws the lettered app tile. A symbol names a kind of thing, such as a person, a network or a lock. An [instrument](INSTRUMENTS.md) shows an amount or a stage, and the five instruments stay five. A symbol and an instrument can sit side by side beside one word, and neither replaces the other. The owner approved the sheet on 14 December 2026, and Interlock is its first consumer.

Load `common.css` and then `symbols.css`, both copied unchanged from the same Label pin, inside a `bb-ui` or `bb-engineering` root. The sheet comes from the same pin. The stylesheet needs no script and no inline style, and it loads no other file.

## The symbols

Every id begins `bb-sym-` and names what the symbol stands for. The words in the right-hand column are the meaning each symbol carries in an administration tool.

| Id | Stands for |
|---|---|
| `bb-sym-organisation` | An organisation, drawn as an at sign because an email domain identifies it |
| `bb-sym-list` | A list that people belong to, with a bullet beside each line |
| `bb-sym-person` | One person |
| `bb-sym-people` | Several people, drawn as two |
| `bb-sym-guests` | Guests, drawn as a person standing in a doorway |
| `bb-sym-network` | A network, drawn as three joined nodes |
| `bb-sym-card` | A break-glass card |
| `bb-sym-team` | A team, drawn as three people |
| `bb-sym-app` | An app, drawn as a window |
| `bb-sym-sysadmin` | The person who administers the system, drawn as a shield |
| `bb-sym-add` | Add |
| `bb-sym-remove` | Remove |
| `bb-sym-edit` | Edit |
| `bb-sym-search` | Search |
| `bb-sym-menu` | A menu of the page's links, drawn as three equal lines |
| `bb-sym-close` | Close |
| `bb-sym-settings` | Settings |
| `bb-sym-sign-out` | Sign out |
| `bb-sym-back` | Back |
| `bb-sym-forward` | Forward |
| `bb-sym-external` | A link that leaves the page |
| `bb-sym-copy` | Copy |
| `bb-sym-download` | Download |
| `bb-sym-lock` | Locked |
| `bb-sym-unlock` | Unlocked |
| `bb-sym-clock` | Time, such as a time left or a time of day |
| `bb-sym-calendar` | A date |
| `bb-sym-alert` | A warning |
| `bb-sym-check` | Done or confirmed |
| `bb-sym-info` | Information |
| `bb-sym-blocked` | Refused or not allowed |
| `bb-sym-none` | Missing, drawn as an empty dashed circle |
| `bb-sym-passkey` | A passkey, drawn as a person holding a key |
| `bb-sym-email` | Email |
| `bb-sym-device` | A computer |
| `bb-sym-phone` | A phone |
| `bb-sym-key` | A key, such as a recovery key |
| `bb-sym-home` | The home page |
| `bb-sym-activity` | An activity log |
| `bb-sym-audit` | An audit record |
| `bb-sym-sessions` | The sessions signed in on devices |
| `bb-sym-apps` | All the apps, drawn as four squares |
| `bb-sym-person-add` | Give a person access |
| `bb-sym-send` | Send, such as an invitation |
| `bb-sym-feed` | A feed that another system supplies |

A dashed outline means missing, in the same way that a dashed edge marks a disabled control in [`controls.css`](CONTROLS.md). `bb-sym-none` is the only symbol drawn that way.

## How a page uses the sheet

There are two ways to refer to a symbol, and both use `<use>` with the symbol's id.

**Inline the sheet once in the page frame.** The page writes the contents of `symbols.svg` straight after the opening `body` tag and refers to a symbol as `#bb-sym-lock`. A Go consumer reads the sheet with `brands.Symbols()` and writes it as trusted markup. The sheet's root carries the class `bb-sprite`, which gives it no size, so that it takes no room on the page. This way needs no policy directive, makes no request and shows the symbol with the first paint. It adds about 12 KB to each page before compression.

**Refer to the file at an own-origin address.** The page serves `symbols.svg` from its own origin and refers to a symbol as `/label/ui/symbols.svg#bb-sym-lock`. The browser fetches the file once and caches it, so each page is smaller. The browser treats the fetch as an image, so the page's `img-src` must allow the file's address.

The second way was tested in Chrome 158 under four policies, each with `default-src 'none'`. A policy with no `img-src` refused the file, and the console named `default-src` as the directive that applied. A policy with `img-src data:` refused it, and the console named `img-src`. A policy with `img-src 'self'` drew the symbol, with or without `style-src 'unsafe-inline'`. A policy of `default-src 'self'` also drew it. No `style-src`, `font-src` or `connect-src` directive took part. The showcase serves its pages under `default-src 'none'; img-src 'self'`, and its symbols page draws one symbol each way.

Use the first way where the page's policy has no `img-src` that allows the site, and wherever a symbol must not be late. Use the second where the policy already allows `img-src 'self'` and many pages share the file. The first way is the default. A consumer must not mix the two for the same symbol.

## Markup

```html
<svg class="bb-sym" aria-hidden="true"><use href="#bb-sym-lock"/></svg>
<svg class="bb-sym bb-sym--16" aria-hidden="true"><use href="#bb-sym-clock"/></svg>
```

A symbol is an `svg` with the class `bb-sym` that holds one `use` element. The size comes from a second class. The default is 20 pixels, and `bb-sym--16`, `bb-sym--20` and `bb-sym--24` set 16, 20 and 24 pixels. A larger size is a consumer's own rule that sets `--bb-sym-size`. The colour comes from the text around the symbol, so a symbol in a link, a warning token or a disabled button takes that colour without another rule. In forced colours the symbol keeps using the text colour.

A symbol leaves a space of 0.4em after itself for the word that follows. A `bb-button` already spaces its contents with a gap, so the space is not added there. `bb-sym--alone` drops the space for a symbol with no word beside it.

A symbol beside a word is decoration, so it carries `aria-hidden="true"` and the word names it. A symbol with no word beside it needs a text alternative on the control that holds it, for example `aria-label="Close"` on a button. A symbol that stands alone and is not a control needs `role="img"` and an `aria-label` on the `svg`, instead of `aria-hidden`.

```html
<button class="bb-button bb-button--primary" type="button">
  <svg class="bb-sym bb-sym--16" aria-hidden="true"><use href="#bb-sym-person-add"/></svg>Give access
</button>
<button class="bb-button" type="button" aria-label="Close">
  <svg class="bb-sym bb-sym--20" aria-hidden="true"><use href="#bb-sym-close"/></svg>
</button>
```

A stacked list row lays out each cell's children as separate items. A cell that holds a symbol and a word wraps both in one `span`, so that the row keeps them together.

## The drawing rules

A new symbol follows these rules, and `TestSymbols` checks the ones a program can measure.

- **One grid.** Every symbol sits on a 24 by 24 grid with the `viewBox` `0 0 24 24`.
- **One line weight.** Every symbol is an outline with `stroke-width="1.8"`, `fill="none"`, `stroke="currentColor"` and round line caps and joins. The weight was chosen by looking at 16 and 20 pixels, where a line of 1.8 is about 1.2 and 1.5 pixels wide.
- **Clear space.** The painted line stays at least 2 units inside the edge, so the centre line stays between 2.9 and 21.1.
- **Outline only.** A small dot is a zero-length line with round caps, such as `M12 7.7h.01`, or a circle with a small radius. Nothing is filled.
- **No colour in the file.** The sheet holds no colour value, no `style`, no script, no `text` and no link to another file. The page chooses the colour.
- **Shapes of three kinds.** A symbol holds `path`, `circle` and `rect` elements, so that the test can measure the clear space.
- **Original drawings.** A symbol is drawn for Label. Do not copy a path from a published icon set.
- **A kind of thing.** A symbol names a kind of thing. Do not draw an amount, a stage or a status colour into it.
- **Distinct at 16 pixels.** Compare a new symbol with its neighbours at 16 pixels, and look at person, people, guests and team, at list and menu, at lock, key and passkey, and at network and organisation, before adding it.

To add a symbol, draw it in `symbols.svg` with an id that begins `bb-sym-`, add a row for it to the table above, and add it to a group in the showcase's `symbolGroups`.

## Tiles

A tile marks an app by two letters on a colour. The pack provides six colours, `--brand-tile-1` to `--brand-tile-6`, with the ink for each as `--brand-tile-1-ink` to `--brand-tile-6-ink`. The colours are generated into each version 2 pack's `brand.css`, and they are the same in every pack. Each keeps at least 45 degrees of OKLCH hue from the danger, warning and success hues, in light and in dark, so that no tile reads as a status. The ink reaches 4.5 to 1 on its tile.

A tile is a `span` with the class `bb-tile`.

```html
<span class="bb-tile" data-tile="2" aria-hidden="true">Bb</span>
<span class="bb-tile bb-tile--sm" data-tile="5" aria-hidden="true">Mr</span>
```

`data-tile` is a number from 1 to 6, and the app chooses it, for example from a hash of the app's name, so that the same app has the same tile on every page. The default tile is 30 pixels square, `bb-tile--sm` makes it 24 and `bb-tile--lg` makes it 40. The tile sits beside the app's name, so it carries `aria-hidden="true"`. A pack that does not provide the tile colours, such as a version 1 pack, draws every tile in its pale accent. In forced colours the tile takes an outline and the system's text colour.

The tile lives in `symbols.css` and not in `controls.css`, because a tile is a small mark that sits beside a word, as a symbol does, and a page that has no forms should not carry the controls.

## The pack's icon as a tab icon

`icon.svg` is a square drawing on its own background, so it reads on a light or a dark tab strip. The backbar pack's icon was rendered at 16, 32 and 180 pixels on a light strip, a dark strip and a white page, and it reads at each. A Go consumer reads it with `brands.Asset(pack, "icon.svg")`, serves it from its own origin with the type `image/svg+xml`, and links it in the page's head.

```html
<link rel="icon" href="/icon.svg" type="image/svg+xml" sizes="any">
```

A tab icon is an image, so a policy with `img-src` must allow the address. Label supplies the icon as SVG only. An iOS home screen needs a PNG, and Label does not supply one.

## What has not been checked

The symbols were looked at in Chrome 158 only, at 16, 20 and 24 pixels in light and dark with the backbar pack. Forced colours, Safari and Firefox were not viewed. The `<use>` test covers Chrome only. No assistive technology was used. No user has been observed using the symbols.
