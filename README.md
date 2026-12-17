# Site and app brand packs

Label supplies Backbar’s brand packs, shared styles and page templates.
Each app owns its data, actions and permissions.
Backbar is a platform that lets small organisations run small, secure and inexpensive apps built largely with AI help;
[How it fits together](https://github.com/backbar-dev/machine/blob/main/design-docs/how-it-fits-together.md) describes the whole platform.

A brand pack holds an organisation's colours, heading font, header motif,
logo and icon, shared by its static sites (Block) and
its apps (Gas). This repository holds the kit's starter and demonstration packs, the
platform's own identity pack (`backbar`), the self-hosted fonts and the status colours. An organisation keeps its own pack
in a repository of its own, which meets the contract in
[CONTRACT.md](CONTRACT.md).

**Building an app?** [Run the records example](examples/records/README.md).
Try live search, a rejected edit and a return to the same row. Start a
new form by choosing the fields in [one short file](examples/records/README.md#add-a-form-to-a-prepared-page).
For a complete project, inspect a print in the [Atlas gallery](examples/collection/README.md)
or compare measurements in the [Helm sound check](examples/readings/README.md).
For other tasks, [choose a record flow](design-docs/record-flows.md).

[Build and score a task](design-docs/task-review.md) gives authors a short brief.
Reviewers can score the result from a task alone.

Shared [design principles and review](design-docs/design-principles.md) guide
[common elements](ui/COMMON.md), interface patterns and brand packs.
[The structure decision](design-docs/label-structure.md) defines their boundaries;
[the evidence notes](design-docs/design-evidence.md) distinguish published guidance,
research and local conventions.

[Creating and improving a design](design-docs/design-creation.md) covers adopting
an existing design, creating a new one, changing global rules and reporting
difficulties. [Illustration creation](design-docs/illustration-creation.md) defines
how pack-specific artwork is briefed, reviewed and reused.

The optional [engineering UI](ui/README.md) adds shared dashboard layout
and presentation styles. Apps opt in explicitly and keep their own data,
labels and state decisions.

| Pack | Contract | Organisation | Headings and text | For |
|---|---|---|---|---|
| `neutral` | 1 | None: the default until a site or app names another pack | System fonts; Atkinson Hyperlegible Next | Any |
| `example` | 1 | Example Organisation, a fictional organisation to copy from | Figtree; Atkinson Hyperlegible Next | Any |
| `sailcloth` | 2 | South Bay Sailing Club, a fictional club | Source Sans 3; Atkinson Hyperlegible Next | Member apps |
| `chartroom` | 2 | South Bay Sailing Club | IBM Plex Sans, with Plex Mono for codes | Staff apps |
| `helm` | 2 | South Bay Sailing Club | Atkinson Hyperlegible Next; IBM Plex Mono | Experimental instrument-panel candidate |
| `backbar` | 2 | Backbar | Figtree; Atkinson Hyperlegible Next | Backbar's own identity, for Monitor and the other dashboards |
| `drydock` | 2 | South Bay Sailing Club | Figtree; Atkinson Hyperlegible Next | Experimental drydock candidate |
| `atlas` | 2 | South Bay Sailing Club | Source Serif 4; Source Sans 3 | Experimental editorial candidate |
| `harbour-glass` | 2 | South Bay Sailing Club | Source Serif 4; Public Sans | The demonstration only, until it has been measured on a cheap Android phone |

Drydock and Atlas are new experimental version-2 candidates. The six-style
[collection brief](design-docs/pack-collection.md) records intent and review status.
See [whole screens and interactions](design-docs/whole-screen-references.md) for six annotated studies and a reproducible desktop and phone comparison.

Run the [local comparison page](cmd/showcase/README.md) with `go run ./cmd/showcase`.
The [adoption workflow](design-docs/adoption-and-feedback.md) separates organisation
preferences, project choices, personal settings and upstream issue drafts.

Read the [Backbar engineering handbook](https://github.com/backbar-dev/engineering) for the shared workflow. With [Induction](https://github.com/backbar-dev/cli) installed, run `backbar guide label` and `backbar guide engineering`.

## Pack formats and design-stage changes

The owner has explicitly chosen to avoid backward-compatibility obligations for
this initial design trial. Helm, Drydock and Atlas are canonical names; the
collection retains no Datasheet, Fieldwork or Folio aliases. Historical trial
archives remain available for comparison, not as supported runtime variants.

The existing pack format support below describes the implementation, not a
promise to preserve experimental names or composition APIs during this trial.

Version 2 of the contract is an option, never a requirement. A pack opts in
by writing `contract: 2` in its `brand.yaml`; a pack without that line is a
version 1 pack, and version 1 stays fully supported.

- A version 1 pack is read and checked exactly as before. Its colours are
  the ones its `brand.css` sets by hand, and the OKLCH method never runs on
  it.
- A site or app on a version 1 pack, or on no pack, that changes nothing
  renders exactly as it did, even after it moves to a newer release of this
  repository, of the app template, of the kit or of the site template. The
  tests hold each template to that: the app template compares its generated
  `brand.css` and its rendered pages with the output from before version 2,
  byte for byte.
- Dark mode, the native app structure, the new colour method and the
  version 2 packs reach only a site or app that names a version 2 pack.
- Existing version 1 packs stay light only and look exactly as
  they did. They move to version 2 only if their owners choose to.

A release only adds fonts to the shared set. A face that no pack names is
never downloaded, so adding one changes nothing on any page.

## Naming a pack

A site or app names a pack with two settings: the pack's name, and the Go
module that holds it. The kit's packs come from
`github.com/backbar-dev/label`; an organisation's pack comes from its
own repository, such as `github.com/your-org/site-brand`.

- **Static site:** `brand:` in `site.yaml` names the pack and its module.
  `make access` adds the module to `hugo.toml`, and `make brands` copies it
  into `_vendor/`, so the build server needs neither Go nor the network.
- **App:** `pack:` in `brand/brand.yaml` names the pack, its module and the
  release to copy. `make pack` copies the pack into `brand/pack/`, and
  `make generate` writes the app's `brand/brand.css` from it, so the app's
  builds need neither the network nor access to the pack's repository.
  For the shared generator and Go loader, see [app branding](appbrand/README.md).

A site shows the dark colours only when it sets `data-brand-dark` on
`:root`, and sites stay light by the owner's decision. An app follows the
device into dark mode only on a version 2 pack, unless the pack sets
`dark: false` or the app's `brand.yaml` sets `dark_mode: false`.

## Adding an organisation's pack

Follow [CONTRACT.md](CONTRACT.md): copy `brands/example/` into a new
repository, set the colours and logos, and run the contract test. The pack
needs no change to this repository. An organisation's real logo goes in
only with that organisation's permission. A project's own identity, such
as Backbar's, may instead live in the kit; CONTRACT.md says how it differs
from the fictional packs.

## Version 2 packs

A version 2 pack declares choices rather than colours: five seed colours,
a neutral hue, the heading, body and figure faces, its corners, its
density, its motion, its material (`layers`, `glass`, `paper` or `sheet`),
its navigation on wide screens, whether apps keep its header band
(`masthead`), how far muted text stands from the floor
(`muted_contrast`), optionally a dark neutral chroma, signal colours for
thin marks and design targets reported as drift (CONTRACT.md, "Version 2.1"), its texture (`none`, or `edge` for the edge
strip) and how it marks states. Every colour in light and in dark is
derived from the seeds in OKLCH (package `tokens`), and `brand.css` is
generated from `brand.yaml`:

    go run github.com/backbar-dev/label/cmd/packgen .

The generated `brand.css` still sets every name that version 1 sets, so a
site template that reads version 1 shows a version 2 pack correctly. Its
opening comment lists every pair with its WCAG ratio and APCA value.
CONTRACT.md lists the fields and the checks.

## Working on Label

Run `make doctor` in the checkout. It checks the Go and Git tools and
writes `doctor.json`. Go 1.21 and later can fetch the project's toolchain,
so a different version produces a warning. An older Go installation,
a missing tool or a mismatch between the pins in `go.mod` and `mise.toml`
fails the check.

To use the same Go version as other contributors, review `mise.toml` and
run `mise trust`, `mise install` and `mise exec -- make ci`. If you already
have the tools, run `make ci` directly. The `go` line in `go.mod` sets the
minimum version for apps that use Label.

Set `CHROME` to the browser executable to include the navigation test.
The Linux x64 runner includes this test by default.

## Rules

`make check` runs the same checks on the kit's packs as `contract.Module`
runs on an organisation's own, and `make ci` adds formatting and a check
that each version 2 pack's `brand.css` matches its `brand.yaml`.

- Every text colour keeps a contrast ratio of at least 4.5:1 against the
  background it sits on, in light and in dark. A version 2 pack is held to
  more: 35 pairs in each mode, muted text at 5:1 in light and 6:1 in dark,
  edges and focus rings at 3:1, no pure black or white, soft dark fills,
  dark tints that keep their hue, the pill rule and the texture rules.
- Each section colour keeps at least 1.6:1 against white.
- `status/status.css` fixes the important and emergency colours for every
  pack. A pack never sets them.
- One motif per pack, on the header band only. The page itself stays plain.
- Fonts are self-hosted; nothing loads from another site. The kit's fonts
  are listed in `VENDOR.md`. A pack may also ship its own fonts, each as a
  WOFF2 file with its licence beside it, as `CONTRACT.md` describes.
