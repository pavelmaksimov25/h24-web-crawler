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
        class NodeAnalyzer {
            <<interface>>
            +AnalyzeNode(ctx, doc, pageURL) PageInfo, error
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
        class WebPageCrawler {
            -fetcher Fetcher
            -analyzer Analyzer
            -timeout Duration
            +Crawl(ctx, url) PageInfo, error
        }
        class CompositeAnalyzer {
            -analyzers []Analyzer
            -mergeFunc MergeFunc
            +Analyze(ctx, htmlBody, pageURL) PageInfo, error
        }
        class MergeFunc {
            <<function type>>
            (base, overlay PageInfo) PageInfo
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
    CompositeAnalyzer --> MergeFunc : uses
    LinkAnalyzer --> LinkChecker : uses
    Handler --> Crawler : uses
```

## Dependency Flow

```
domain          (interfaces + models, zero dependencies)
  ^
application     (orchestration: WebPageCrawler, CompositeAnalyzer)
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
  |-- merge results in registration order (via MergeFunc)
```

## Composable Merge Strategy

Results from concurrent analyzers are merged using a `MergeFunc`. The default merge (`DefaultMerge`) composes field-level functions via `ChainMerge`, each with explicit semantics:

| Function | Fields | Strategy |
|---|---|---|
| `MergeURL` | URL | overwrite if non-empty |
| `MergeTitle` | Title | overwrite if non-empty |
| `MergeHTMLVersion` | HTMLVersion | overwrite if non-empty |
| `MergeHeadings` | HeadingH1–H6 | overwrite if non-zero |
| `MergeLinkCounts` | InternalLinks, ExternalLinks, InaccessibleLinks | sum |
| `MergeLoginForm` | HasLoginForm | boolean OR |

Custom strategies can be assembled by composing different field-level functions via `ChainMerge` or passing any `MergeFunc` to `NewCompositeAnalyzer`.
