package brands_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestRecordLayout(t *testing.T) {
	page := template.Must(template.New("page").Parse(`{{define "bb-record-content"}}<h2>{{.}}</h2>{{end}}{{define "bb-record-tools"}}<form></form>{{end}}`))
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
	for _, want := range []string{`data-open`, `<form></form>`, `href="/?q=east"`, `href="/?record=06" aria-current="true"`, `A &amp; B`, `<h2>&lt;draft&gt;</h2>`, render("_record-rows.html")} {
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
