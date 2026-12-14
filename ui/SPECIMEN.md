# Shared-element trial

The local `/specimen` page renders one semantic example through six existing
packs. It is an implementation candidate for the first common-element slice;
it does not establish a released component contract or consumer adoption.

The owner asked to separate app layouts from visual identity and demonstrate
the combinations before adding them to the demo apps. This specimen tests the
elements those layouts will share. The existing showcase scenes remain the
visual references for each language, rather than templates an app must copy.

## What it exercises

| Element | States and behaviour in this slice |
| --- | --- |
| Text input | Label, hint, retained invalid value, inline error and correction |
| Select and checkbox | Native keyboard behaviour and a wrapped checkbox label |
| Actions | Primary, secondary, destructive, disabled and a switchable busy example |
| Reading surface | Heading, prose and a definition list; no click affordance |
| Status | Success, warning, failure and unknown, each with written meaning |
| Notice | Unavailable delivery, retained input and a visible qualification |
| Table | Column/row headers, long text, missing values and centred highlighted counts |
| Confirmation | Native modal dialog, conservative initial focus, Escape and focus return |

The first form and its retained error are visible at 1280 × 800. Error and result
regions reserve space; the action accommodates its longer busy label. Content
can still grow when text settings or a narrower viewport require it. The wide
table stacks its rows on a narrow screen, each cell showing its column name.

## Sources and responsibilities

The behavioural reference is Gas at `437c52b1230d17cc33f3615782d907e6dea7fee9`:
`internal/web/templates/elements.html`, `static/js/native.js` and the native
dialog bindings in `static/js/app.js`, relative to `internal/web/`. The viewer
uses the same HTML primitives without copying Gas's Alpine application bindings.
Its small script demonstrates local states only. A real app still owns server
validation, permission checks, submission, persistence and error responses.

`common.css` continues to own shared spacing aliases, focus and reduced-motion
behaviour. `specimen.css` is a separate opt-in experiment, scoped to
`bb-ui bb-specimen`. No existing app receives these styles automatically.
Its pack-specific selectors cite the decisions in
[Six design languages](../design-docs/design-languages.md):

| Pack | Actions | Reading | Status |
| --- | --- | --- | --- |
| Sailcloth | Generous navy action | Open, ruled | Edge flag |
| Chartroom | Pill action, rectangular fields | Broad tonal container | Short side rule |
| Helm | Modest rounding | Square, borderless surface | Outline, fill and dashed unknown |
| Harbour Glass | Pill action | Opaque rounded surface | Written availability with a rule |
| Drydock | Square, strong border | Strong section rule | Clipped filled stamp |
| Atlas | Underlined action | Fine rules | Written state without an action outline |

These are rendered hypotheses, not new `brand.yaml` keys. Before promoting a
grammar setting, compare actual controls and states together; different enum
names alone cannot prove that readers distinguish them. The specimen does not
add a second font, colour, density or navigation contract. It uses the current
pack tokens and does not change any pack source.

## Review and next slices

Review light/dark at desktop, 390px and 320px; enlarged and respaced text;
keyboard focus; modal dismissal; and input retention during appearance changes.
Record the whitespace pass, first failures, corrected captures and source
revision. Native pack CI and browser geometry are supporting evidence; visual
judgement and observations with representative users remain distinct.

Still to implement: textarea/radio, an error summary, empty/loading/failure
collections, table sorting/pagination, navigation/current state and sign-in
elements. The six-layout matrix, owner review, fresh-agent adaptation test,
Gas/Block adoption and demo-only runtime preference remain separate steps.
This local appearance control does not claim a cross-app or per-team setting.

Removing the three specimen assets and its viewer route reverses this trial;
there are no data migrations, external requests, changed existing pack assets
or app deployments.
