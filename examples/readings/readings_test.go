package readings_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestEvidenceBesideAReading(t *testing.T) {
	parts := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(parts.ParseFiles("../records/page.html", "../records/controls.html", "readings.html", "fields.html"))
	type data = map[string]any
	detail := data{
		"ID": "86", "Title": "Booth B", "Marker": "02", "Action": "/save", "SubmitLabel": "Log",
		"Evidence": []data{{"Label": "Target", "Value": "−12 dBFS"}},
		"Fields": data{
			"Peak": data{"Name": "peak", "Value": "0", "Label": "Peak"},
			"Gain": data{"Name": "gain", "Label": "Gain", "Options": []data{{"Label": "Adjust", "Value": "adjust"}}},
		},
	}
	page := data{
		"Pack": "helm", "Organisation": "Sound & Music", "Session": "Session A",
		"Rows":   []data{{"Title": "Booth B", "URL": "/?id=86", "Marker": "02", "Current": true}},
		"Detail": detail, "Finder": data{"URL": "/", "SearchLabel": "Search"}, "Progress": "Two checked",
	}
	render := func(name string, want ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := parts.ExecuteTemplate(&out, name, page); err != nil {
			t.Fatal(err)
		}
		s := out.String()
		for _, text := range want {
			if !strings.Contains(s, text) {
				t.Errorf("missing %q in %s", text, s)
			}
		}
		return s
	}
	s := render("page", "Sound &amp; Music", "Session A", "Two checked", "−12 dBFS", `name="peak"`, `value="0"`, `name="gain"`)
	if strings.Contains(s, "<polyline") || strings.Count(s, `hx-post="/save"`) != 1 {
		t.Error("expected one form and no invented observations")
	}
	detail["History"] = data{"Values": []data{
		{"X": 0, "Y": 72, "Time": "08:20", "Value": "−12.0"},
		{"X": 540, "Y": 0, "Time": "08:29", "Value": "0.0"},
	}}
	render("bb-records", `<polyline points="0,72 540,0 `, "<dt>08:29</dt><dd>0.0</dd>", `aria-current="true"`)
	detail["Saved"], detail["Confirmation"] = true, "Logged"
	detail["Next"] = data{"URL": "/?id=90", "Label": "Next"}
	s = render("bb-records", "Logged", "−12 dBFS", `href="/?id=90"`)
	if strings.Contains(s, "hx-post") {
		t.Error("unexpected form on a saved record")
	}
}
