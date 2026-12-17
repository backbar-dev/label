// Package appbrand loads an application's own brand.yaml and its local
// copy of a Label pack. It has no working directory, network access or
// process-wide choice of pack. Apps embed and serve their own files.
package appbrand

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	brands "github.com/backbar-dev/label"
	"gopkg.in/yaml.v3"
)

// KitModule is the kit's module of brand packs and fonts.
const KitModule = "github.com/backbar-dev/label"

// PackRef names an organisation's shared brand pack: the pack, the Go
// module that holds it, and the release of that module to copy.
type PackRef struct {
	Name    string `yaml:"name"`
	Module  string `yaml:"module"`
	Version string `yaml:"version"`
}

// Info is brand.yaml.
type Info struct {
	Organisation string `yaml:"organisation"`
	ContactEmail string `yaml:"contact_email"`
	// Palette is five colours: a Coolors link, hex values on one line, or a
	// YAML list of hex values.
	Palette Palette `yaml:"palette"`
	// Lead (1 to 5) names the palette colour the app leads with.
	Lead int `yaml:"lead"`
	// DarkMode can turn off dark mode when the selected pack offers it.
	DarkMode *bool `yaml:"dark_mode"`
	// Pack names an organisation's shared brand pack. When its name is set,
	// the pack decides the palette, the heading font and the header band,
	// so that the app matches the organisation's sites. An empty name: the
	// app uses its own palette.
	Pack PackRef `yaml:"pack"`

	heading, body string
	native        *brands.V2
}

// Palette is brand.yaml's palette as written: a Coolors link or hex values
// on one line, or a YAML list of hex values, which it joins with spaces.
type Palette string

// UnmarshalYAML accepts the palette as one line or as a list.
func (p *Palette) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		*p = Palette(n.Value)
		return nil
	case yaml.SequenceNode:
		parts := make([]string, 0, len(n.Content))
		for _, c := range n.Content {
			if c.Kind != yaml.ScalarNode {
				return fmt.Errorf("brand.yaml: line %d: each colour in the palette must be one hex value, such as \"#2a9d8f\"", c.Line)
			}
			parts = append(parts, c.Value)
		}
		*p = Palette(strings.Join(parts, " "))
		return nil
	}
	return fmt.Errorf("brand.yaml: line %d: the palette must be a Coolors link, hex values on one line, or a list of hex values", n.Line)
}

var (
	packNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	moduleRe   = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+(/[A-Za-z0-9._~-]+)+$`)
	versionRe  = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// Check reports what is wrong with the reference itself, before any copy
// of the pack is looked at.
func (r PackRef) Check() error {
	if r.Name == "" {
		return nil
	}
	if !packNameRe.MatchString(r.Name) || r.Name == "fonts" || r.Name == "status" {
		return fmt.Errorf("brand.yaml: pack.name %q is not a pack name: lower-case letters, digits and hyphens, starting with a letter", r.Name)
	}
	if !moduleRe.MatchString(r.Module) {
		return fmt.Errorf("brand.yaml: pack.module %q must be the Go module that holds the pack, such as %s or github.com/your-org/site-brand", r.Module, KitModule)
	}
	if !versionRe.MatchString(r.Version) {
		return fmt.Errorf("brand.yaml: pack.version %q must be a release tag of %s, such as v0.2.0", r.Version, r.Module)
	}
	return nil
}

// Load reads the app's brand directory. It checks the local pack against
// its SOURCE file and the pack contract. A standalone palette needs only
// brand.yaml. An app can embed these inputs separately from its public files.
func Load(dir fs.FS) (Info, error) {
	b, err := read(dir)
	if err != nil {
		return Info{}, err
	}
	return b.info, nil
}

// Keep the generator's source files out of the runtime result.
type inputPack struct {
	info    Info
	dir     fs.FS
	meta    brands.Info
	heading face
	faces   []face
}

func read(dir fs.FS) (inputPack, error) {
	var b inputPack
	raw, err := fs.ReadFile(dir, "brand.yaml")
	if err != nil {
		return b, err
	}
	b.info, err = parse(raw)
	if err != nil {
		return b, err
	}
	i := &b.info
	if i.Pack.Name == "" {
		i.heading = "fonts/unbounded.woff2"
		return b, nil
	}
	b.dir, err = fs.Sub(dir, "pack")
	if err != nil {
		return b, err
	}
	if err := checkCopy(b.dir, i.Pack); err != nil {
		return b, err
	}
	v, ok, err := packV2(b.dir)
	if err != nil {
		return b, err
	}
	if ok {
		b.meta = v.Info()
		i.native = &v
		b.faces, err = faces(b.dir, v)
		if err != nil {
			return b, err
		}
		for _, f := range b.faces {
			if f.Family == v.Type.Body {
				i.body = path.Join(packFontDir, f.File)
			}
			if f.Family == b.meta.HeadingFont {
				b.heading = f
			}
		}
	} else {
		b.meta, err = readPackInfo(b.dir)
		if err != nil {
			return b, err
		}
		if b.meta.HeadingFont != "" {
			b.heading, err = font(b.dir, b.meta.HeadingFont)
			if err != nil {
				return b, err
			}
		}
	}
	if b.heading.File != "" {
		i.heading = path.Join(packFontDir, b.heading.File)
	}
	return b, nil
}

func parse(raw []byte) (Info, error) {
	var i Info
	if err := yaml.Unmarshal(raw, &i); err != nil {
		return Info{}, err
	}
	return i, i.Pack.Check()
}

// HeadingFont is the heading preload path under the public brand directory.
func (i Info) HeadingFont() string { return i.heading }

// BodyFont is the native version 2 preload path. Keep the app's default
// for an empty path and for dashboards using GenerateLegacySignals.
func (i Info) BodyFont() string { return i.body }

// PackV2 returns the loaded version 2 choices for the app's layout.
func (i Info) PackV2() (brands.V2, bool) {
	if i.native == nil {
		return brands.V2{}, false
	}
	return *i.native, true
}
