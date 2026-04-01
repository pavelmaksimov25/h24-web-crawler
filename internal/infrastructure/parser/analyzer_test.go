package parser_test

import (
	"context"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/parser"
)

func TestHTMLAnalyzer_HTMLVersion(t *testing.T) {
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

	a := parser.NewHTMLAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := a.Analyze(context.Background(), tt.html)
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HTMLVersion != tt.wantVersion {
				t.Errorf("HTMLVersion = %q, want %q", info.HTMLVersion, tt.wantVersion)
			}
		})
	}
}

func TestHTMLAnalyzer_Title(t *testing.T) {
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

	a := parser.NewHTMLAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := a.Analyze(context.Background(), tt.html)
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", info.Title, tt.wantTitle)
			}
		})
	}
}
