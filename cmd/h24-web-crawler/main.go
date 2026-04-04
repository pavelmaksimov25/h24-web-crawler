package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/fetcher"
	infrahttp "github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/http"
	linkChecker "github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/link_checker"
	"github.com/pavelmaksimov25/h24-web-crawler/templates"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))

	httpClient := &http.Client{Timeout: 10 * time.Second}
	pageFetcher := fetcher.NewHTTPFetcher(httpClient)

	linkCheckClient := &http.Client{Timeout: 5 * time.Second}
	httpLinkChecker := linkChecker.NewHTTPLinkChecker(linkCheckClient, 10)

	pageAnalyzer := application.NewCompositeAnalyzer(application.DefaultMerge(),
		analyzer.NewHTMLVersionAnalyzer(),
		analyzer.NewPageTitleAnalyzer(),
		analyzer.NewHeadingAnalyzer(),
		analyzer.NewLoginFormAnalyzer(),
		analyzer.NewLinkAnalyzer(httpLinkChecker),
	)

	crawlTimeout := 30 * time.Second
	if val := os.Getenv("HTTP_CLIENT_TIMEOUT"); val != "" {
		if sec, err := strconv.Atoi(val); err == nil && sec > 0 {
			crawlTimeout = time.Duration(sec) * time.Second
		}
	}

	webCrawler := application.NewWebPageCrawler(pageFetcher, pageAnalyzer, crawlTimeout)

	handler := infrahttp.NewHandler(webCrawler, tmpl)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":" + port
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
