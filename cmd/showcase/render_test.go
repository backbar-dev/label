package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	runner, err := os.ReadFile("testdata/layout.html")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", viewer)
	mux.HandleFunc("/layout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(runner)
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
