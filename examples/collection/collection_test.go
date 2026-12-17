package collection_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestCollectionUsesRecordsFields(t *testing.T) {
	parts := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(parts.ParseFiles("../records/page.html", "../records/controls.html", "collection.html", "../records/fields.html"))
	type data = map[string]any
	row := data{
		"Title": "Blue & red", "Summary": "East wing", "Artist": "Nell Rivers",
		"URL": "/?id=86", "Thumb": "/thumb.webp", "Artwork": "/plate.webp",
		"Alt": "A willow by a river", "Current": true,
	}
	model := data{
		"Language": "en", "Pack": "atlas", "Organisation": "Gallery", "Edition": "Summer",
		"Mark": "/stamp.svg", "Title": "Exhibition", "Rows": []data{row}, "AllRows": []data{row},
		"Sheet":  data{"Label": "Review", "URL": "/?sheet=1", "CloseURL": "/"},
		"Finder": data{"URL": "/", "SearchLabel": "Search"},
	}
	render := func(name string, want ...string) string {
		t.Helper()
		var html bytes.Buffer
		if err := parts.ExecuteTemplate(&html, name, model); err != nil {
			t.Fatal(err)
		}
		for _, s := range want {
			if !strings.Contains(html.String(), s) {
				t.Errorf("missing %q in %s", s, name)
			}
		}
		return html.String()
	}
	overview := render("page", "Blue &amp; red", "Summer", "/thumb.webp", `href="/?sheet=1"`, "/label/ui/symbols.css")
	if strings.Contains(overview, "/plate.webp") {
		t.Error("unselected image included in overview")
	}

	row["ID"], row["Action"], row["SubmitLabel"] = "86", "/save", "Record"
	row["Fields"] = data{
		"Decision": data{"Name": "decision", "Value": "Wait", "Options": []data{
			{"Value": "Wait", "Label": "Defer", "Symbol": "clock"},
		}},
		"Note": data{"Name": "note", "Value": "A < B", "Error": "Check again", "First": true},
	}
	model["Detail"] = row
	edit := render("bb-records", `aria-current="true"`, "/plate.webp", `name="decision" value="Wait" checked`,
		"bb-sym-clock", "A &lt; B", "Check again", "autofocus", `hx-post="/save"`)
	if strings.Count(edit, `method="post"`) != 1 {
		t.Error("expected one form for the selected record")
	}
	row["Saved"], row["Meta"], row["Note"] = true, "Waiting", "A < B"
	receipt := render("bb-records", "Waiting", `class="saved-note">A &lt; B`)
	if strings.Contains(receipt, `hx-post=`) || strings.Contains(receipt, `class="bb-button bb-button--primary"`) {
		t.Error("read view includes an unavailable action")
	}
}
