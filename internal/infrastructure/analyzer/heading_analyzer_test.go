package analyzer_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

var _ domain.NodeAnalyzer = (*analyzer.HeadingAnalyzer)(nil)

func TestHeadingAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name   string
		html   string
		wantH1 int
		wantH2 int
		wantH3 int
		wantH4 int
		wantH5 int
		wantH6 int
	}{
		{
			name:   "single h1",
			html:   `<html><body><h1>Title</h1></body></html>`,
			wantH1: 1,
		},
		{
			name:   "all heading levels",
			html:   `<h1>A</h1><h2>B</h2><h3>C</h3><h4>D</h4><h5>E</h5><h6>F</h6>`,
			wantH1: 1, wantH2: 1, wantH3: 1, wantH4: 1, wantH5: 1, wantH6: 1,
		},
		{
			name:   "multiple same level",
			html:   `<h2>A</h2><h2>B</h2><h2>C</h2>`,
			wantH2: 3,
		},
		{
			name:   "nested headings in divs",
			html:   `<div><h1>A</h1><div><h2>B</h2></div></div>`,
			wantH1: 1, wantH2: 1,
		},
		{
			name: "no headings",
			html: `<html><body><p>No headings here</p></body></html>`,
		},
		{
			name: "empty document",
			html: "",
		},
		{
			name:   "headings with attributes",
			html:   `<h1 class="title" id="main">Title</h1>`,
			wantH1: 1,
		},
		{
			name:   "mixed content with non-heading elements",
			html:   `<h1>A</h1><p>text</p><h3>B</h3><span>more</span><h3>C</h3>`,
			wantH1: 1, wantH3: 2,
		},
	}

	headingAnalyzer := analyzer.NewHeadingAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := headingAnalyzer.Analyze(context.Background(), tt.html, "")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HeadingH1 != tt.wantH1 {
				t.Errorf("HeadingH1 = %d, want %d", info.HeadingH1, tt.wantH1)
			}
			if info.HeadingH2 != tt.wantH2 {
				t.Errorf("HeadingH2 = %d, want %d", info.HeadingH2, tt.wantH2)
			}
			if info.HeadingH3 != tt.wantH3 {
				t.Errorf("HeadingH3 = %d, want %d", info.HeadingH3, tt.wantH3)
			}
			if info.HeadingH4 != tt.wantH4 {
				t.Errorf("HeadingH4 = %d, want %d", info.HeadingH4, tt.wantH4)
			}
			if info.HeadingH5 != tt.wantH5 {
				t.Errorf("HeadingH5 = %d, want %d", info.HeadingH5, tt.wantH5)
			}
			if info.HeadingH6 != tt.wantH6 {
				t.Errorf("HeadingH6 = %d, want %d", info.HeadingH6, tt.wantH6)
			}
		})
	}
}

func TestHeadingAnalyzer_AnalyzeNode(t *testing.T) {
	headingAnalyzer := analyzer.NewHeadingAnalyzer()
	doc, _ := html.Parse(strings.NewReader(`<h1>A</h1><h2>B</h2><h3>C</h3>`))
	info, err := headingAnalyzer.AnalyzeNode(context.Background(), domain.NewParsedDocument(doc), "")
	if err != nil {
		t.Fatalf("AnalyzeNode() unexpected error: %v", err)
	}
	if info.HeadingH1 != 1 || info.HeadingH2 != 1 || info.HeadingH3 != 1 {
		t.Errorf("AnalyzeNode() = H1:%d H2:%d H3:%d, want H1:1 H2:1 H3:1",
			info.HeadingH1, info.HeadingH2, info.HeadingH3)
	}
}
