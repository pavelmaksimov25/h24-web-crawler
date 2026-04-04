package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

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
	handler.RegisterRoutes(mux, templates.StaticFiles)

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           infrahttp.RecoveryMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.CrawlTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer stop()
		<-sigCtx.Done()
		log.Printf("received shutdown signal, draining connections...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}()

	log.Printf("starting server on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
