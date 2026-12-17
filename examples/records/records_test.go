package records_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestPage(t *testing.T) {
	parts := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(parts.ParseFiles("page.html", "controls.html", "fields.html"))
	type data = map[string]any
	model := data{
		"Language": "en", "Pack": "chartroom", "Organisation": "Workshop", "Title": "Exhibits",
		"Finder":   data{"URL": "/", "SearchLabel": "Title", "SubmitLabel": "Search"},
		"Overview": data{"Title": "This week"},
		"Rows":     []data{{"Title": "A & B", "Marker": "86", "URL": "/?id=86", "Current": true}},
	}
	render := func(name string, want ...string) {
		t.Helper()
		var html bytes.Buffer
		if err := parts.ExecuteTemplate(&html, name, model); err != nil {
			t.Fatal(err)
		}
		for _, s := range want {
			if !strings.Contains(html.String(), s) {
				t.Errorf("missing %q in %s", s, html.String())
			}
		}
	}
	render("page", `/label/brands/chartroom/brand.css`, "This week", "A &amp; B", `hx-get="/"`)
	detail := data{
		"ID": "86", "Title": "A & B", "Action": "/save", "SubmitLabel": "Save",
		"Hidden": []data{{"Name": "id", "Value": "86"}},
		"Fields": data{
			"Decision": data{"Name": "decision", "Value": "show", "Options": []data{{"Label": "Display", "Value": "show"}}},
			"Note":     data{"Name": "note", "Value": "<note>", "Error": "Required", "First": true, "Hint": "Reason"},
		},
	}
	model["Detail"] = detail
	render("bb-records", `aria-current="true"`, `name="id" value="86"`, `method="post" action="/save"`, `value="show" checked`, `name="note"`, `autofocus aria-describedby="hint-note error-note"`, "&lt;note&gt;")
	detail["Saved"] = true
	detail["Values"] = []data{{"Label": "Decision", "Value": "Display"}}
	detail["Edit"] = data{"Label": "Revise", "URL": "/edit/86"}
	render("page", "<dt>Decision</dt><dd>Display</dd>", `href="/edit/86"`)
}

func TestAuthorFields(t *testing.T) {
	type data = map[string]any
	for _, name := range []string{"text", "number", "date", "notes", "select", "choice"} {
		t.Run(name, func(t *testing.T) {
			parts := template.Must(template.ParseFiles("controls.html"))
			field := data{
				"Name": "answer", "Label": "Answer", "Value": "6", "First": true,
				"Options": []data{{"Label": "One", "Value": "1"}, {"Label": "Six", "Value": "6"}},
				"Hint":    "A & B", "Error": "Try <five>",
			}
			var html bytes.Buffer
			if err := parts.ExecuteTemplate(&html, "record-"+name, field); err != nil {
				t.Fatal(err)
			}
			s := html.String()
			if strings.Count(s, "autofocus") != 1 || !strings.Contains(s, `name="answer"`) ||
				!strings.Contains(s, `aria-describedby="hint-answer error-answer"`) ||
				!strings.Contains(s, "A &amp; B") || !strings.Contains(s, "Try &lt;five&gt;") {
				t.Fatal(s)
			}
			value := `value="6"`
			switch name {
			case "choice":
				value += " checked"
			case "select":
				value += " selected"
			case "notes":
				value = "\n6</textarea>"
			}
			if !strings.Contains(s, value) {
				t.Fatal(s)
			}
		})
	}
}

// Go accepts a later definition of the same name from another file. An
// author filling the fields slot can accidentally replace shared controls.
func TestFieldNames(t *testing.T) {
	shared := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(shared.ParseFiles("page.html", "controls.html"))
	for _, path := range []string{"fields.html", "../replies/fields.html"} {
		for _, part := range template.Must(template.ParseFiles(path)).Templates() {
			if shared.Lookup(part.Name()) != nil {
				t.Errorf("%s replaces %q in the page or controls", path, part.Name())
			}
		}
	}
}

func TestDropdownStartsWithTheHostsSelection(t *testing.T) {
	parts := template.Must(template.ParseFiles("controls.html"))
	type data = map[string]any
	options := []data{{"Value": "one", "Label": "One"}, {"Value": "two", "Label": "Two"}}
	withPrompt := append(options, data{"Value": "", "Label": "Choose"})
	for _, tt := range []struct {
		value string
		items []data
		want  string
	}{
		{"", options, `<option value="" selected></option>`},
		{"retired", options, `<option value="" selected></option>`},
		{"two", options, `<option value="two" selected>Two</option>`},
		{"", withPrompt, `<option value="" selected>Choose</option>`},
		{"retired", withPrompt, `<option value="" selected>Choose</option>`},
	} {
		var html bytes.Buffer
		field := data{"Name": "answer", "Label": "Answer", "Value": tt.value, "Options": tt.items}
		if err := parts.ExecuteTemplate(&html, "record-select", field); err != nil {
			t.Fatal(err)
		}
		s := html.String()
		if !strings.Contains(s, tt.want) || strings.Count(s, " selected") != 1 || strings.Count(s, `<option value=""`) > 1 {
			t.Errorf("want %s in %s", tt.want, s)
		}
	}
}

func TestDecisionEvidence(t *testing.T) {
	type data = map[string]any
	parts := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(parts.ParseFiles("page.html", "controls.html", "fields.html"))
	for _, tt := range []struct {
		saved, removing, supply bool
	}{
		{false, false, true}, {true, false, true}, {false, true, true}, {false, false, false},
	} {
		d := data{"Saved": tt.saved, "Removing": tt.removing}
		if tt.supply {
			d["Evidence"] = []data{{"Label": "Previous <peak>", "Value": "0 dB"}}
		}
		var out bytes.Buffer
		if err := parts.ExecuteTemplate(&out, "bb-record-content", d); err != nil {
			t.Fatal(err)
		}
		s := out.String()
		if !tt.supply || tt.removing {
			if strings.Contains(s, "record-evidence") {
				t.Errorf("irrelevant evidence in %s", s)
			}
			continue
		}
		if strings.Count(s, "record-evidence") != 1 || !strings.Contains(s, "<dt>Previous &lt;peak&gt;</dt><dd>0 dB</dd>") {
			t.Errorf("missing or repeated reference in %s", s)
		}
		if i := strings.Index(s, "<form"); i >= 0 && i < strings.Index(s, "record-evidence") {
			t.Errorf("reference inside form in %s", s)
		}
	}
}
