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
			info, err := a.Analyze(context.Background(), tt.html, "https://example.com")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HTMLVersion != tt.wantVersion {
				t.Errorf("HTMLVersion = %q, want %q", info.HTMLVersion, tt.wantVersion)
			}
		})
	}
}

func TestHTMLAnalyzer_HasLoginForm(t *testing.T) {
	tests := []struct {
		name          string
		html          string
		wantLoginForm bool
	}{
		{
			name:          "form with password input",
			html:          `<html><body><form><input type="password"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "form with username and password inputs",
			html:          `<html><body><form><input type="text" name="username"><input type="password" name="password"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "password type case insensitive",
			html:          `<html><body><form><input type="PASSWORD"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "form with login action and input",
			html:          `<html><body><form action="/login"><input type="text" name="user"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "form with signin class and input",
			html:          `<html><body><form class="signin-form"><input type="email"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "form with sign-in id and input",
			html:          `<html><body><form id="sign-in"><input type="text"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "form with authenticate in action and input",
			html:          `<html><body><form action="/api/authenticate"><input type="text"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "standalone password input outside form",
			html:          `<html><body><input type="password"></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "password input nested in divs inside form",
			html:          `<html><body><form><div><div><input type="password"></div></div></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "multiple forms one with password",
			html:          `<html><body><form action="/search"><input type="text" name="q"></form><form><input type="password"></form></body></html>`,
			wantLoginForm: true,
		},
		{
			name:          "no forms",
			html:          `<html><body><p>Hello</p></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "search form without password",
			html:          `<html><body><form action="/search"><input type="text" name="q"><button type="submit">Search</button></form></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "empty form",
			html:          `<html><body><form></form></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "login keyword but no inputs",
			html:          `<html><body><form action="/login"></form></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "only text and email inputs no password",
			html:          `<html><body><form><input type="text"><input type="email"></form></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "form with author action is not login",
			html:          `<html><body><form action="/api/authors"><input type="text" name="name"></form></body></html>`,
			wantLoginForm: false,
		},
		{
			name:          "form with oauth class is not login",
			html:          `<html><body><form class="oauth-consent"><input type="text"></form></body></html>`,
			wantLoginForm: false,
		},
	}

	a := parser.NewHTMLAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := a.Analyze(context.Background(), tt.html, "https://example.com")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HasLoginForm != tt.wantLoginForm {
				t.Errorf("HasLoginForm = %v, want %v", info.HasLoginForm, tt.wantLoginForm)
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
			info, err := a.Analyze(context.Background(), tt.html, "https://example.com")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", info.Title, tt.wantTitle)
			}
		})
	}
}
