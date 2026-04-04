package analyzer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

type stubAnalyzer struct {
	info domain.PageInfo
	err  error
}

func (a *stubAnalyzer) Analyze(_ context.Context, _ string, _ string) (domain.PageInfo, error) {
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
				&stubAnalyzer{info: domain.PageInfo{HasLoginForm: true}},
				&stubAnalyzer{info: domain.PageInfo{InternalLinks: 3, ExternalLinks: 2, InaccessibleLinks: 1}},
			},
			wantInfo: domain.PageInfo{
				HTMLVersion:       "HTML5",
				Title:             "Test",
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
			composite := analyzer.NewCompositeAnalyzer(tt.analyzers...)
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
