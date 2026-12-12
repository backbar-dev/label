package brands

import (
	"bytes"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// A version 2 pack declares choices rather than colours. Its brand.yaml
// opens with contract: 2, names five seed colours and the pack's type,
// corners, density, motion, material and texture, and the generator
// derives every colour in light and in dark (package tokens). A version 1
// pack has no contract field and is read exactly as before: both versions
// are supported, and nothing about a version 1 pack changes.

// V2 is a version 2 pack's brand.yaml.
type V2 struct {
	Contract     int    `yaml:"contract"`
	Name         string `yaml:"name"`
	Organisation string `yaml:"organisation"`
	ShortName    string `yaml:"short_name"`

	Colour struct {
		Primary       string   `yaml:"primary"`
		Highlight     string   `yaml:"highlight"`
		Accents       []string `yaml:"accents"`
		Neutral       string   `yaml:"neutral"`
		NeutralChroma float64  `yaml:"neutral_chroma"`
		// DarkNeutralChroma is the neutral chroma of dark mode's ground,
		// surfaces and rules; zero takes NeutralChroma.
		DarkNeutralChroma float64 `yaml:"dark_neutral_chroma"`
		// Signals asks for the signal tokens: thin-mark colours that may be
		// more saturated than a fill.
		Signals bool `yaml:"signals"`
		// Targets are colours the pack's designers want, by role. They are
		// only reported against, never enforced.
		Targets       map[string]string `yaml:"targets"`
		MutedContrast float64           `yaml:"muted_contrast"`
		LightGround   float64           `yaml:"light_ground"`
		LightSurface2 float64           `yaml:"light_surface_2"`
		DarkGround    float64           `yaml:"dark_ground"`
		Band          string            `yaml:"band"`
		Footer        string            `yaml:"footer"`
	} `yaml:"colour"`

	Type struct {
		Heading         string  `yaml:"heading"`
		Body            string  `yaml:"body"`
		Figures         string  `yaml:"figures"`
		BodySize        int     `yaml:"body_size"`
		HeadingWeight   int     `yaml:"heading_weight"`
		HeadingTracking float64 `yaml:"heading_tracking"`
	} `yaml:"type"`

	Shape struct {
		Layer   int `yaml:"layer"`
		Control int `yaml:"control"`
		Small   int `yaml:"small"`
		Border  int `yaml:"border"`
	} `yaml:"shape"`

	Density    string `yaml:"density"`
	Motion     string `yaml:"motion"`
	Material   string `yaml:"material"`
	Navigation string `yaml:"navigation"`
	Masthead   string `yaml:"masthead"`
	Texture    string `yaml:"texture"`
	States     string `yaml:"states"`
	Units      string `yaml:"units"`
	Dark       *bool  `yaml:"dark"`

	Motif          string   `yaml:"motif"`
	SectionColours []string `yaml:"section_colours"`
	LineColours    []string `yaml:"line_colours"`
}

// FollowsDark says whether apps on the pack follow the device into dark
// mode. It is true unless the pack sets dark: false. Sites stay light
// whatever the pack says, by the owner's decision.
func (v V2) FollowsDark() bool { return v.Dark == nil || *v.Dark }

// Info is the part of a version 2 pack that a version 1 reader knows.
func (v V2) Info() Info {
	return Info{
		Contract: v.Contract, Name: v.Name, Organisation: v.Organisation, ShortName: v.ShortName,
		Motif: v.Motif, HeadingFont: v.Type.Heading, SectionColours: v.SectionColours, LineColours: v.LineColours,
	}
}

// ContractOf reads only the contract field of a brand.yaml: 0 for a
// version 1 pack, which has none.
func ContractOf(b []byte) (int, error) {
	var c struct {
		Contract int `yaml:"contract"`
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		return 0, err
	}
	return c.Contract, nil
}

// ParseV2 reads a version 2 brand.yaml, refusing a field it does not name,
// so that a misspelt field is an error rather than ignored.
func ParseV2(b []byte) (V2, error) {
	var v V2
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&v); err != nil && err != io.EOF {
		return v, err
	}
	if v.Contract != 2 {
		return v, fmt.Errorf("contract is %d, not 2", v.Contract)
	}
	return v, nil
}
