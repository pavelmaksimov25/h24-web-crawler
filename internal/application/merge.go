package application

import "github.com/pavelmaksimov25/h24-web-crawler/internal/domain"

// MergeFunc combines two PageInfo values, folding overlay into base.
type MergeFunc func(base, overlay domain.PageInfo) domain.PageInfo

// ChainMerge composes multiple MergeFuncs into one.
// Each function receives the accumulated base and the original overlay.
func ChainMerge(funcs ...MergeFunc) MergeFunc {
	return func(base, overlay domain.PageInfo) domain.PageInfo {
		for _, fn := range funcs {
			base = fn(base, overlay)
		}
		return base
	}
}

// MergeURL overwrites URL if overlay is non-empty.
func MergeURL(base, overlay domain.PageInfo) domain.PageInfo {
	if overlay.URL != "" {
		base.URL = overlay.URL
	}
	return base
}

// MergeTitle overwrites Title if overlay is non-empty.
func MergeTitle(base, overlay domain.PageInfo) domain.PageInfo {
	if overlay.Title != "" {
		base.Title = overlay.Title
	}
	return base
}

// MergeHTMLVersion overwrites HTMLVersion if overlay is non-empty.
func MergeHTMLVersion(base, overlay domain.PageInfo) domain.PageInfo {
	if overlay.HTMLVersion != "" {
		base.HTMLVersion = overlay.HTMLVersion
	}
	return base
}

// MergeHeadings overwrites each heading level if the overlay value is non-zero.
func MergeHeadings(base, overlay domain.PageInfo) domain.PageInfo {
	if overlay.HeadingH1 != 0 {
		base.HeadingH1 = overlay.HeadingH1
	}
	if overlay.HeadingH2 != 0 {
		base.HeadingH2 = overlay.HeadingH2
	}
	if overlay.HeadingH3 != 0 {
		base.HeadingH3 = overlay.HeadingH3
	}
	if overlay.HeadingH4 != 0 {
		base.HeadingH4 = overlay.HeadingH4
	}
	if overlay.HeadingH5 != 0 {
		base.HeadingH5 = overlay.HeadingH5
	}
	if overlay.HeadingH6 != 0 {
		base.HeadingH6 = overlay.HeadingH6
	}
	return base
}

// MergeLinkCounts sums InternalLinks, ExternalLinks, and InaccessibleLinks.
func MergeLinkCounts(base, overlay domain.PageInfo) domain.PageInfo {
	base.InternalLinks += overlay.InternalLinks
	base.ExternalLinks += overlay.ExternalLinks
	base.InaccessibleLinks += overlay.InaccessibleLinks
	return base
}

// MergeLoginForm applies boolean OR for HasLoginForm.
func MergeLoginForm(base, overlay domain.PageInfo) domain.PageInfo {
	base.HasLoginForm = base.HasLoginForm || overlay.HasLoginForm
	return base
}

// DefaultMerge returns a composed merge with explicit per-field semantics:
// strings overwrite if non-empty, headings overwrite if non-zero,
// link counts sum, and login form uses boolean OR.
func DefaultMerge() MergeFunc {
	return ChainMerge(MergeURL, MergeTitle, MergeHTMLVersion, MergeHeadings, MergeLinkCounts, MergeLoginForm)
}
