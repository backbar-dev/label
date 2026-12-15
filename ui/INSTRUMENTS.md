# Instruments

`instruments.css` draws five small shapes that show state. Each shape answers
one question, has a form of its own, and always sits beside a word. The owner
approved the set, and its limit of five, on 14 December 2026.

A symbol names a kind of thing, and an instrument shows an amount or a stage.
The [symbol sheet](SYMBOLS.md) draws a person, a network or a lock, and an
instrument beside a word shows how much, how strong or how far. The sheet adds
no instrument, and the limit of five applies to instruments alone.

| Instrument | Question | Shape | Class |
|---|---|---|---|
| Reach | How many people can get in? | Six rising bars | `bb-reach` |
| Proof | How strongly must a person prove who they are? | Three round pips | `bb-proof` |
| Path | How far does this get, and where does it stop? | Joined stations, with a square at the stop | `bb-path` |
| Share | How many of them are ready? | One block for each, up to twelve | `bb-share` |
| Time | How long is left? | A disc that empties | `bb-time` |

Load `common.css` and then `instruments.css`, both copied unchanged from the
same Label pin, inside a `bb-ui` or `bb-engineering` root. The stylesheet uses
the pack's `--brand-ink`, `--brand-rule`, `--brand-edge`, `--brand-surface`,
`--brand-highlight` and `--brand-warning-ink` tokens. It needs no script and no
inline style, so it works under a strict content security policy.

## The rules

- **Five instruments and no more.** A new kind of state uses one of the five.
  A sixth instrument replaces one of them, and `TestInstruments` fails until
  the table above and the test agree.
- **A word beside every shape.** The shape carries `aria-hidden="true"`, and
  the word in `bb-ins-word` is what a screen reader reads. A shape never
  appears alone.
- **A filled shape is an amount.** It never means good or bad. Add
  `bb-ins--weaker` to mark a state that is weaker than the default, and say so
  in the word.
- **The app owns the meaning.** Label draws the shape. The app decides the
  level, the word and the scale's steps, and takes them from the code that
  makes the decision, never from a second calculation for display.

## Markup

Every instrument is a `bb-ins` holding a shape and a word. An icon may come
first.

```html
<span class="bb-ins">
  <span class="bb-reach" data-level="3" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i></span>
  <span class="bb-ins-word">Domain</span>
</span>

<span class="bb-ins bb-ins--weaker">
  <span class="bb-proof" data-level="2" data-need="3" aria-hidden="true"><i></i><i></i><i></i></span>
  <span class="bb-ins-word">Passkey</span>
</span>

<span class="bb-ins bb-ins--weaker">
  <span class="bb-path" data-passed="2" data-stop="3" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i></span>
  <span class="bb-ins-word">Stopped at the door</span>
</span>

<span class="bb-ins">
  <span class="bb-share" data-have="3" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i></span>
  <span class="bb-ins-word">3 of 7 people</span>
</span>

<span class="bb-ins">
  <span class="bb-time" data-twelfths="9" aria-hidden="true"></span>
  <span class="bb-ins-word">19 hours left</span>
</span>
```

| Instrument | Children | Attributes |
|---|---|---|
| `bb-reach` | Six `<i>` | `data-level` from 0 to 6 |
| `bb-proof` | Three `<i>` | `data-level` from 0 to 3. `data-need` from 1 to 3 draws a dashed ring on proof that is needed and not yet held. |
| `bb-path` | Two to six `<i>`, one for each station | `data-passed` counts the stations passed. `data-stop` is the number of the station where the path stops, and is left out when the path is not stopped. |
| `bb-share` | One `<i>` for each person or thing, up to twelve | `data-have` counts the filled blocks. Above twelve, draw twelve blocks in proportion and give the true numbers in the word. |
| `bb-time` | None | `data-twelfths` from 0 to 12 is the part that is left |

In forced colours the shapes use the system's text colour, and the stop keeps
its square form, so that no state depends on colour.
