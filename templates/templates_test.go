package templates_test

import (
	"html/template"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/templates"
)

func TestTemplatesParse(t *testing.T) {
	tmpl, err := template.ParseFS(templates.Files, "*.html")
	if err != nil {
		t.Fatalf("ParseFS() error: %v", err)
	}

	want := []string{"index.html", "result.html", "error.html"}
	for _, name := range want {
		if tmpl.Lookup(name) == nil {
			t.Errorf("template %q not found", name)
		}
	}
}
