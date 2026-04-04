package analyzer_test

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

var _ domain.NodeAnalyzer = (*analyzer.LoginFormAnalyzer)(nil)

func TestLoginFormAnalyzer_Analyze(t *testing.T) {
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

	analyzer := analyzer.NewLoginFormAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := analyzer.Analyze(context.Background(), tt.html, "")
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.HasLoginForm != tt.wantLoginForm {
				t.Errorf("HasLoginForm = %v, want %v", info.HasLoginForm, tt.wantLoginForm)
			}
		})
	}
}

func TestLoginFormAnalyzer_AnalyzeNode(t *testing.T) {
	loginAnalyzer := analyzer.NewLoginFormAnalyzer()

	doc, _ := html.Parse(strings.NewReader(`<html><body><form><input type="password"></form></body></html>`))
	info, err := loginAnalyzer.AnalyzeNode(context.Background(), domain.NewParsedDocument(doc), "")
	if err != nil {
		t.Fatalf("AnalyzeNode() unexpected error: %v", err)
	}
	if !info.HasLoginForm {
		t.Error("AnalyzeNode() HasLoginForm = false, want true")
	}
}
