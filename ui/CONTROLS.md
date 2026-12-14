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

## Fields

```html
<div class="bb-field">
  <label for="email">Email address</label>
  <input id="email" name="email" type="email" aria-invalid="true"
         aria-describedby="email-hint email-error">
  <p class="bb-hint" id="email-hint">The address that receives the invitation.</p>
  <p class="bb-error" id="email-error">Enter an email address that ends in a domain.</p>
</div>
```

Each `bb-field` holds a real `<label for>`, one control, an optional `bb-hint`
and an optional `bb-error`. The control names its hint and error in
`aria-describedby`, and the app sets `aria-invalid="true"` on a control that has
an error. The error carries a drawn octagon mark and a bold word, and the field
takes a 2px edge with a bar on its left, so colour is never the only sign. A
`bb-field--wide` control fills its container; otherwise it stops at 32rem.
Text, email, search, select and textarea controls are styled. A disabled control
takes a dashed edge.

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
