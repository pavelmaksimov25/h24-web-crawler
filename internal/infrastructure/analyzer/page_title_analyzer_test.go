package analyzer_test

import (
	"context"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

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
