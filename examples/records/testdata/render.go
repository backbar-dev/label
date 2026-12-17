// Render one browser fixture using the same parse order as the app.
package main

import (
	"encoding/json"
	"html/template"
	"os"

	brands "github.com/backbar-dev/label"
)

func main() {
	var model map[string]any
	if err := json.NewDecoder(os.Stdin).Decode(&model); err != nil {
		panic(err)
	}
	t := template.Must(template.ParseFS(brands.Files(), "ui/_record*.html"))
	template.Must(t.ParseFiles("page.html", "controls.html"))
	if len(os.Args) > 2 {
		template.Must(t.ParseFiles(os.Args[2:]...))
	}
	template.Must(t.ParseFiles("fields.html"))
	if err := t.ExecuteTemplate(os.Stdout, os.Args[1], model); err != nil {
		panic(err)
	}
}
