package analyzer_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

var _ domain.NodeAnalyzer = (*analyzer.HTMLVersionAnalyzer)(nil)

func TestHTMLVersionAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name        string
		html        string
		wantVersion string
	}{
		{
			name:        "HTML5",
			html:        `<!DOCTYPE html><html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "HTML5",
		},
		{
			name:        "HTML5 case insensitive",
			html:        `<!doctype html><html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "HTML5",
		},
		{
			name: "HTML 4.01 Strict",
			html: `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "HTML 4.01 Strict",
		},
		{
			name: "HTML 4.01 Transitional",
			html: `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "HTML 4.01 Transitional",
		},
		{
			name: "HTML 4.01 Frameset",
			html: `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Frameset//EN" "http://www.w3.org/TR/html4/frameset.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "HTML 4.01 Frameset",
		},
		{
			name: "XHTML 1.0 Strict",
			html: `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "XHTML 1.0 Strict",
		},
		{
			name: "XHTML 1.0 Transitional",
			html: `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "XHTML 1.0 Transitional",
		},
		{
			name: "XHTML 1.0 Frameset",
			html: `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Frameset//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-frameset.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "XHTML 1.0 Frameset",
		},
		{
			name: "XHTML 1.1",
			html: `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">
<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "XHTML 1.1",
		},
		{
			name:        "no doctype",
			html:        `<html><head><title>Test</title></head><body></body></html>`,
			wantVersion: "Unknown",
		},
		{
			name:        "empty input",
			html:        ``,
			wantVersion: "Unknown",
		},
	}

	analyzer := analyzer.NewHTMLVersionAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := analyzer.Analyze(context.Background(), tt.html, "")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HTMLVersion != tt.wantVersion {
				t.Errorf("HTMLVersion = %q, want %q", info.HTMLVersion, tt.wantVersion)
			}
		})
	}
}

func TestHTMLVersionAnalyzer_AnalyzeNode(t *testing.T) {
	tests := []struct {
		name        string
		html        string
		wantVersion string
	}{
		{"HTML5 via node", `<!DOCTYPE html><html><head></head><body></body></html>`, "HTML5"},
		{"no doctype via node", `<html><body></body></html>`, "Unknown"},
	}

	versionAnalyzer := analyzer.NewHTMLVersionAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, _ := html.Parse(strings.NewReader(tt.html))
			info, err := versionAnalyzer.AnalyzeNode(context.Background(), domain.NewParsedDocument(doc), "")
			if err != nil {
				t.Fatalf("AnalyzeNode() unexpected error: %v", err)
			}
			if info.HTMLVersion != tt.wantVersion {
				t.Errorf("HTMLVersion = %q, want %q", info.HTMLVersion, tt.wantVersion)
			}
		})
	}
}
