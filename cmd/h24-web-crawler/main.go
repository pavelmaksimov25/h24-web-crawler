package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/config"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/fetcher"
	infrahttp "github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/http"
	linkChecker "github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/link_checker"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/safedialer"
	"github.com/pavelmaksimov25/h24-web-crawler/templates"
)

func main() {
	_ = godotenv.Load()

	cfg := config.LoadConfig()

	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))

	safeTransport := &http.Transport{
		DialContext: safedialer.New().DialContext,
	}

	httpClient := &http.Client{Timeout: cfg.FetchTimeout, Transport: safeTransport}
	pageFetcher := fetcher.NewHTTPFetcher(httpClient, fetcher.WithMaxBodySize(cfg.MaxResponseBody))

	linkCheckClient := &http.Client{Timeout: cfg.LinkCheckTimeout, Transport: safeTransport}
	httpLinkChecker := linkChecker.NewHTTPLinkChecker(linkCheckClient, 10)

	pageAnalyzer := application.NewCompositeAnalyzer(application.DefaultMerge(),
		analyzer.NewHTMLVersionAnalyzer(),
		analyzer.NewPageTitleAnalyzer(),
		analyzer.NewHeadingAnalyzer(),
		analyzer.NewLoginFormAnalyzer(),
		analyzer.NewLinkAnalyzer(httpLinkChecker),
	)

	webCrawler := application.NewWebPageCrawler(pageFetcher, pageAnalyzer, cfg.CrawlTimeout)

	handler := infrahttp.NewHandler(webCrawler, tmpl)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":" + cfg.Port
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
