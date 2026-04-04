package application_test

import (
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

var fullPageInfo = domain.PageInfo{
	URL:               "https://example.com",
	Title:             "Example",
	HTMLVersion:       "HTML5",
	HeadingH1:         1,
	HeadingH2:         2,
	HeadingH3:         3,
	HeadingH4:         4,
	HeadingH5:         5,
	HeadingH6:         6,
	InternalLinks:     10,
	ExternalLinks:     20,
	InaccessibleLinks: 3,
	HasLoginForm:      true,
}

func TestChainMerge(t *testing.T) {
	tests := []struct {
		name    string
		funcs   []application.MergeFunc
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "empty chain returns base unchanged",
			funcs:   nil,
			base:    domain.PageInfo{Title: "Kept"},
			overlay: domain.PageInfo{Title: "Ignored"},
			want:    domain.PageInfo{Title: "Kept"},
		},
		{
			name: "single function chain",
			funcs: []application.MergeFunc{
				func(base, overlay domain.PageInfo) domain.PageInfo {
					base.Title = overlay.Title
					return base
				},
			},
			base:    domain.PageInfo{},
			overlay: domain.PageInfo{Title: "Applied"},
			want:    domain.PageInfo{Title: "Applied"},
		},
		{
			name: "multi-function chain applies all",
			funcs: []application.MergeFunc{
				func(base, overlay domain.PageInfo) domain.PageInfo {
					base.Title = overlay.Title
					return base
				},
				func(base, overlay domain.PageInfo) domain.PageInfo {
					base.HTMLVersion = overlay.HTMLVersion
					return base
				},
			},
			base:    domain.PageInfo{},
			overlay: domain.PageInfo{Title: "Title", HTMLVersion: "HTML5"},
			want:    domain.PageInfo{Title: "Title", HTMLVersion: "HTML5"},
		},
		{
			name: "chain accumulates across functions",
			funcs: []application.MergeFunc{
				func(base, _ domain.PageInfo) domain.PageInfo {
					base.HeadingH1 = 10
					return base
				},
				func(base, _ domain.PageInfo) domain.PageInfo {
					base.HeadingH1 += 5 // sees result of previous function
					return base
				},
			},
			base:    domain.PageInfo{},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{HeadingH1: 15},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := application.ChainMerge(tt.funcs...)
			got := merged(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("ChainMerge() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeURL(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "overwrites when non-empty",
			base:    domain.PageInfo{URL: "https://old.com"},
			overlay: domain.PageInfo{URL: "https://new.com"},
			want:    domain.PageInfo{URL: "https://new.com"},
		},
		{
			name:    "preserves base when overlay empty",
			base:    domain.PageInfo{URL: "https://old.com"},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{URL: "https://old.com"},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{URL: "https://old.com", Title: "Keep"},
			overlay: domain.PageInfo{URL: "https://new.com", Title: "Ignore"},
			want:    domain.PageInfo{URL: "https://new.com", Title: "Keep"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeURL(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeURL() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeTitle(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "overwrites when non-empty",
			base:    domain.PageInfo{Title: "Old"},
			overlay: domain.PageInfo{Title: "New"},
			want:    domain.PageInfo{Title: "New"},
		},
		{
			name:    "preserves base when overlay empty",
			base:    domain.PageInfo{Title: "Old"},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{Title: "Old"},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{Title: "Old", HTMLVersion: "HTML5"},
			overlay: domain.PageInfo{Title: "New", HTMLVersion: "XHTML"},
			want:    domain.PageInfo{Title: "New", HTMLVersion: "HTML5"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeTitle(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeTitle() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeHTMLVersion(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "overwrites when non-empty",
			base:    domain.PageInfo{HTMLVersion: "HTML4"},
			overlay: domain.PageInfo{HTMLVersion: "HTML5"},
			want:    domain.PageInfo{HTMLVersion: "HTML5"},
		},
		{
			name:    "preserves base when overlay empty",
			base:    domain.PageInfo{HTMLVersion: "HTML5"},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{HTMLVersion: "HTML5"},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{HTMLVersion: "HTML4", Title: "Keep"},
			overlay: domain.PageInfo{HTMLVersion: "HTML5", Title: "Ignore"},
			want:    domain.PageInfo{HTMLVersion: "HTML5", Title: "Keep"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeHTMLVersion(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeHTMLVersion() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeHeadings(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "overwrites non-zero headings",
			base:    domain.PageInfo{HeadingH1: 1, HeadingH2: 2},
			overlay: domain.PageInfo{HeadingH1: 5, HeadingH3: 3},
			want:    domain.PageInfo{HeadingH1: 5, HeadingH2: 2, HeadingH3: 3},
		},
		{
			name:    "preserves base when overlay zero",
			base:    domain.PageInfo{HeadingH4: 4, HeadingH5: 5, HeadingH6: 6},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{HeadingH4: 4, HeadingH5: 5, HeadingH6: 6},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{HeadingH1: 1, Title: "Keep"},
			overlay: domain.PageInfo{HeadingH1: 9, Title: "Ignore"},
			want:    domain.PageInfo{HeadingH1: 9, Title: "Keep"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeHeadings(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeHeadings() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeLinkCounts(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "sums all link counts",
			base:    domain.PageInfo{InternalLinks: 3, ExternalLinks: 5, InaccessibleLinks: 1},
			overlay: domain.PageInfo{InternalLinks: 2, ExternalLinks: 4, InaccessibleLinks: 3},
			want:    domain.PageInfo{InternalLinks: 5, ExternalLinks: 9, InaccessibleLinks: 4},
		},
		{
			name:    "zero overlay adds nothing",
			base:    domain.PageInfo{InternalLinks: 10},
			overlay: domain.PageInfo{},
			want:    domain.PageInfo{InternalLinks: 10},
		},
		{
			name:    "zero base receives overlay values",
			base:    domain.PageInfo{},
			overlay: domain.PageInfo{InternalLinks: 7, ExternalLinks: 3},
			want:    domain.PageInfo{InternalLinks: 7, ExternalLinks: 3},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{InternalLinks: 1, Title: "Keep"},
			overlay: domain.PageInfo{InternalLinks: 2, Title: "Ignore"},
			want:    domain.PageInfo{InternalLinks: 3, Title: "Keep"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeLinkCounts(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeLinkCounts() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestMergeLoginForm(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "true OR false is true",
			base:    domain.PageInfo{HasLoginForm: true},
			overlay: domain.PageInfo{HasLoginForm: false},
			want:    domain.PageInfo{HasLoginForm: true},
		},
		{
			name:    "false OR true is true",
			base:    domain.PageInfo{HasLoginForm: false},
			overlay: domain.PageInfo{HasLoginForm: true},
			want:    domain.PageInfo{HasLoginForm: true},
		},
		{
			name:    "false OR false is false",
			base:    domain.PageInfo{HasLoginForm: false},
			overlay: domain.PageInfo{HasLoginForm: false},
			want:    domain.PageInfo{HasLoginForm: false},
		},
		{
			name:    "does not touch other fields",
			base:    domain.PageInfo{HasLoginForm: false, Title: "Keep"},
			overlay: domain.PageInfo{HasLoginForm: true, Title: "Ignore"},
			want:    domain.PageInfo{HasLoginForm: true, Title: "Keep"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.MergeLoginForm(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("MergeLoginForm() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDefaultMerge(t *testing.T) {
	tests := []struct {
		name    string
		base    domain.PageInfo
		overlay domain.PageInfo
		want    domain.PageInfo
	}{
		{
			name:    "merges all fields from zero base",
			base:    domain.PageInfo{},
			overlay: fullPageInfo,
			want:    fullPageInfo,
		},
		{
			name:    "zero overlay preserves base",
			base:    fullPageInfo,
			overlay: domain.PageInfo{},
			want:    fullPageInfo,
		},
		{
			name: "link counts sum while other fields overwrite",
			base: domain.PageInfo{
				Title:         "Old",
				InternalLinks: 3,
				ExternalLinks: 5,
			},
			overlay: domain.PageInfo{
				Title:         "New",
				InternalLinks: 2,
				ExternalLinks: 4,
			},
			want: domain.PageInfo{
				Title:         "New",
				InternalLinks: 5,
				ExternalLinks: 9,
			},
		},
	}

	merge := application.DefaultMerge()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := merge(tt.base, tt.overlay)
			if got != tt.want {
				t.Errorf("DefaultMerge() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
