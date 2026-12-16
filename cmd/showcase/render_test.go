package main

import (
	"context"
	"html/template"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/tokens"
)

// Exercise the viewer's real templates and embedded assets. Only the test
// server has a runner page. The viewer itself stays unchanged.
func TestShowcaseLayout(t *testing.T) {
	chrome := os.Getenv("CHROME")
	if chrome == "" {
		if os.Getenv("RUNNER_OS") != "Linux" || os.Getenv("RUNNER_ARCH") != "X64" {
			t.Skip("set CHROME to run the rendered showcase check")
		}
		chrome = "google-chrome"
	}
	viewer, err := handler()
	if err != nil {
		t.Fatal(err)
	}
	// The controls page also offers Backbar, which has no overview or detail.
	limits := make(map[string]map[string]float64)
	for _, p := range append([]pack{{Name: "backbar"}}, candidates...) {
		b, err := fs.ReadFile(brands.Files(), "brands/"+p.Name+"/brand.yaml")
		if err != nil {
			t.Fatal(err)
		}
		v, err := brands.ParseV2(b)
		if err != nil {
			t.Fatal(err)
		}
		limits[p.Name] = map[string]float64{
			"light": max(tokens.MinMutedLight, v.Colour.MutedContrast),
			"dark":  max(tokens.MinMutedDark, v.Colour.MutedContrast),
		}
	}
	runner, err := template.ParseFiles("testdata/layout.html")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runner.ParseFS(brands.Files(), "ui/_record*.html"); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]any{
		"Limits": limits,
		"Decisions": map[string]any{
			"Name":      "résultat",
			"Primary":   map[string]string{"Value": "accept", "Label": "Saatgutspende annehmen", "RetryLabel": "Annahme der Saatgutspende wiederholen"},
			"Secondary": map[string]string{"Value": "return", "Label": "Saatgut an den Spender zurückgeben", "RetryLabel": "Rückgabe an den Spender wiederholen"},
		},
		"Finder": map[string]any{
			"SearchLabel": "Find a class", "Query": "", "FilterLabel": "Venue", "SubmitLabel": "Apply",
			"Filters": []any{
				map[string]any{"Value": "", "Label": "All", "Selected": true},
				map[string]any{"Value": "pier", "Label": "Pier Hall"},
				map[string]any{"Value": "east", "Label": "East Harbour"},
			},
		},
		"Rows": []any{map[string]any{
			"URL": "/classes/04", "Marker": "04", "Title": "East Harbour practice", "Meta": "Pier Hall · 3 places available",
		}},
		"Detail":  map[string]any{"Title": "East Harbour practice", "SubmitLabel": "Save", "Unconfirmed": "Retry"},
		"BackURL": "/classes", "BackLabel": "Classes",
	}
	mux := http.NewServeMux()
	mux.Handle("/", viewer)
	mux.HandleFunc("/layout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := runner.Execute(w, fixture); err != nil {
			t.Error(err)
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, chrome, "--headless", "--disable-gpu", "--no-first-run",
		"--user-data-dir="+filepath.Join(t.TempDir(), "profile"), "--virtual-time-budget=30000",
		"--dump-dom", server.URL+"/layout")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("Chrome: %v %s", err, stderr.String())
	}
	_, rest, ok := strings.Cut(string(out), "<output>")
	result, _, closed := strings.Cut(rest, "</output>")
	if !ok || !closed {
		t.Fatal("Chrome returned no layout result")
	}
	if result != "PASS" {
		t.Fatal(result)
	}
}
