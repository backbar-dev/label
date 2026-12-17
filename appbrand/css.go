package appbrand

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Output is what make generate writes: brand.css, the files it copies from
// the pack (fonts, licences and any legacy artwork),
// and the notes on any colour it changed.
type Output struct {
	CSS   []byte
	Files map[string][]byte
	Notes []string
}

// Generate builds an app stylesheet and self-hosted font files from
// brand.yaml and the local pack checked by Load. A version 2 pack uses its
// own colour and layout choices. Palette and version 1 output stays stable.
func Generate(dir fs.FS) (Output, error) {
	return generate(dir, false)
}

// GenerateLegacySignals preserves the pre-native dashboard rendering.
// Its thin marks, dark surfaces and pack artwork predate the native layout.
// Use Generate for new apps, including those built with Helm.
func GenerateLegacySignals(dir fs.FS) (Output, error) {
	return generate(dir, true)
}

func generate(dir fs.FS, legacy bool) (Output, error) {
	inputs, err := read(dir)
	if err != nil {
		return Output{}, err
	}
	i, packFS, pack := inputs.info, inputs.dir, inputs.meta
	if v, ok := i.PackV2(); ok && !legacy {
		return generateV2(i, inputs.faces, v), nil
	}
	var palette []string
	headingFace := inputs.heading
	var light, darkVars variables
	lead := i.Lead
	if i.Pack.Name != "" {
		light, darkVars, err = packCSS(packFS)
		if err != nil {
			return Output{}, err
		}
		palette, err = packPalette(pack, light)
		if err != nil {
			return Output{}, err
		}
		lead = 1
		// The original app format used a fixed weight range for kit fonts.
		if !headingFace.custom {
			headingFace.Weight = "100 900"
		}
	} else {
		palette, err = parsePalette(string(i.Palette))
		if err != nil {
			return Output{}, err
		}
		if lead == 0 {
			lead = 1
		}
	}
	var mode *signals
	if legacy {
		mode = signalColours(light, darkVars)
	}
	th, err := deriveWith(palette, lead, mode)
	if err != nil {
		return Output{}, err
	}
	if legacy {
		mode.apply(&th, light, darkVars)
	}
	dark := legacy && (i.DarkMode == nil || *i.DarkMode)
	out := Output{Files: map[string][]byte{}, Notes: th.Notes}
	if legacy && i.Pack.Name != "" {
		for _, file := range []struct{ source, dest string }{{"mark.svg", "logo.svg"}, {"icon.svg", "icon.svg"}} {
			b, err := fs.ReadFile(packFS, file.source)
			if err == nil {
				out.Files[file.dest] = b
			} else if !errors.Is(err, fs.ErrNotExist) {
				return Output{}, err
			}
		}
	}
	var b bytes.Buffer
	b.WriteString("/* Generated from brand.yaml by make generate. Change brand.yaml, not this\n   file: CI fails when the two disagree.\n\n")
	if i.Pack.Name != "" {
		fmt.Fprintf(&b, "   Pack: %s (%s),\n   from %s %s. The pack sets the palette,\n   the heading font and the header band; brand.yaml's palette and lead are\n   not used.\n", pack.Name, pack.Organisation, i.Pack.Module, i.Pack.Version)
	}
	fmt.Fprintf(&b, "   Palette: %s. Lead colour: %d.\n", strings.Join(palette, " "), lead)
	if len(th.Notes) == 0 {
		b.WriteString("   No colour needed changing to keep text readable.\n")
	} else {
		b.WriteString("   Changes made to keep text readable:\n")
		for _, n := range th.Notes {
			fmt.Fprintf(&b, "   - %s\n", n)
		}
	}
	b.WriteString("*/\n\n")

	heading := `"Unbounded", "Atkinson Hyperlegible Next", system-ui, sans-serif`
	if i.Pack.Name == "" {
		b.WriteString(`@font-face {
  font-family: "Unbounded";
  src: url("/brand/fonts/unbounded.woff2?v=__ASSET_V__") format("woff2");
  font-weight: 200 900;
  font-display: swap;
}
`)
	} else if headingFace.File != "" {
		out.Files[path.Join(packFontDir, headingFace.File)] = headingFace.Data
		out.Files[path.Join(packFontDir, headingFace.LicenceName)] = headingFace.Licence
		fmt.Fprintf(&b, `@font-face {
  font-family: %q;
  src: url("/brand/%s/%s?v=__ASSET_V__") format("woff2");
  font-weight: %s;
  font-display: swap;
}
`, pack.HeadingFont, packFontDir, headingFace.File, headingFace.Weight)
		heading = fmt.Sprintf(`%q, "Atkinson Hyperlegible Next", system-ui, sans-serif`, pack.HeadingFont)
	} else {
		heading = `"Atkinson Hyperlegible Next", system-ui, sans-serif`
	}
	b.WriteString(`@font-face {
  font-family: "Atkinson Hyperlegible Next";
  src: url("/brand/fonts/atkinson-hyperlegible-next.woff2?v=__ASSET_V__") format("woff2");
  font-weight: 200 800;
  font-display: swap;
}

`)
	scheme := "light"
	if dark {
		scheme = "light dark"
	}
	fmt.Fprintf(&b, ":root {\n  color-scheme: %s;\n", scheme)
	b.WriteString("  --brand-font-body: \"Atkinson Hyperlegible Next\", system-ui, -apple-system, \"Segoe UI\", sans-serif;\n")
	fmt.Fprintf(&b, "  --brand-font-heading: %s;\n", heading)
	for _, t := range th.Light {
		fmt.Fprintf(&b, "  --brand-%s: %s;\n", t.Name, t.Value)
	}
	band := bandTokens(light, th.Light)
	for _, t := range band {
		fmt.Fprintf(&b, "  --brand-%s: %s;\n", t.Name, t.Value)
	}
	b.WriteString("}\n")
	if dark {
		b.WriteString("\n@media (prefers-color-scheme: dark) {\n  :root {\n")
		for _, t := range th.Dark {
			fmt.Fprintf(&b, "    --brand-%s: %s;\n", t.Name, t.Value)
		}
		band := bandTokens(overlay(light, darkVars), th.Dark)
		for _, t := range band {
			fmt.Fprintf(&b, "    --brand-%s: %s;\n", t.Name, t.Value)
		}
		b.WriteString("  }\n}\n")
	}
	out.CSS = b.Bytes()
	return out, nil
}
