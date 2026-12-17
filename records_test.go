package brands_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestRecordLayout(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{define "bb-record-content"}}<h2>{{.}}</h2>{{end}}{{define "bb-record-tools"}}<form></form>{{end}}{{define "bb-record-secondary"}}<span>{{.BackLabel}}</span>{{end}}`))
	template.Must(page.ParseFS(brands.Files(), "ui/_records.html", "ui/_record-rows.html"))
	row := map[string]any{"URL": "/?record=06", "Current": true, "Title": "A & B", "Marker": "06", "Summary": "East", "Meta": "8"}
	data := map[string]any{"Rows": []any{row}, "Detail": "<draft>", "BackURL": "/?q=east", "BackLabel": "Return", "Empty": "None"}
	render := func(name string) string {
		t.Helper()
		var b bytes.Buffer
		if err := page.ExecuteTemplate(&b, name, data); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	html := render("bb-records")
	for _, want := range []string{`data-open`, `<form></form>`, `<span>Return</span>`, `href="/?q=east"`, `href="/?record=06" aria-current="true"`, `A &amp; B`, `<h2>&lt;draft&gt;</h2>`, render("_record-rows.html")} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	data["Detail"] = nil
	if strings.Contains(render("bb-records"), "aria-current") {
		t.Error("returning to the list left a record highlighted")
	}
	data["Rows"] = nil
	empty := render("bb-records")
	if strings.Contains(empty, "data-open") || strings.Contains(empty, "<a ") || !strings.Contains(empty, `class="bb-empty">None`) {
		t.Fatal(empty)
	}
}

func TestRecordEditor(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{define "bb-record-form"}}<form>{{template "bb-save-actions" .}}</form>{{end}}`))
	template.Must(page.ParseFS(brands.Files(), "ui/_record*.html"))
	for _, saved := range []bool{false, true} {
		data := map[string]any{"Detail": map[string]any{"Title": "Session 06", "Marker": "06", "Saved": saved, "Confirmation": "<saved>", "SubmitLabel": "Update", "Unconfirmed": "Check outcome"}, "BackURL": "/list", "BackLabel": "Return"}
		var b bytes.Buffer
		if err := page.ExecuteTemplate(&b, "bb-records", data); err != nil {
			t.Fatal(err)
		}
		html := b.String()
		if !strings.Contains(html, `href="/list"`) || !strings.Contains(html, "Session 06") {
			t.Fatal(html)
		}
		for _, part := range []string{`<form>`, `>Update</button>`, `role="alert" hidden>Check outcome`} {
			if strings.Contains(html, part) == saved {
				t.Errorf("unexpected edit state for %s in %s", part, html)
			}
		}
		if strings.Contains(html, `role="status" tabindex="-1">&lt;saved&gt;`) != saved {
			t.Fatal(html)
		}
	}
}

func TestSavedValues(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{define "bb-record-form"}}<form></form>{{end}}{{define "bb-saved-values"}}<p>{{.Caption}}</p>{{end}}`))
	template.Must(page.ParseFS(brands.Files(), "ui/_record*.html"))
	for _, saved := range []bool{false, true} {
		detail := map[string]any{"Saved": saved, "Confirmation": "Saved", "Caption": "A & <B>"}
		var b bytes.Buffer
		if err := page.ExecuteTemplate(&b, "bb-records", map[string]any{"Detail": detail}); err != nil {
			t.Fatal(err)
		}
		html := b.String()
		if strings.Contains(html, "A &amp; &lt;B&gt;") != saved || (saved && !strings.Contains(html, "Saved</p><p>A &amp; &lt;B&gt;</p>")) {
			t.Fatal(html)
		}
	}
}

func TestRecordFinder(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{define "bb-record-tools"}}{{template "bb-record-search" .}}{{end}}{{define "bb-record-content"}}{{.}}{{end}}`))
	template.Must(page.ParseFS(brands.Files(), "ui/_records.html", "ui/_record-rows.html", "ui/_record-finder.html"))
	finder := map[string]any{"SearchLabel": "Find", "Query": `A & "B"`, "FilterLabel": "Group", "SubmitLabel": "Apply"}
	data := map[string]any{"Finder": finder, "Empty": "None"}
	for _, filtered := range []bool{false, true} {
		if filtered {
			finder["Filters"] = []any{
				map[string]any{"Value": "", "Label": "All"},
				map[string]any{"Value": "a", "Label": "<A>", "Selected": true},
			}
		}
		var b bytes.Buffer
		if err := page.ExecuteTemplate(&b, "bb-records", data); err != nil {
			t.Fatal(err)
		}
		s := b.String()
		for _, want := range []string{`<form method="get" role="search">`, `>Find</span>`, `name="q" value="A &amp; &#34;B&#34;"`, `>Apply</button>`, `class="bb-empty">None`} {
			if !strings.Contains(s, want) {
				t.Errorf("missing %q in %s", want, s)
			}
		}
		if strings.Contains(s, "<fieldset") != filtered || filtered && (strings.Count(s, " checked") != 1 || !strings.Contains(s, `value="a" checked`) || !strings.Contains(s, "&lt;A&gt;")) {
			t.Fatal(s)
		}
	}
}

func TestRecordDecisions(t *testing.T) {
	page := template.Must(template.ParseFS(brands.Files(), "ui/_record-decisions.html"))
	type action struct{ Value, Label, RetryLabel string }
	data := struct {
		Name               string
		Primary, Secondary action
	}{"outcome", action{"yes", "A & B", "Retry A & B"}, action{"no", "<other>", "Retry <other>"}}
	var b bytes.Buffer
	if err := page.Execute(&b, data); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{
		`name="outcome" value="yes"`, `name="outcome" value="no"`,
		`<span>A &amp; B</span>`, `<span>&lt;other&gt;</span>`,
		`class="bb-retry-label">Retry A &amp; B</span>`, `class="bb-retry-label">Retry &lt;other&gt;</span>`,
	} {
		if strings.Count(html, want) != 1 {
			t.Errorf("expected one %q in %s", want, html)
		}
	}
}

func TestRecordReturnFocus(t *testing.T) {
	type row struct {
		URL, Marker, Title, Summary, Meta string
		Current                           bool
	}
	type finder struct {
		SearchLabel, Query, SubmitLabel string
		Filters                         []string
	}
	type focusRow struct {
		row
		ReturnFocus bool
	}
	type focusFinder struct {
		finder
		ReturnSearch bool
	}
	const hooks = `{{define "bb-record-row-focus"}}{{if .ReturnFocus}} autofocus{{end}}{{end}}
{{define "bb-record-search-focus"}}{{if .ReturnSearch}} autofocus{{end}}{{end}}`
	first := row{URL: "/first", Title: "Tide"}
	second := row{URL: "/second", Title: "Tide"}
	render := func(defs string, rows any, search any, detail bool) string {
		t.Helper()
		page := template.Must(template.New("test").Parse(defs))
		template.Must(page.ParseFS(brands.Files(), "ui/_record-rows.html", "ui/_record-finder.html"))
		var b bytes.Buffer
		if err := page.ExecuteTemplate(&b, "_record-finder.html", search); err != nil {
			t.Fatal(err)
		}
		if err := page.ExecuteTemplate(&b, "_record-rows.html", map[string]any{"Rows": rows, "Detail": detail}); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	original := render("", []row{first, second}, finder{}, false)
	rows := []focusRow{{first, false}, {second, false}}
	if got := render(hooks, rows, focusFinder{}, false); got != original || strings.Contains(got, "autofocus") {
		t.Fatal(got)
	}
	rows[1].ReturnFocus = true
	got := render(hooks, rows, focusFinder{}, false)
	if strings.Count(got, "autofocus") != 1 || !strings.Contains(got, `href="/second" autofocus`) {
		t.Fatal(got)
	}
	if got := render(hooks, rows, focusFinder{}, true); strings.Contains(got, "autofocus") {
		t.Fatal(got)
	}
	got = render(hooks, rows[:1], focusFinder{ReturnSearch: true}, false)
	if strings.Count(got, "autofocus") != 1 || !strings.Contains(got, `name="q" value="" autofocus`) {
		t.Fatal(got)
	}
}

func TestRecordCorrection(t *testing.T) {
	page := template.Must(template.New("fields").Parse(`<textarea{{if .Error}}{{template "bb-first-invalid" "reason-error reason-hint"}}{{else}} aria-describedby="reason-hint"{{end}}></textarea>
<input type="radio"{{if .Error}}{{template "bb-invalid" .OtherID}}{{end}}>`))
	template.Must(page.ParseFS(brands.Files(), "ui/_record-editor.html"))
	for _, invalid := range []bool{false, true} {
		var b bytes.Buffer
		if err := page.Execute(&b, map[string]any{"Error": invalid, "OtherID": `other" hidden="`}); err != nil {
			t.Fatal(err)
		}
		out := b.String()
		if !invalid {
			if out != "<textarea aria-describedby=\"reason-hint\"></textarea>\n<input type=\"radio\">" {
				t.Fatal(out)
			}
			continue
		}
		if !strings.Contains(out, `<textarea autofocus aria-invalid="true" aria-describedby="reason-error reason-hint">`) ||
			!strings.Contains(out, `<input type="radio" aria-invalid="true" aria-describedby="other&#34; hidden=&#34;">`) {
			t.Fatal(out)
		}
	}
}

func TestRecordSave(t *testing.T) {
	page := template.Must(template.New("save").Parse(`<form{{template "bb-record-save" .}}><input name="id"></form>`))
	template.Must(page.ParseFS(brands.Files(), "ui/_record-editor.html"))
	var b bytes.Buffer
	if err := page.Execute(&b, "/save?view=list&tab=1"); err != nil {
		t.Fatal(err)
	}
	const route = "/save?view=list&amp;tab=1"
	for _, attr := range []string{`method="post"`, `action="` + route + `"`, `hx-post="` + route + `"`, `hx-target="closest .bb-records"`, `hx-swap="outerHTML settle:0ms show:none focus-scroll:false"`, `hx-sync="this:drop"`} {
		if !strings.Contains(b.String(), attr) {
			t.Errorf("missing %s in %s", attr, b.String())
		}
	}
}
