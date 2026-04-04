package analyzer_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

var _ domain.NodeAnalyzer = (*analyzer.PageTitleAnalyzer)(nil)

func TestPageTitleAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name      string
		html      string
		wantTitle string
	}{
		{
			name:      "normal title",
			html:      `<!DOCTYPE html><html><head><title>Hello World</title></head><body></body></html>`,
			wantTitle: "Hello World",
		},
		{
			name:      "empty title element",
			html:      `<!DOCTYPE html><html><head><title></title></head><body></body></html>`,
			wantTitle: "",
		},
		{
			name:      "no title element",
			html:      `<!DOCTYPE html><html><head></head><body></body></html>`,
			wantTitle: "",
		},
		{
			name:      "title with extra whitespace",
			html:      `<!DOCTYPE html><html><head><title>  spaced  </title></head><body></body></html>`,
			wantTitle: "spaced",
		},
		{
			name:      "title in body ignored if head title exists",
			html:      `<!DOCTYPE html><html><head><title>Head Title</title></head><body><title>Body Title</title></body></html>`,
			wantTitle: "Head Title",
		},
	}

	analyzer := analyzer.NewPageTitleAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := analyzer.Analyze(context.Background(), tt.html, "")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", info.Title, tt.wantTitle)
			}
		})
	}
}

func TestPageTitleAnalyzer_AnalyzeNode(t *testing.T) {
	titleAnalyzer := analyzer.NewPageTitleAnalyzer()
	doc, _ := html.Parse(strings.NewReader(`<!DOCTYPE html><html><head><title>Node Title</title></head><body></body></html>`))
	info, err := titleAnalyzer.AnalyzeNode(context.Background(), domain.NewParsedDocument(doc), "")
	if err != nil {
		t.Fatalf("AnalyzeNode() unexpected error: %v", err)
	}
	if info.Title != "Node Title" {
		t.Errorf("Title = %q, want %q", info.Title, "Node Title")
	}
}
