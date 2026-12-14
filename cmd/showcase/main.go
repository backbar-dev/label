// Command showcase serves the local, synthetic Label design trial on loopback.
// It is a development viewer, not a production app or an accepted pack catalogue.
package main

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	brands "github.com/backbar-dev/label"
)

//go:embed assets/*
var assets embed.FS

type pack struct {
	Name, Title, Intent, Status            string
	Material, Navigation, Texture, Density string
}

var candidates = []pack{
	{Name: "sailcloth", Title: "Sailcloth", Intent: "Members find events and plan their first visit."},
	{Name: "chartroom", Title: "Chartroom", Intent: "Staff review requests and decide what happens next."},
	{Name: "helm", Title: "Helm", Intent: "Operators inspect measurements, checks and activity records."},
	{Name: "harbour-glass", Title: "Harbour Glass", Intent: "Members compare sessions and plan bookings.", Status: "Experimental · cheap-device measurement pending"},
	{Name: "drydock", Title: "Drydock", Intent: "Equipment teams identify parts and work through inspections.", Status: "New design candidate · usability trial pending"},
	{Name: "atlas", Title: "Atlas", Intent: "Readers find articles, reports and reference material.", Status: "New design candidate · usability trial pending"},
}

// symbolGroup is a heading and the symbols under it, in the order ui/SYMBOLS.md lists them.
type symbolGroup struct {
	Title string
	IDs   []string
}

type tileSample struct {
	N       int
	Letters string
	Name    string
}

// tileSamples are the six tiles with two letters each, from the club's own fiction.
var tileSamples = []tileSample{
	{1, "Rr", "Race results"}, {2, "Bb", "Boat bookings"}, {3, "Cn", "Club noticeboard"},
	{4, "Rv", "Regatta volunteers"}, {5, "Mr", "Member register"}, {6, "Sl", "Shed log"},
}

// sceneSample is the words that go with one scene on the scenes page, from the
// club's own fiction. A scene with no entry here is still shown, with no panel text.
type sceneSample struct {
	Name, Label, Heading, Body, Action string
}

var sceneSamples = map[string]sceneSample{
	"suspended": {
		Label:   "A person waits at a rope across a doorway, and their pass sits on an open drawer",
		Heading: "Pause a membership",
		Body:    "Pausing the membership of Amira Haddad keeps her details and her pass. The pass opens the clubhouse gate again once the membership resumes.",
		Action:  "Pause membership",
	},
	"invitation": {
		Label: "A letter leans out of a pigeonhole, and a named pass hangs on a hook beside the pigeonholes",
	},
	"passkey-setup": {
		Label: "A slip with a six-part code lies under a desk lamp, and a laptop holds a key",
	},
	"break-glass": {
		Label: "A key hangs in a glass-fronted box with a hammer on a chain, and a dashed line runs along the floor to one door",
	},
	"stations": {
		Label: "Five stops along one corridor: a pass shown at a reader, a gate, a door, a team room and a row of lockers",
	},
	"suspended-vignette": {
		Label: "A person waits at a rope across a doorway, and their pass sits on an open drawer",
	},
	"stations-vignette": {
		Label: "Five stops along one corridor: a pass shown at a reader, a gate, a door, a team room and a row of lockers",
	},
	"invitation-spot":    {Label: "An envelope with a small named pass"},
	"break-glass-spot":   {Label: "A key in a glass-fronted box, with its hammer"},
	"passkey-setup-spot": {Label: "A slip with a six-part code, and a laptop that holds a key"},
}

// sceneView is one scene on the scenes page.
type sceneView struct {
	sceneSample
}

func sceneViews() []sceneView {
	var out []sceneView
	for _, n := range brands.SceneNames("backbar") {
		s := sceneSamples[n]
		s.Name = n
		if s.Heading == "" {
			s.Heading = n
		}
		out = append(out, sceneView{s})
	}
	return out
}

// symbolGroups lists the sheet's symbols by what they stand for. A symbol that
// no group names is shown last, so that a new one cannot be missed.
func symbolGroups() []symbolGroup {
	groups := []symbolGroup{
		{"Who can hold access", strings.Fields("organisation list person people guests network card team app sysadmin")},
		{"Actions", strings.Fields("add remove edit search menu close settings sign-out back forward external copy download")},
		{"State and time", strings.Fields("lock unlock clock calendar alert check info blocked none passkey email device phone key")},
		{"Navigation of an admin tool", strings.Fields("home activity audit sessions")},
		{"Also drawn for Interlock", strings.Fields("apps person-add send feed")},
	}
	named := map[string]bool{}
	for _, g := range groups {
		for _, id := range g.IDs {
			named[id] = true
		}
	}
	var rest []string
	for _, m := range regexp.MustCompile(`id="bb-sym-([a-z0-9-]+)"`).FindAllStringSubmatch(string(brands.Symbols()), -1) {
		if !named[m[1]] {
			rest = append(rest, m[1])
		}
	}
	if len(rest) > 0 {
		groups = append(groups, symbolGroup{"Other", rest})
	}
	return groups
}

func catalogue() ([]pack, error) {
	out := append([]pack(nil), candidates...)
	for i := range out {
		b, err := fs.ReadFile(brands.Files(), "brands/"+out[i].Name+"/brand.yaml")
		if err != nil {
			return nil, err
		}
		v, err := brands.ParseV2(b)
		if err != nil {
			return nil, err
		}
		out[i].Material, out[i].Navigation, out[i].Texture, out[i].Density = v.Material, v.Navigation, v.Texture, v.Density
		if out[i].Status == "" {
			out[i].Status = "Existing pack · this composition is under review"
		}
	}
	return out, nil
}

func handler() (http.Handler, error) {
	packs, err := catalogue()
	if err != nil {
		return nil, err
	}
	t, err := template.New("index.html").Funcs(template.FuncMap{
		// The symbol sheet, inlined once in the page frame (ui/SYMBOLS.md).
		"sprite": func() template.HTML { return template.HTML(brands.Symbols()) },
		// One of the Backbar pack's scenes as inline SVG, decorative when the label is empty.
		"scene": func(name, label string) (template.HTML, error) {
			b, ok := brands.Scene("backbar", name, label)
			if !ok {
				return "", fmt.Errorf("no scene named %q", name)
			}
			return template.HTML(b), nil
		},
	}).ParseFS(assets, "assets/index.html", "assets/scenes.html", "assets/specimen.html", "assets/controls.html", "assets/symbols.html", "assets/illustrations.html")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	sub, _ := fs.Sub(assets, "assets")
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(sub))))
	mux.Handle("/label/", http.StripPrefix("/label/", http.FileServer(http.FS(brands.Files()))))
	// The controls page also offers Backbar, the pack its controls were drawn for,
	// and opens on it. The other pages keep the six candidates.
	backbar := pack{Name: "backbar", Title: "Backbar", Intent: "Operators administer who can reach what."}
	cpacks := append([]pack{backbar}, packs...)
	var chooseFrom func(r *http.Request, list []pack, def string) (pack, string, bool)
	choose := func(r *http.Request) (pack, string, bool) {
		return chooseFrom(r, packs, "sailcloth")
	}
	chooseFrom = func(r *http.Request, list []pack, def string) (pack, string, bool) {
		name := r.URL.Query().Get("pack")
		if name == "" {
			name = def
		}
		theme := r.URL.Query().Get("theme")
		if theme == "" {
			theme = "system"
		}
		if theme != "system" && theme != "light" && theme != "dark" {
			return pack{}, "", false
		}
		for _, p := range list {
			if p.Name == name {
				return p, theme, true
			}
		}
		return pack{}, "", false
	}
	mux.HandleFunc("/pack.css", func(w http.ResponseWriter, r *http.Request) {
		p, theme, ok := chooseFrom(r, cpacks, "sailcloth")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		b, err := fs.ReadFile(brands.Files(), "brands/"+p.Name+"/brand.css")
		if err != nil {
			http.Error(w, "Pack unavailable", 500)
			return
		}
		css := string(b)
		// The trial can force dark mode on a light device. Pack sources stay intact;
		// only their one dark media condition changes for this preview response.
		if theme == "dark" {
			css = strings.Replace(css, "@media (prefers-color-scheme: dark)", "@media all", 1)
		}
		// The preview URL lives at the root; preserve the shared font import target.
		css = strings.ReplaceAll(css, "../fonts/fonts.css", "/label/brands/fonts/fonts.css")
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(css))
	})
	mux.HandleFunc("/specimen", func(w http.ResponseWriter, r *http.Request) {
		p, theme, ok := choose(r)
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.ExecuteTemplate(w, "specimen", struct {
			Packs   []pack
			Current pack
			Theme   string
		}{packs, p, theme}); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("/controls", func(w http.ResponseWriter, r *http.Request) {
		p, theme, ok := chooseFrom(r, cpacks, "backbar")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.ExecuteTemplate(w, "controls", struct {
			Packs   []pack
			Current pack
			Theme   string
		}{cpacks, p, theme}); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("/symbols", func(w http.ResponseWriter, r *http.Request) {
		p, theme, ok := chooseFrom(r, cpacks, "backbar")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.ExecuteTemplate(w, "symbols", struct {
			Packs   []pack
			Current pack
			Theme   string
			Groups  []symbolGroup
			Tiles   []tileSample
		}{cpacks, p, theme, symbolGroups(), tileSamples}); err != nil {
			log.Print(err)
		}
	})
	// The Backbar pack's scene palette. Forced dark changes the one dark media
	// condition, as pack.css does, so that the night colours follow the page.
	mux.HandleFunc("/scene-palette.css", func(w http.ResponseWriter, r *http.Request) {
		_, theme, ok := chooseFrom(r, cpacks, "backbar")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		css, err := fs.ReadFile(brands.Files(), "brands/backbar/illustrations/palette.css")
		if err != nil {
			http.Error(w, "Palette unavailable", 500)
			return
		}
		out := string(css)
		if theme == "dark" {
			out = strings.Replace(out, "@media (prefers-color-scheme: dark)", "@media all", 1)
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(out))
	})
	// The pack's light and dark tokens, and the scene palette's day and night
	// values, each scoped to a class, so that one page can show both whatever
	// the device is set to. The scene rules repeat :root to outrank the
	// palette's own night rule.
	mux.HandleFunc("/scene-panels.css", func(w http.ResponseWriter, r *http.Request) {
		p, _, ok := chooseFrom(r, cpacks, "backbar")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		b, err := fs.ReadFile(brands.Files(), "brands/"+p.Name+"/brand.css")
		if err != nil {
			http.Error(w, "Pack unavailable", 500)
			return
		}
		css := string(b)
		cut := strings.Index(css, "@media (prefers-color-scheme: dark)")
		if cut < 0 {
			http.Error(w, "Pack has no dark block", 500)
			return
		}
		pal, err := brands.ScenePaletteOf("backbar")
		if err != nil {
			http.Error(w, "Palette unavailable", 500)
			return
		}
		decls := regexp.MustCompile(`(?m)^\s*(--brand-[a-z0-9-]+: [^;]+;)`)
		var out strings.Builder
		for _, c := range []struct{ class, block string }{{"sc-day", css[:cut]}, {"sc-night", css[cut:]}} {
			out.WriteString("." + c.class + " {")
			for _, m := range decls.FindAllStringSubmatch(c.block, -1) {
				out.WriteString(" " + m[1])
			}
			out.WriteString(" }\n")
			out.WriteString(":root:root:root .bb-ui ." + c.class + " .bb-scene {")
			for _, r := range pal.Roles {
				v := r.Day
				if c.class == "sc-night" {
					v = r.Night
				}
				out.WriteString(" --bb-scene-" + r.Name + ": " + v + ";")
			}
			out.WriteString(" }\n")
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(out.String()))
	})
	mux.HandleFunc("/illustrations", func(w http.ResponseWriter, r *http.Request) {
		p, theme, ok := chooseFrom(r, cpacks, "backbar")
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.ExecuteTemplate(w, "illustrations", struct {
			Packs   []pack
			Current pack
			Theme   string
			Scenes  []sceneView
			Panels  []string
		}{cpacks, p, theme, sceneViews(), []string{"day", "night"}}); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		p, theme, ok := choose(r)
		if !ok {
			http.Error(w, "Unknown appearance", http.StatusBadRequest)
			return
		}
		view := r.URL.Query().Get("view")
		if view == "" {
			view = "overview"
		}
		// The native pack picker can leave Atlas's library without JavaScript.
		if view == "workspace" && p.Name != "atlas" {
			view = "overview"
		}
		if view != "overview" && view != "detail" && !(p.Name == "atlas" && view == "workspace") {
			http.Error(w, "Unknown example screen", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.Execute(w, struct {
			Packs   []pack
			Current pack
			Theme   string
			View    string
		}{packs, p, theme, view}); err != nil {
			log.Print(err)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	}), nil
}

func main() {
	port := flag.Int("port", 8768, "local preview port (loopback only)")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}
	h, err := handler()
	if err != nil {
		log.Fatal(err)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("Label design trial: http://%s/ (synthetic examples)", addr)
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}
