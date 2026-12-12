// Package contract checks a brand pack, and a module of packs, against the
// rules in CONTRACT.md. The kit's own packs pass it in this repository's
// tests, and an organisation that keeps its pack in its own repository
// runs the same checks from a test of its own:
//
//	func TestContract(t *testing.T) {
//		for _, p := range contract.Module(os.DirFS(".")) {
//			t.Error(p)
//		}
//	}
//
// The static site template and the app template read a pack only through
// the files the contract names, so a pack that passes here works in both.
package contract

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	brands "github.com/backbar-dev/label"
	"gopkg.in/yaml.v3"
)

// Version is the newest version of the contract. Version 1 packs, which
// have no contract field in brand.yaml, are still checked exactly as
// before; a pack opts in to version 2 with contract: 2. A pack module meets
// the contract of the vps-site-brands release its own go.mod requires.
const Version = 2

// Problem is one way a pack or a module breaks the contract.
type Problem struct {
	// Pack is the pack's name, or "" for a problem with the module itself.
	Pack string
	// File is the file at fault, relative to the module root.
	File    string
	Message string
}

func (p Problem) String() string {
	if p.File == "" {
		return p.Message
	}
	return p.File + ": " + p.Message
}

// MinText is the contrast every text colour keeps against its background.
const MinText = 4.5

// MinSection is the contrast every section colour keeps against white. The
// colours are bars and borders, never text, so the floor is below WCAG's
// 3:1 for non-text; a bright yellow bar is about 1.8:1.
const MinSection = 1.6

// Motifs are the header patterns a pack may choose.
var Motifs = []string{"pinstripes", "dots", "plain"}

// ColourTokens are the colours every pack sets in its light block, each as
// #rrggbb.
var ColourTokens = []string{
	"brand-accent", "brand-accent-ink", "brand-ground", "brand-surface",
	"brand-ink", "brand-muted", "brand-rule", "brand-band", "brand-band-ink",
	"brand-band-deep", "brand-footer", "brand-footer-ink", "brand-highlight",
	"brand-accent-tint", "brand-accent-tint-ink",
}

// OtherTokens are the settings every pack sets that are not plain colours:
// fonts, the line under the header, the motif and the home page's wash.
var OtherTokens = []string{
	"brand-font-body", "brand-font-heading", "brand-line", "brand-motif", "brand-hero-wash",
}

// TextPairs are the text and background tokens that must keep MinText, in
// light and in dark.
var TextPairs = [][2]string{
	{"brand-ink", "brand-ground"},
	{"brand-ink", "brand-surface"},
	{"brand-muted", "brand-ground"},
	{"brand-muted", "brand-surface"},
	{"brand-accent", "brand-surface"},
	{"brand-accent", "brand-ground"},
	{"brand-accent-ink", "brand-accent"},
	{"brand-band-ink", "brand-band"},
	{"brand-band-ink", "brand-band-deep"},
	{"brand-footer-ink", "brand-footer"},
	{"brand-accent-tint-ink", "brand-accent-tint"},
}

// DarkQuery is the media query that opens a pack's dark block, and
// DarkSelector the only selector allowed inside it, so that a site or app
// shows dark colours only when it sets data-brand-dark on :root.
const (
	DarkQuery    = "@media (prefers-color-scheme: dark)"
	DarkSelector = ":root[data-brand-dark]"
)

// FontImport is the only @import a brand.css may hold: the kit's shared
// fonts, which a site links and an app copies instead.
const FontImport = `@import url("../fonts/fonts.css");`

// Reserved are folder names under brands/ that are never packs.
var Reserved = []string{"fonts", "status"}

// maxSVG is the largest logo or icon a pack may hold, in bytes.
const maxSVG = 100 << 10

// FontDir is the folder in a pack that holds the pack's own fonts, beside
// brand.css. MaxFont caps each font file and MaxFonts all of them, in
// bytes: a Latin subset of a variable font is well under the first.
const (
	FontDir  = "fonts"
	MaxFont  = 300 << 10
	MaxFonts = 1 << 20
)

// woff2Magic opens every WOFF2 file.
var woff2Magic = []byte("wOF2")

var (
	nameRe    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	hexRe     = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	declRe    = regexp.MustCompile(`--([a-z0-9-]+)\s*:\s*([^;]+);`)
	importRe  = regexp.MustCompile(`@import[^;]*;`)
	urlRe     = regexp.MustCompile(`(?i)url\(`)
	extRefRe  = regexp.MustCompile(`(?i)(https?:)?//[a-z0-9]`)
	svgBadRe  = regexp.MustCompile(`(?i)<script|<foreignobject|\son[a-z]+\s*=|javascript:|<!entity`)
	svgHrefRe = regexp.MustCompile(`(?i)(xlink:)?href\s*=\s*["']([^"']*)["']`)
	viewBoxRe = regexp.MustCompile(`viewBox="\s*0\s+0\s+([0-9.]+)\s+([0-9.]+)\s*"`)
	faceRe    = regexp.MustCompile(`(?s)@font-face\s*\{([^}]*)\}`)
	familyRe  = regexp.MustCompile(`font-family:\s*"([^"]+)"`)
	faceURLRe = regexp.MustCompile(`url\(\s*(["']?)([^"')]*)(["']?)\s*\)`)
	weightRe  = regexp.MustCompile(`font-weight:\s*([0-9]+(?:\s+[0-9]+)?)\s*;`)
	styleRe   = regexp.MustCompile(`font-style:\s*([a-z]+)\s*;`)
	fontURLRe = regexp.MustCompile(`^fonts/[A-Za-z0-9][A-Za-z0-9._-]*\.woff2$`)
	fontFile  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.(woff2|txt)$`)
	familyOK  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 -]{0,39}$`)
)

// FontFace is one @font-face rule in a pack's brand.css, for a font the
// pack ships in its fonts folder.
type FontFace struct {
	Family string
	// File is the font's path in the pack, such as fonts/acme-sans.woff2.
	File   string
	Weight string
	Style  string
}

// FontFaces reads the @font-face rules in a pack's brand.css. A rule whose
// src is not one relative url() keeps an empty File; the contract refuses
// it.
func FontFaces(css string) []FontFace {
	var out []FontFace
	for _, m := range faceRe.FindAllStringSubmatch(stripComments(css), -1) {
		f := FontFace{Weight: "400", Style: "normal"}
		if x := familyRe.FindStringSubmatch(m[1]); x != nil {
			f.Family = x[1]
		}
		if urls := faceURLRe.FindAllStringSubmatch(m[1], -1); len(urls) == 1 {
			f.File = urls[0][2]
		}
		if x := weightRe.FindStringSubmatch(m[1]); x != nil {
			f.Weight = strings.Join(strings.Fields(x[1]), " ")
		}
		if x := styleRe.FindStringSubmatch(m[1]); x != nil {
			f.Style = x[1]
		}
		out = append(out, f)
	}
	return out
}

// FontLicences are the names a pack's licence file for a family may take,
// in its fonts folder: OFL-<family>.txt or LICENSE-<family>.txt, with the
// family in lower case and its spaces as hyphens.
func FontLicences(family string) []string {
	slug := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(family)), " ", "-")
	return []string{"OFL-" + slug + ".txt", "LICENSE-" + slug + ".txt"}
}

// FontLicence is the licence file a pack holds for a family, or "".
func FontLicence(fsys fs.FS, family string) string {
	for _, n := range FontLicences(family) {
		if b, err := fs.ReadFile(fsys, path.Join(FontDir, n)); err == nil && len(bytes.TrimSpace(b)) > 0 {
			return path.Join(FontDir, n)
		}
	}
	return ""
}

// HeadingFonts lists the font families the kit serves, from its own
// fonts.css. A pack's heading_font is one of them, or empty for the
// device's own fonts.
func HeadingFonts() []string {
	b, err := fs.ReadFile(brands.Files(), "brands/fonts/fonts.css")
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range regexp.MustCompile(`font-family:\s*"([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	sort.Strings(out)
	return out
}

// ReadInfo parses a pack's brand.yaml, refusing a field the contract does
// not name, so that a misspelt field is an error rather than ignored.
//
// A version 2 brand.yaml (contract: 2) is read in full with brands.ParseV2,
// and the fields it shares with version 1 are returned.
func ReadInfo(b []byte) (brands.Info, error) {
	if c, err := brands.ContractOf(b); err == nil && c == 2 {
		v, err := brands.ParseV2(b)
		return v.Info(), err
	}
	var i brands.Info
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&i); err != nil && err != io.EOF {
		return i, err
	}
	return i, nil
}

// Names lists the pack folders under brands/ in a module, in order,
// leaving out the reserved folders.
func Names(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, "brands")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && !contains(Reserved, e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// Module checks a pack module: a repository, other than vps-site-brands,
// that holds one or more packs under brands/. fsys is the module's root.
func Module(fsys fs.FS) []Problem {
	var p []Problem
	add := func(file, format string, a ...any) {
		p = append(p, Problem{File: file, Message: fmt.Sprintf(format, a...)})
	}
	if b, err := fs.ReadFile(fsys, "go.mod"); err != nil {
		add("go.mod", "is missing. A pack module is a Go module: run go mod init with the repository's path, such as github.com/your-org/site-brand.")
	} else if !regexp.MustCompile(`(?m)^module\s+\S+`).Match(b) {
		add("go.mod", "has no module line.")
	}
	if b, err := fs.ReadFile(fsys, "hugo.toml"); err != nil {
		add("hugo.toml", "is missing. Copy it from CONTRACT.md: it mounts brands/ at assets/brands so that a static site can read the pack.")
	} else {
		for _, problem := range checkMounts(string(b)) {
			add("hugo.toml", "%s", problem)
		}
	}
	for _, dir := range Reserved {
		if fi, err := fs.Stat(fsys, path.Join("brands", dir)); err == nil && fi.IsDir() {
			add("brands/"+dir, "must not exist in a pack module. The fonts and the status colours come from vps-site-brands, and a second copy would replace them on every site that imports this module.")
		}
	}
	if fi, err := fs.Stat(fsys, "status"); err == nil && fi.IsDir() {
		add("status", "must not exist in a pack module. The status colours come from vps-site-brands.")
	}
	names, err := Names(fsys)
	if err != nil || len(names) == 0 {
		add("brands", "holds no pack. Each pack is a folder brands/<name>/; copy brands/example/ from vps-site-brands to start.")
		return p
	}
	kit := brands.Names()
	for _, n := range names {
		if contains(kit, n) {
			p = append(p, Problem{Pack: n, File: "brands/" + n, Message: fmt.Sprintf("is the name of a pack in vps-site-brands (%s). Choose another name, such as your organisation's short name in lower case, so that the two packs never replace each other.", strings.Join(kit, ", "))})
			continue
		}
		sub, err := fs.Sub(fsys, path.Join("brands", n))
		if err != nil {
			add("brands/"+n, "%v", err)
			continue
		}
		for _, q := range Pack(sub, n) {
			q.File = path.Join("brands", n, q.File)
			p = append(p, q)
		}
	}
	return p
}

// checkMounts confirms that hugo.toml mounts brands at assets/brands and
// mounts nothing else, without a TOML library: one [[module.mounts]] block
// with source "brands" and target "assets/brands".
func checkMounts(toml string) []string {
	blocks := strings.Split(toml, "[[module.mounts]]")
	var found bool
	var p []string
	kv := regexp.MustCompile(`(?m)^\s*(source|target)\s*=\s*"([^"]*)"`)
	for _, b := range blocks[1:] {
		if i := strings.Index(b, "[["); i >= 0 {
			b = b[:i]
		}
		m := map[string]string{}
		for _, x := range kv.FindAllStringSubmatch(b, -1) {
			m[x[1]] = x[2]
		}
		if m["source"] == "brands" && m["target"] == "assets/brands" {
			found = true
		} else {
			p = append(p, fmt.Sprintf("mounts %q at %q. A pack module mounts brands at assets/brands and nothing else.", m["source"], m["target"]))
		}
	}
	if !found {
		p = append(p, `does not mount brands at assets/brands. It needs a [[module.mounts]] block with source = "brands" and target = "assets/brands".`)
	}
	return p
}

// Pack checks one pack. fsys is the pack's own folder, and name the name
// the folder has.
func Pack(fsys fs.FS, name string) []Problem {
	var p []Problem
	add := func(file, format string, a ...any) {
		p = append(p, Problem{Pack: name, File: file, Message: fmt.Sprintf(format, a...)})
	}
	if !nameRe.MatchString(name) || contains(Reserved, name) {
		add("", "%q is not a pack name. A pack name is lower-case letters, digits and hyphens, starts with a letter, and is not fonts or status.", name)
		return p
	}
	for _, f := range brands.Required {
		if _, err := fs.Stat(fsys, f); err != nil {
			add(f, "is missing. Every pack holds %s.", strings.Join(brands.Required, ", "))
		}
	}

	var info brands.Info
	if b, err := fs.ReadFile(fsys, "brand.yaml"); err == nil {
		info, err = ReadInfo(b)
		if err != nil {
			add("brand.yaml", "%v", err)
		} else {
			p = append(p, checkInfo(info, name)...)
		}
	}

	var faces []FontFace
	if b, err := fs.ReadFile(fsys, "brand.css"); err == nil {
		p = append(p, checkCSS(string(b), info, name)...)
		faces = FontFaces(string(b))
	}
	p = append(p, checkFonts(fsys, faces, name)...)
	switch info.Contract {
	case 0:
	case 2:
		b, _ := fs.ReadFile(fsys, "brand.yaml")
		p = append(p, packV2(fsys, name, b, faces)...)
	default:
		add("brand.yaml", "contract is %d. Leave it out for a version 1 pack, or set it to 2.", info.Contract)
	}
	if info.HeadingFont != "" {
		own := false
		for _, f := range faces {
			own = own || f.Family == info.HeadingFont
		}
		if !own && !contains(HeadingFonts(), info.HeadingFont) {
			add("brand.yaml", "heading_font is %q, which neither vps-site-brands nor this pack serves. Use one of %s, add the font to the pack's fonts folder with an @font-face rule in brand.css, or leave it empty for the device's own fonts.", info.HeadingFont, strings.Join(HeadingFonts(), ", "))
		}
	}

	for _, f := range append(append([]string{}, brands.Required[2:]...), brands.Optional...) {
		if b, err := fs.ReadFile(fsys, f); err == nil {
			for _, msg := range checkSVG(b, f == "icon.svg") {
				add(f, "%s", msg)
			}
		}
	}
	return p
}

func checkInfo(info brands.Info, name string) []Problem {
	var p []Problem
	add := func(format string, a ...any) {
		p = append(p, Problem{Pack: name, File: "brand.yaml", Message: fmt.Sprintf(format, a...)})
	}
	if info.Name != name {
		add("name is %q, but the folder is %q. The two must match.", info.Name, name)
	}
	for field, v := range map[string]string{"organisation": info.Organisation, "short_name": info.ShortName} {
		if len(v) > 80 || strings.ContainsAny(v, "\n<>{}\"\\") {
			add("%s must be one line of at most 80 characters, without quotes, braces, angle brackets or backslashes.", field)
		}
	}
	if !contains(Motifs, info.Motif) {
		add("motif is %q. It must be one of %s.", info.Motif, strings.Join(Motifs, ", "))
	}
	if len(info.SectionColours) == 0 {
		add("section_colours is empty. List at least three colours, in the order sections take them.")
	}
	if len(info.LineColours) == 0 {
		add("line_colours is empty. List at least one colour for the line under the header.")
	}
	for _, c := range append(append([]string{}, info.SectionColours...), info.LineColours...) {
		if !hexRe.MatchString(c) {
			add("colour %q is not written as #rrggbb in lower case.", c)
		}
	}
	for _, c := range info.SectionColours {
		if hexRe.MatchString(c) {
			if r := Contrast(c, "#ffffff"); r < MinSection {
				add("section colour %s is %.2f:1 against white, below %.1f:1, and too faint even as a bar. Choose a deeper shade.", c, r, MinSection)
			}
		}
	}
	return p
}

// Blocks splits a brand.css into its light settings and its dark settings,
// with the dark ones laid over the light. It reports a dark block that a
// device could switch on without the site or app asking for it.
func Blocks(css string) (light, dark map[string]string, problems []string) {
	lightSrc, darkSrc, hasDark := strings.Cut(css, DarkQuery)
	light = decls(lightSrc)
	dark = map[string]string{}
	for k, v := range light {
		dark[k] = v
	}
	if !hasDark {
		problems = append(problems, fmt.Sprintf("has no dark block. Add %s { %s { … } } with the dark colours.", DarkQuery, DarkSelector))
		return light, dark, problems
	}
	body := strings.TrimSpace(darkSrc)
	if !strings.HasPrefix(body, "{") {
		problems = append(problems, "the dark block does not open with a brace after the media query.")
		return light, dark, problems
	}
	inner := strings.TrimSpace(body[1:])
	if !strings.HasPrefix(inner, DarkSelector) {
		problems = append(problems, fmt.Sprintf("the dark block must select %s only, so that a site or app turns dark colours on by choice. Without the attribute, a pack stays light on every device.", DarkSelector))
	}
	if strings.Count(darkSrc, "{") != 2 {
		problems = append(problems, fmt.Sprintf("the dark block must hold exactly one rule, %s, and must come last in the file.", DarkSelector))
	}
	for k, v := range decls(darkSrc) {
		dark[k] = v
	}
	return light, dark, problems
}

func decls(src string) map[string]string {
	m := map[string]string{}
	for _, v := range declRe.FindAllStringSubmatch(src, -1) {
		m[v[1]] = strings.Join(strings.Fields(v[2]), " ")
	}
	return m
}

func checkCSS(css string, info brands.Info, name string) []Problem {
	var p []Problem
	add := func(format string, a ...any) {
		p = append(p, Problem{Pack: name, File: "brand.css", Message: fmt.Sprintf(format, a...)})
	}
	for _, imp := range importRe.FindAllString(css, -1) {
		if imp != FontImport {
			add("holds %s. The only import allowed is %s; a pack loads nothing from another site.", imp, FontImport)
		}
	}
	rest := faceRe.ReplaceAllString(stripComments(strings.ReplaceAll(css, FontImport, "")), "")
	if urlRe.MatchString(rest) {
		add("holds url(…) outside an @font-face rule. A pack refers to no other file and no other site; logos are the pack's SVG files.")
	}
	if light, _, _ := strings.Cut(css, DarkQuery); len(faceRe.FindAllString(light, -1)) != len(faceRe.FindAllString(css, -1)) {
		add("has an @font-face rule inside the dark block. Put every @font-face rule before it.")
	}
	if extRefRe.MatchString(stripComments(rest)) {
		add("refers to another site. A pack loads nothing from another site.")
	}
	if strings.Contains(css, "--status-") {
		add("sets a --status- colour. The important and emergency colours are fixed in vps-site-brands for every pack, and no pack sets them.")
	}
	light, dark, problems := Blocks(css)
	for _, msg := range problems {
		add("%s", msg)
	}
	for _, t := range ColourTokens {
		v, ok := light[t]
		switch {
		case !ok:
			add("--%s is not set in the light block.", t)
		case !hexRe.MatchString(v):
			add("--%s is %q. It must be #rrggbb in lower case.", t, v)
		}
		if dv, ok := dark[t]; ok && !hexRe.MatchString(dv) {
			add("--%s is %q in the dark block. It must be #rrggbb in lower case.", t, dv)
		}
	}
	for _, t := range OtherTokens {
		if _, ok := light[t]; !ok {
			add("--%s is not set in the light block.", t)
		}
	}
	for mode, m := range map[string]map[string]string{"light": light, "dark": dark} {
		for _, pair := range TextPairs {
			fg, bg := m[pair[0]], m[pair[1]]
			if !hexRe.MatchString(fg) || !hexRe.MatchString(bg) {
				continue
			}
			if c := Contrast(fg, bg); c < MinText {
				add("in %s, --%s %s on --%s %s is %.2f:1, below %.1f:1. Darken or lighten one of them.", mode, pair[0], fg, pair[1], bg, c, MinText)
			}
		}
	}
	if info.HeadingFont != "" && !strings.Contains(light["brand-font-heading"], `"`+info.HeadingFont+`"`) {
		add("--brand-font-heading does not name %q, the heading_font in brand.yaml.", info.HeadingFont)
	}
	// The app template builds its palette from the accent, the highlight
	// and two more section colours.
	others := 0
	for _, c := range info.SectionColours {
		if c != light["brand-accent"] && c != light["brand-highlight"] {
			others++
		}
	}
	if len(info.SectionColours) > 0 && others < 2 {
		p = append(p, Problem{Pack: name, File: "brand.yaml", Message: "section_colours needs at least two colours besides --brand-accent and --brand-highlight, which an app uses for its accents."})
	}
	return p
}

// checkFonts checks the pack's own fonts: each @font-face rule names one
// font file in the fonts folder, every file there is used, each family
// has its licence, and each file is a WOFF2 file within the size cap.
func checkFonts(fsys fs.FS, faces []FontFace, name string) []Problem {
	var p []Problem
	add := func(file, format string, a ...any) {
		p = append(p, Problem{Pack: name, File: file, Message: fmt.Sprintf(format, a...)})
	}
	used := map[string]bool{}
	families := map[string]bool{}
	kit := HeadingFonts()
	for _, f := range faces {
		switch {
		case f.Family == "":
			add("brand.css", "has an @font-face rule without font-family \"…\".")
			continue
		case !familyOK.MatchString(f.Family):
			add("brand.css", "font-family %q must be letters, digits, spaces and hyphens, at most 40 characters.", f.Family)
		case contains(kit, f.Family):
			add("brand.css", "declares %q, which vps-site-brands already serves. Name the kit's font in brand.yaml instead of shipping a copy, or give the pack's own font a different family name.", f.Family)
		}
		families[f.Family] = true
		if !fontURLRe.MatchString(f.File) {
			add("brand.css", "the @font-face rule for %q must have one src, url(\"fonts/<file>.woff2\") format(\"woff2\"), naming a file in the pack's own fonts folder.", f.Family)
			continue
		}
		used[f.File] = true
		if _, err := fs.Stat(fsys, f.File); err != nil {
			add("brand.css", "names %s for %q, which the pack does not hold.", f.File, f.Family)
		}
	}
	for fam := range families {
		if FontLicence(fsys, fam) == "" {
			add(FontDir, "has no licence for %q. Add %s with the font's licence, such as the SIL Open Font License, beside the font.", fam, strings.Join(FontLicences(fam), " or "))
		}
	}
	entries, err := fs.ReadDir(fsys, FontDir)
	if err != nil {
		return p
	}
	total := 0
	for _, e := range entries {
		rel := path.Join(FontDir, e.Name())
		if e.IsDir() || !fontFile.MatchString(e.Name()) {
			add(rel, "is not allowed. The fonts folder holds only .woff2 font files and .txt licence files, with no folders.")
			continue
		}
		if !strings.HasSuffix(e.Name(), ".woff2") {
			continue
		}
		b, err := fs.ReadFile(fsys, rel)
		if err != nil {
			add(rel, "%v", err)
			continue
		}
		total += len(b)
		if !bytes.HasPrefix(b, woff2Magic) {
			add(rel, "is not a WOFF2 file. Convert the font to WOFF2 (for example, a Latin subset from Fontsource or google-webfonts-helper).")
		}
		if len(b) > MaxFont {
			add(rel, "is %d KB, over the %d KB cap. Use a Latin subset or fewer weights.", len(b)>>10, MaxFont>>10)
		}
		if !used[rel] {
			add(rel, "is not named by any @font-face rule in brand.css. Remove it, or add the rule.")
		}
	}
	if total > MaxFonts {
		add(FontDir, "holds %d KB of fonts, over the %d KB cap for a pack.", total>>10, MaxFonts>>10)
	}
	return p
}

func stripComments(css string) string {
	return regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(css, "")
}

func checkSVG(b []byte, square bool) []string {
	var p []string
	if len(b) > maxSVG {
		p = append(p, fmt.Sprintf("is %d KB. Keep a logo or icon under %d KB.", len(b)>>10, maxSVG>>10))
	}
	if svgBadRe.Match(b) {
		p = append(p, "holds a script, an event handler, an embedded page or an entity. A pack's SVG files are plain drawings.")
	}
	for _, m := range svgHrefRe.FindAllSubmatch(b, -1) {
		if !bytes.HasPrefix(m[2], []byte("#")) {
			p = append(p, fmt.Sprintf("links to %q. An SVG in a pack refers only to its own parts (#id), never to another file or site.", m[2]))
		}
	}
	d := xml.NewDecoder(bytes.NewReader(b))
	var root string
	for {
		tok, err := d.Token()
		if err != nil {
			if err != io.EOF {
				p = append(p, "is not well-formed XML: "+err.Error())
			}
			break
		}
		if se, ok := tok.(xml.StartElement); ok && root == "" {
			root = se.Name.Local
		}
	}
	if root != "" && root != "svg" {
		p = append(p, "does not start with an <svg> element.")
	}
	m := viewBoxRe.FindSubmatch(b)
	if m == nil {
		p = append(p, `has no viewBox="0 0 <width> <height>", which the layouts need to scale it.`)
	} else if square && string(m[1]) != string(m[2]) {
		p = append(p, "is not square. The icon's viewBox has the same width and height.")
	}
	return p
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Luminance is a #rrggbb colour's relative luminance, as WCAG defines it.
func Luminance(hex string) float64 {
	ch := func(i int) float64 {
		n, _ := strconv.ParseUint(hex[i:i+2], 16, 8)
		c := float64(n) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	// Each product is rounded on its own (no fused multiply-add) and the sum
	// snapped to a fixed grid, so that the ratio is the same on every
	// architecture; tokens/colour.go explains why.
	l := float64(0.2126*ch(1)) + float64(0.7152*ch(3)) + float64(0.0722*ch(5))
	return math.Round(l*1e12) / 1e12
}

// Contrast is the WCAG contrast ratio between two #rrggbb colours.
func Contrast(a, b string) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
