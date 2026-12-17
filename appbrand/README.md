# Give an app its own brand

Keep the task layout in the [application templates](../examples/records/README.md).
This package reads the organisation, palette and fonts. One process can
load several apps from separate directories.

## Generate the files

Run the following from a Go app that already depends on the version of Label
containing this package.

```sh
go run github.com/backbar-dev/label/cmd/packgen -app ./brand
```

A palette needs only `brand/brand.yaml`. For example, a starter can use

```yaml
organisation: Example Club
contact_email: desk@example.invalid
palette: ["#2a9d8f", "#e9c46a", "#f4a261", "#e76f51", "#264653"]
lead: 1
```

For a named pack, keep the app's existing `make pack` step. This copies
the chosen release into `brand/pack/` and records the reference and file
hashes in `SOURCE`. For a Label pack, update the dependency and the pack
reference together, refresh the copy and then regenerate. A copied site
stylesheet from an earlier generator may fail validation even if its
colours match. Fix the source version and copy. Keep the checksums and
the contract check in place.

The command writes `brand.css`, the two original app fonts and their
licences under `fonts/`, and the chosen pack's fonts and licences under
`fonts/pack/`. Reserve that last directory for generated files. Changing
the pack removes obsolete generated faces and licences there. The app
supplies its icons, logo, application styles and scripts.

## Load the same inputs at startup

An app with a pack can keep this adapter in its `brand` package.

```go
package brand

import (
    "embed"
    "io/fs"

    "github.com/backbar-dev/label/appbrand"
)

//go:embed brand.yaml pack
var inputs embed.FS

//go:embed brand.css fonts logo.svg icon.svg icon-32.png icon-180.png
var public embed.FS

func Load() (appbrand.Info, error) { return appbrand.Load(inputs) }
func Files() fs.FS { return public }
```

Omit `pack` in a palette-only app with no pack folder. Serve only
`Files()` through the app's fingerprinted `/brand/` route. The app keeps
its existing URL substitution for `__ASSET_V__`. Stop on a load error.
Use `HeadingFont()` and `BodyFont()` for local preload paths. An empty
path keeps the app's fallback. `PackV2()` returns the layout choices
when the native templates apply.

## Check a migration

Compare the old and new generators with the **same** app and pack inputs.
Compare the stylesheet, font files, licences and rendered pages. Repeat
with a different pack, with just a palette and with an edited pack file.
Both generation and startup must refuse the edit. Keep the loader's
inputs out of the public asset tree.

- Version 1 and standalone palettes retain the original light stylesheet.
- Version 2 uses the pack's type, density, shapes, materials, motion and
  colours. The app may opt out of the dark variant.
- A dashboard already using the earlier signal colours can retain its
  existing templates and run `packgen -app -legacy-signals ./brand`.
  Keep the dashboard's original body preload. This mode copies the
  heading face and uses the base Atkinson type for body text. It also
  copies the pack's mark and icon. Other application styles and the
  masthead remain separate. Picking Helm alone never selects this mode.

For an in-memory build, use `appbrand.Generate` or, for that older
dashboard, `appbrand.GenerateLegacySignals` with the same input filesystem.
The result contains CSS, pack assets and notes. The command also installs
the app's two base fonts.
