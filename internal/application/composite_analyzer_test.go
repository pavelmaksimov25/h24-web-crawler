package application_test

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// stubNodeAnalyzer implements both domain.Analyzer and application.NodeAnalyzer.
// Its Analyze method panics to prove CompositeAnalyzer prefers AnalyzeNode.
type stubNodeAnalyzer struct {
	info domain.PageInfo
	err  error
}

func (a *stubNodeAnalyzer) Analyze(_ context.Context, _ string, _ string) (domain.PageInfo, error) {
	panic("Analyze should not be called when AnalyzeNode is available")
}

func (a *stubNodeAnalyzer) AnalyzeNode(_ context.Context, _ *html.Node, _ string) (domain.PageInfo, error) {
	return a.info, a.err
}

func TestCompositeAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name      string
		analyzers []domain.Analyzer
		wantInfo  domain.PageInfo
		wantErr   error
	}{
		{
			name:     "empty composite returns zero PageInfo",
			wantInfo: domain.PageInfo{},
		},
		{
			name: "single analyzer passes through",
			analyzers: []domain.Analyzer{
				&stubAnalyzer{info: domain.PageInfo{Title: "Test", HTMLVersion: "HTML5"}},
			},
			wantInfo: domain.PageInfo{Title: "Test", HTMLVersion: "HTML5"},
		},
		{
			name: "multiple analyzers merge results",
			analyzers: []domain.Analyzer{
				&stubAnalyzer{info: domain.PageInfo{HTMLVersion: "HTML5"}},
				&stubAnalyzer{info: domain.PageInfo{Title: "Test"}},
				&stubAnalyzer{info: domain.PageInfo{HeadingH1: 2, HeadingH3: 5}},
				&stubAnalyzer{info: domain.PageInfo{HasLoginForm: true}},
				&stubAnalyzer{info: domain.PageInfo{InternalLinks: 3, ExternalLinks: 2, InaccessibleLinks: 1}},
			},
			wantInfo: domain.PageInfo{
				HTMLVersion:       "HTML5",
				Title:             "Test",
				HeadingH1:         2,
				HeadingH3:         5,
				HasLoginForm:      true,
				InternalLinks:     3,
				ExternalLinks:     2,
				InaccessibleLinks: 1,
			},
		},
		{
			name: "first error stops execution",
			analyzers: []domain.Analyzer{
				&stubAnalyzer{info: domain.PageInfo{HTMLVersion: "HTML5"}},
				&stubAnalyzer{err: domain.ErrParseFailed},
				&stubAnalyzer{info: domain.PageInfo{Title: "Should not reach"}},
			},
			wantErr: domain.ErrParseFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composite := application.NewCompositeAnalyzer(nil, tt.analyzers...)
			got, err := composite.Analyze(context.Background(), "<html></html>", "https://example.com")

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Analyze() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if got != tt.wantInfo {
				t.Errorf("Analyze() = %+v, want %+v", got, tt.wantInfo)
			}
		})
	}
}

func TestCompositeAnalyzer_NodeAnalyzerPreferred(t *testing.T) {
	// stubNodeAnalyzer.Analyze panics — if this test passes, AnalyzeNode was called instead
	composite := application.NewCompositeAnalyzer(nil,
		&stubNodeAnalyzer{info: domain.PageInfo{Title: "FromNode", HTMLVersion: "HTML5"}},
	)
	got, err := composite.Analyze(context.Background(), "<html></html>", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title != "FromNode" {
		t.Errorf("Title = %q, want %q", got.Title, "FromNode")
	}
}

func TestCompositeAnalyzer_MixedNodeAndPlainAnalyzers(t *testing.T) {
	composite := application.NewCompositeAnalyzer(nil,
		&stubNodeAnalyzer{info: domain.PageInfo{HTMLVersion: "HTML5"}},
		&stubAnalyzer{info: domain.PageInfo{Title: "Plain"}},
		&stubNodeAnalyzer{info: domain.PageInfo{HasLoginForm: true}},
	)
	got, err := composite.Analyze(context.Background(), "<html></html>", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := domain.PageInfo{HTMLVersion: "HTML5", Title: "Plain", HasLoginForm: true}
	if got != want {
		t.Errorf("Analyze() = %+v, want %+v", got, want)
	}
}

func TestCompositeAnalyzer_ErrorByRegistrationOrder(t *testing.T) {
	composite := application.NewCompositeAnalyzer(nil,
		&stubNodeAnalyzer{info: domain.PageInfo{HTMLVersion: "HTML5"}},
		&stubNodeAnalyzer{err: domain.ErrParseFailed},
		&stubNodeAnalyzer{info: domain.PageInfo{Title: "Should be discarded"}},
	)
	_, err := composite.Analyze(context.Background(), "<html></html>", "https://example.com")
	if !errors.Is(err, domain.ErrParseFailed) {
		t.Fatalf("error = %v, want %v", err, domain.ErrParseFailed)
	}
}

func TestCompositeAnalyzer_WithCustomMerge(t *testing.T) {
	tests := []struct {
		name      string
		mergeFunc application.MergeFunc
		analyzers []domain.Analyzer
		wantInfo  domain.PageInfo
	}{
		{
			name: "custom lambda merge is used",
			mergeFunc: func(base, overlay domain.PageInfo) domain.PageInfo {
				base.HeadingH1 += overlay.HeadingH1
				return base
			},
			analyzers: []domain.Analyzer{
				&stubAnalyzer{info: domain.PageInfo{HeadingH1: 3}},
				&stubAnalyzer{info: domain.PageInfo{HeadingH1: 7}},
			},
			wantInfo: domain.PageInfo{HeadingH1: 10},
		},
		{
			name:      "nil merge func defaults to default merge",
			mergeFunc: nil,
			analyzers: []domain.Analyzer{
				&stubAnalyzer{info: domain.PageInfo{Title: "Keep", HeadingH1: 2}},
				&stubAnalyzer{info: domain.PageInfo{HTMLVersion: "HTML5"}},
			},
			wantInfo: domain.PageInfo{Title: "Keep", HeadingH1: 2, HTMLVersion: "HTML5"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composite := application.NewCompositeAnalyzer(tt.mergeFunc, tt.analyzers...)
			got, err := composite.Analyze(context.Background(), "<html></html>", "https://example.com")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantInfo {
				t.Errorf("Analyze() = %+v, want %+v", got, tt.wantInfo)
			}
		})
	}
}
