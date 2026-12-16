# Controls

`controls.css` adds the controls an administration page needs: primary and
destructive actions, form fields, notices and tokens. It is a separate file from
`common.css` because `common.css` is loaded by every consumer and is deliberately
small, and a page that has no forms should not carry these rules. Load
`common.css` and then `controls.css`, both copied unchanged from the same Label
pin, inside a `bb-ui` or `bb-engineering` root. The stylesheet uses only the
pack's `--brand-*` tokens, needs no script and no inline style, and loads no
other file. The first consumer is Interlock's administration pages, and
[the structure decision](../design-docs/label-structure.md) records why forms
waited for a real consumer.

## The rules

- **Things you act on, things you read and status marks keep different forms.**
  Buttons and fields are squared, notices are ruled panels with a drawn mark, and
  tokens are flags: a square block of tint with a bar on the left edge.
- **One frame deep.** Between the page and the words there is at most one
  bordered or tinted box. Inside a panel, a group is set apart by a heading,
  by space, by a thin divider or by a rule on its left edge, and never by a
  second box. `bb-confirm`, `bb-empty` and `bb-choices` are the forms for the
  three places where a second box is most often drawn.
- **No shape has fully rounded ends.** A token is a flag, and a role or kind word
  is a plain `bb-kind` label with no container. `TestNoPills` holds the rule.
- **No state depends on colour alone.** A disabled control has a dashed edge, an
  invalid field has a thick edge and a bar, a notice has a drawn shape and a
  word, and an off token is struck through on a hatched ground.
- **A button and a link look alike.** Use a button for an action and an anchor for
  navigation, with the same classes.
- **The app owns the words and the meaning.** Label draws the control.

## Buttons

```html
<button class="bb-button bb-button--primary" type="submit">Give access</button>
<a class="bb-button bb-button--danger" href="/people/amira/remove">Remove access</a>
<button class="bb-button bb-button--primary" type="button" disabled>Give access</button>
<a class="bb-button" href="/people" aria-disabled="true">View people</a>
```

`bb-button--primary` and `bb-button--danger` are added to `bb-button`. A hovered
button shows a 3px bar along its lower edge, so the change is a shape as well as
a tone. A disabled button, or a link with `aria-disabled="true"`, loses its fill
and takes a dashed edge. An app must also stop a disabled link from navigating.
Place several buttons in a `bb-button-row`, which wraps. Targets are at least 40px
high, and 44px at widths up to 800px.

### Two decisions with a retry

Use `bb-button-pair` inside a form when exactly two actions are available
and a missing reply can change one label. Put the retry text in `bb-retry-label`.
Each button reserves space for the longer label even when the pair stacks.
Only the visible span contributes to the button’s accessible name.

For Go templates, parse [the decision pair](_record-decisions.html)
alongside the app’s templates and call it inside the existing form.
The `ui/_record*.html` glob includes it.

```html
{{template "_record-decisions.html" .Decisions}}
```

Supply a shared field name and two actions. For example, the following
view data uses the app’s existing labels.

```go
type Action struct{ Value, Label, RetryLabel string }
type Decisions struct {
    Name string
    Primary, Secondary Action
}
```

Use distinct, stable values. The browser sends the activated button’s
value under `Name`. The app supplies the form action, record key, token,
validation and feedback. For hand-written HTML, copy the same two spans
per button from the partial. Start with the shared padding. Extra inline
padding can wrap long labels and push the feedback out of view.

When the outcome is unknown and replay is safe, set `data-retry` on the
chosen button and disable the other one. Keep both spans and the original
submit value. Remove the attribute to restore the ordinary label.
Keep the explanation close to the buttons and associate it with the
retry using `aria-describedby`. Check that the message fits on screen
at double text size. Tab through both choices on a short screen. The
pair leaves 8px of scroll margin for the 3px focus outline and its 3px
offset. Check the outside edge of the ring as well as the button itself.
If a sticky footer shares the pane, [check the ring against the footer](../cmd/showcase/README.md#check-a-focus-ring-above-a-sticky-footer).
The app owns the submission token and recovery.

## Fields

```html
<div class="bb-field">
  <label for="email">Email address</label>
  <input id="email" name="email" type="email" aria-invalid="true"
         aria-describedby="email-error email-hint">
  <p class="bb-error" id="email-error">Enter an email address that ends in a domain.</p>
  <p class="bb-hint" id="email-hint">The address that receives the invitation.</p>
</div>
```

After a rejection, place the correction directly after the control.
List its ID first in `aria-describedby` so the correction comes before
a long hint. [Check the field at double text size](../cmd/showcase/README.md#check-a-rejected-draft).

Each `bb-field` holds a real `<label for>`, one control, an optional `bb-hint`
and an optional `bb-error`. The control names its hint and error in
`aria-describedby`, and the app sets `aria-invalid="true"` on a control that has
an error. The error carries a drawn octagon mark and a bold word, and the field
takes a 2px edge with a bar on its left, so colour is never the only sign. A
`bb-field--wide` control fills its container; otherwise it stops at 32rem.
Text, email, search and select controls share a minimum height of 40px.
At viewport widths up to 800px the minimum rises to 44px. A textarea
starts at least 6rem tall and resizes vertically. A disabled control takes
a dashed edge.

A group of choices is a `fieldset` with the class `bb-field` and a `legend`. Each
checkbox or radio sits in a `bb-choice` label, with an optional `bb-choice-note`.

```html
<fieldset class="bb-field">
  <legend>Sign-in method</legend>
  <label class="bb-choice"><input type="radio" name="proof" value="passkey" checked>
    <span>Passkey<span class="bb-choice-note">The strongest proof available.</span></span></label>
</fieldset>
```

## Notices

```html
<div class="bb-notice bb-notice--warning" role="status">
  <span class="bb-notice-icon" aria-hidden="true"></span>
  <div><strong class="bb-notice-title">Warning</strong><p>Clubhouse network admits people who are not identified.</p></div>
</div>
```

A `bb-notice` holds a `bb-notice-icon`, which is hidden from assistive technology and drawn by the stylesheet, and a `bb-notice-title`. The variants are `bb-notice--information` (a circle), `bb-notice--success` (a
square with a tick), `bb-notice--warning` (a triangle) and `bb-notice--danger` (an
octagon). The title names the kind in words.

A notice may leave out the title when the message says enough. The markup then holds the icon and one `div` with the message, and the message lines up with the shape.

```html
<div class="bb-notice bb-notice--information" role="status">
  <span class="bb-notice-icon" aria-hidden="true"></span>
  <div><p>Invitations are sent within a minute of being created.</p></div>
</div>
```

The shape names the kind, so the message must say it in words as well. Use `role="alert"` only for a notice
that appears in response to an action and needs attention at once, and
`role="status"` otherwise.

## Tokens

```html
<ul class="bb-tokens">
  <li><span class="bb-token"><span class="bb-token-name">Instructors</span><span class="bb-token-count">14</span></span></li>
  <li><span class="bb-token bb-token--weaker"><span class="bb-token-name">Clubhouse network</span></span></li>
  <li><span class="bb-token bb-token--off"><span class="bb-token-name">Former staff</span></span></li>
</ul>
```

A `bb-tokens` list holds the tokens. A `bb-token` names a holder in a `bb-token-name`, such as a group or a network. `bb-token--weaker` is
amber and marks a holder that admits people who are not identified.
`bb-token--danger` is red, with a wider bar and an octagon mark before the name, and marks a holder that is an emergency route, such as a break-glass card. `bb-token--off` is struck through on a hatched ground and marks a holder that
does not count. The optional `bb-token-count` is a figure in its own segment. The
app says in words, nearby, what weaker, danger and off mean. A token may be an anchor.
A token name wraps within the width available and is never truncated.

A `bb-kind` is a plain word that states a fact about a row, such as a role
(`<span class="bb-kind">Administrator</span>`) or a kind of account. A `bb-kind` has
no ground and no edge, and may hold a symbol before the word. `bb-kind--quiet`
is for a lesser fact, such as a count of further items.

A reach instrument inside `bb-ins--weaker` has amber bars, because the bars take the wrapper's ink. The page shows Network and Guests that way.

In forced colours, edges, marks and strike-through stay, and the notice marks use
the system's text colour.

## Inside a panel, without a second box

```html
<section class="bb-confirm">
  <div>
    <p>Pausing the membership of Amira Haddad keeps her details and her pass.</p>
    <button class="bb-button bb-button--danger">Pause membership</button>
  </div>
  <svg class="bb-scene" aria-hidden="true" focusable="false">…</svg>
</section>

<div class="bb-empty">
  <svg class="bb-scene" aria-hidden="true" focusable="false">…</svg>
  <p>No bookings have been made.</p>
</div>

<ul class="bb-choices">
  <li><label class="bb-choice"><input type="radio" name="kind"> A list kept by hand</label></li>
  <li><label class="bb-choice"><input type="radio" name="kind"> Everyone at an organisation</label></li>
</ul>
```

A `bb-confirm` is the text and the button that confirm a serious act. A `bb-confirm` has a danger rule on its left edge and no fill, border box or radius, and `bb-confirm--caution` makes the rule amber. A `bb-confirm` sits on the page surface, outside any header or tinted panel. An optional vignette is the second child. The vignette sits immediately to the right of the text, level with the button, and moves above the text on a narrow screen. The text column is at most 56 characters wide, so the vignette stays beside the words on a wide screen.

A `bb-empty` is the line a list shows when it holds nothing: a spot drawing about 120 pixels wide, and one sentence beside it. A `bb-empty` has no frame, and an empty list draws no container of its own.

A `bb-choices` list holds the choices of a form inside a panel. Thin dividers separate the choices, and the chosen one carries a rule on its left edge. A `bb-choices` list replaces a frame around each choice.

A `bb-choices` container is a `ul` of `li` elements, or any element whose children are `bb-choice` labels. A choice that carries more than its name is a `bb-choice--row`:

```html
<div class="bb-choices">
  <label class="bb-choice bb-choice--row">
    <input type="radio" name="boat">
    <span class="bb-choice-lead"><img src="…" alt="" width="48" height="36"></span>
    <span class="bb-choice-main">Wren <span class="bb-choice-note">A two-person dinghy</span></span>
    <span class="bb-choice-end">…</span>
  </label>
</div>
```

| Part | Holds |
|---|---|
| `bb-choice-lead` | An optional thumbnail, 48 pixels wide, after the input |
| `bb-choice-main` | The name of the choice, a token if the choice has one, and a `bb-choice-note`. This part takes the spare width. |
| `bb-choice-end` | An optional trailing cell, such as an instrument or a count, at the right-hand edge. On a narrow screen the trailing cell moves under the name. |

The whole row is the label, so a click anywhere on the row chooses it, and the row shows the focus outline. The rule on the left edge and the input's own mark both show the chosen row, so the choice never depends on colour.
