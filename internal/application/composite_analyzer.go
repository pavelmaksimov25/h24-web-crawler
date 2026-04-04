package application

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// CompositeAnalyzer runs multiple Analyzer implementations and merges their partial results.
type CompositeAnalyzer struct {
	analyzers []domain.Analyzer
	mergeFunc MergeFunc
}

// NewCompositeAnalyzer creates a CompositeAnalyzer with the given merge strategy.
// If mergeFunc is nil, DefaultMerge is used.
func NewCompositeAnalyzer(mergeFunc MergeFunc, analyzers ...domain.Analyzer) *CompositeAnalyzer {
	if mergeFunc == nil {
		mergeFunc = DefaultMerge()
	}
	return &CompositeAnalyzer{analyzers: analyzers, mergeFunc: mergeFunc}
}

// analyzerResult holds the output of a single analyzer goroutine.
type analyzerResult struct {
	info domain.PageInfo
	err  error
}

// Analyze parses the HTML once, runs all child analyzers concurrently,
// and merges results in registration order. Returns the first error by index.
func (compositeAnalyzer *CompositeAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	if len(compositeAnalyzer.analyzers) == 0 {
		return domain.PageInfo{}, nil
	}

	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrParseFailed, err)
	}
	parsedDoc := domain.NewParsedDocument(doc)

	results := make([]analyzerResult, len(compositeAnalyzer.analyzers))
	var wg sync.WaitGroup

	for idx, a := range compositeAnalyzer.analyzers {
		wg.Add(1)
		go func(idx int, analyzer domain.Analyzer) {
			defer wg.Done()
			if nodeAnalyzer, ok := analyzer.(domain.NodeAnalyzer); ok {
				results[idx].info, results[idx].err = nodeAnalyzer.AnalyzeNode(ctx, parsedDoc, pageURL)
				return
			}
			results[idx].info, results[idx].err = analyzer.Analyze(ctx, htmlBody, pageURL) // fallback
		}(idx, a)
	}

	wg.Wait()

	var merged domain.PageInfo
	for _, res := range results {
		if res.err != nil {
			return domain.PageInfo{}, res.err
		}
		merged = compositeAnalyzer.mergeFunc(merged, res.info)
	}
	return merged, nil
}
