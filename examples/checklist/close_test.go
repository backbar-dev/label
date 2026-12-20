package checklist_test

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	brands "github.com/backbar-dev/label"
)

func TestClubhouseClosingChecklist(t *testing.T) {
	parts := template.Must(template.ParseFS(brands.Files(), "ui/_checklist.html"))
	template.Must(parts.Parse(`
{{define "closing-page"}}
<main class="bb-ui">
  <h1>Close the clubhouse</h1>
  {{template "bb-checklist" .Checklist}}
</main>
{{end}}
{{define "bb-checklist-work"}}
  <p>{{.Work.Text}}</p>
  {{if .Work.Action}}
  <form method="post" action="{{.Work.URL}}">
    <button class="bb-button" type="submit" name="action" value="{{.Work.Action}}">{{.Work.Button}}</button>
  </form>
  {{end}}
{{end}}`))

	type row struct {
		Label, Status, URL string
		Current            bool
	}
	type work struct {
		Text, URL, Action, Button string
	}
	type checklist struct {
		ID, Heading, Context, ProgressHeading, Progress string
		Rows                                            []row
		Work                                            work
	}

	const closingURL = "/clubhouse/close"
	const reviewURL = closingURL + "?review=sign-on"
	signedOff := true
	serve := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			switch r.PostFormValue("action") {
			case "reopen":
				signedOff = false
			case "confirm":
				signedOff = true
			default:
				http.Error(w, "Choose a checklist action.", http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, closingURL, http.StatusSeeOther)
			return
		}

		view := checklist{
			ID: "close-clubhouse", Heading: "Checklist complete",
			Context:         "South Bay Sailing Club · Race Officer duty",
			ProgressHeading: "Closing checks", Progress: "2 of 2 checks recorded",
			Rows: []row{
				{Label: "Sign-on board", Status: "Checked", URL: reviewURL},
				{Label: "Outbuilding locks", Status: "Checked"},
			},
			Work: work{Text: "Both closing checks have been recorded."},
		}
		if !signedOff {
			view.Heading, view.Progress = "Sign-on board", "1 of 2 checks recorded"
			view.Rows[0] = row{Label: "Sign-on board", Status: "To check", Current: true}
			view.Work = work{
				Text: "Check that every name on the board has been crossed out.",
				URL:  closingURL, Action: "confirm", Button: "Everyone signed off",
			}
		} else if r.URL.Query().Get("review") == "sign-on" {
			view.Heading = "Sign-on board"
			view.Rows[0].Current = true
			view.Work = work{
				Text: "Reopen this check if the sign-off needs to be corrected.",
				URL:  closingURL, Action: "reopen", Button: "Reopen check",
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := parts.ExecuteTemplate(w, "closing-page", struct{ Checklist checklist }{view}); err != nil {
			t.Fatal(err)
		}
	})

	show := func(path string, want ...string) {
		t.Helper()
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		body := w.Body.String()
		if w.Code != http.StatusOK || strings.Contains(body, "<script") {
			t.Fatalf("GET %s returned %d or used a script: %s", path, w.Code, body)
		}
		for _, fragment := range want {
			if !strings.Contains(body, fragment) {
				t.Errorf("GET %s is missing %q", path, fragment)
			}
		}
	}
	submit := func(action string) string {
		t.Helper()
		form := url.Values{"action": {action}}
		r := httptest.NewRequest(http.MethodPost, closingURL, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, r)
		location := w.Header().Get("Location")
		if w.Code != http.StatusSeeOther || location != closingURL {
			t.Fatalf("POST %s returned %d with Location %q", action, w.Code, location)
		}
		return location
	}

	show(closingURL, "Checklist complete", "2 of 2 checks recorded", `href="`+reviewURL+`"`)
	show(reviewURL, `href="`+reviewURL+`" aria-current="step"`, `method="post" action="`+closingURL+`"`, `value="reopen">Reopen check`)
	show(submit("reopen"), "1 of 2 checks recorded", "Outbuilding locks", `aria-current="step"`, `value="confirm">Everyone signed off`)
	show(submit("confirm"), "Checklist complete", "2 of 2 checks recorded")
}
