# Architecture

## Class Diagram

```mermaid
classDiagram
    direction TB

    namespace domain {
        class Fetcher {
            <<interface>>
            +Fetch(ctx, url) string, error
        }
        class Analyzer {
            <<interface>>
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
        }
        class Crawler {
            <<interface>>
            +Crawl(ctx, url) PageInfo, error
        }
        class LinkChecker {
            <<interface>>
            +CheckLinks(ctx, urls) int, error
        }
        class PageInfo {
            +URL string
            +Title string
            +HTMLVersion string
            +HeadingH1~H6 int
            +InternalLinks int
            +ExternalLinks int
            +InaccessibleLinks int
            +HasLoginForm bool
        }
    }

    namespace application {
        class NodeAnalyzer {
            <<interface>>
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class WebPageCrawler {
            -fetcher Fetcher
            -analyzer Analyzer
            -timeout Duration
            +Crawl(ctx, url) PageInfo, error
        }
        class CompositeAnalyzer {
            -analyzers []Analyzer
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
        }
    }

    namespace infrastructure {
        class HTTPFetcher {
            -client *http.Client
            +Fetch(ctx, url) string, error
        }
        class HTTPLinkChecker {
            -client *http.Client
            -maxWorkers int
            +CheckLinks(ctx, urls) int, error
        }
        class HtmlVersionAnalyzer {
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class PageTitleAnalyzer {
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class HeadingAnalyzer {
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class LoginFormAnalyzer {
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class LinkAnalyzer {
            -checker LinkChecker
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
        }
        class Handler {
            -crawler Crawler
            -tmpl *template.Template
            +RegisterRoutes(mux)
        }
    }

    %% Domain interface implementations
    HTTPFetcher ..|> Fetcher
    HTTPLinkChecker ..|> LinkChecker
    WebPageCrawler ..|> Crawler

    %% Analyzer interface implementations
    HtmlVersionAnalyzer ..|> Analyzer
    PageTitleAnalyzer ..|> Analyzer
    HeadingAnalyzer ..|> Analyzer
    LoginFormAnalyzer ..|> Analyzer
    LinkAnalyzer ..|> Analyzer
    CompositeAnalyzer ..|> Analyzer

    %% NodeAnalyzer implementations (parse-once optimization)
    HtmlVersionAnalyzer ..|> NodeAnalyzer
    PageTitleAnalyzer ..|> NodeAnalyzer
    HeadingAnalyzer ..|> NodeAnalyzer
    LoginFormAnalyzer ..|> NodeAnalyzer
    LinkAnalyzer ..|> NodeAnalyzer

    %% Composition relationships
    WebPageCrawler --> Fetcher : uses
    WebPageCrawler --> Analyzer : uses
    CompositeAnalyzer --> "many" Analyzer : orchestrates
    CompositeAnalyzer ..> NodeAnalyzer : type-asserts
    LinkAnalyzer --> LinkChecker : uses
    Handler --> Crawler : uses
```

## Dependency Flow

```
domain          (interfaces + models, zero dependencies)
  ^
application     (orchestration: WebPageCrawler, CompositeAnalyzer, NodeAnalyzer)
  ^
infrastructure  (implementations: fetcher, analyzers, link_checker, http handler)
```

**Rule:** dependencies point inward. Infrastructure implements domain interfaces and may depend on application. Application depends only on domain. Domain imports nothing from other internal packages.

## Concurrent Analyzer Pipeline

```
CompositeAnalyzer.Analyze(htmlBody)
  |
  |-- html.Parse(htmlBody)          <- parse once
  |
  |-- goroutine: HtmlVersionAnalyzer.AnalyzeNode(doc)  \
  |-- goroutine: PageTitleAnalyzer.AnalyzeNode(doc)      |
  |-- goroutine: HeadingAnalyzer.AnalyzeNode(doc)        |-- concurrent
  |-- goroutine: LoginFormAnalyzer.AnalyzeNode(doc)      |
  |-- goroutine: LinkAnalyzer.AnalyzeNode(doc)          /
  |
  |-- WaitGroup.Wait()
  |
  |-- merge results in registration order
```
