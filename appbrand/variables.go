package appbrand

import (
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
)

type variables map[string]string

var hexColour = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
var cssVarRe = regexp.MustCompile(`--(brand-[a-z0-9-]+):\s*([^;]+);`)

func (m variables) colour(key string) string {
	v := m["brand-"+key]
	if !hexColour.MatchString(v) {
		return ""
	}
	return strings.ToLower(v)
}

func packCSS(pack fs.FS) (variables, variables, error) {
	b, err := fs.ReadFile(pack, "brand.css")
	if err != nil {
		return nil, nil, err
	}
	block := func(src string) variables {
		m := variables{}
		for _, v := range cssVarRe.FindAllStringSubmatch(src, -1) {
			m[v[1]] = strings.Join(strings.Fields(v[2]), " ")
		}
		return m
	}
	light, dark, _ := strings.Cut(string(b), contract.DarkQuery)
	return block(light), block(dark), nil
}

func overlay(light, dark variables) variables {
	m := maps.Clone(light)
	maps.Copy(m, dark)
	return m
}

func bandTokens(m variables, toks []token) []token {
	if m == nil {
		v := map[string]string{}
		for _, t := range toks {
			v[t.Name] = t.Value
		}
		return []token{{"band", v["primary"]}, {"on-band", v["on-primary"]}, {"motif", "none"}, {"line", v["primary"]}}
	}
	return []token{{"band", m["brand-band"]}, {"on-band", m["brand-band-ink"]},
		{"motif", m["brand-motif"]}, {"line", m["brand-line"]}}
}

// packPalette reads the original five colours from the pack's site tokens.
func packPalette(info brands.Info, m variables) ([]string, error) {
	for _, n := range []string{"accent", "highlight", "footer"} {
		if m.colour(n) == "" {
			return nil, fmt.Errorf("pack %s: --brand-%s is not a #rrggbb colour", info.Name, n)
		}
	}
	main, hi := m.colour("accent"), m.colour("highlight")
	pal := []string{main, hi}
	for _, c := range info.SectionColours {
		c = strings.ToLower(c)
		if c != main && c != hi && len(pal) < 4 {
			pal = append(pal, c)
		}
	}
	if len(pal) < 4 {
		return nil, fmt.Errorf("pack %s: needs two section colours besides its main colour and highlight", info.Name)
	}
	return append(pal, m.colour("footer")), nil
}
