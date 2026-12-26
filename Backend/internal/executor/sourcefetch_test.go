package executor

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"araneae-go/internal/executor/store"

	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestFetchAndEmitRSSFetchesArticleContent(t *testing.T) {
	var sawBrowserUA, sawReferer bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed.xml":
			w.Header().Set("Content-Type", "application/rss+xml")
			_, _ = w.Write([]byte(`<rss version="2.0"><channel><item>
				<title>Long article</title>
				<link>` + "http://" + r.Host + `/article</link>
				<guid>item-1</guid>
				<pubDate>Sat, 18 Jul 2026 04:00:00 GMT</pubDate>
				<description>Short feed summary.</description>
			</item></channel></rss>`))
		case "/article":
			sawBrowserUA = strings.Contains(r.UserAgent(), "Mozilla/5.0")
			sawReferer = strings.Contains(r.Referer(), "/feed.xml")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head><title>Ignore</title></head><body>
				<nav>Navigation should not be selected.</nav>
				<article>
					<p>This is the first paragraph of a full article body with enough detail for extraction and storage.</p>
					<p>This is the second paragraph of the article body, adding enough natural language content to pass the minimum length threshold and verify that the extractor keeps multiple paragraphs.</p>
					<p>This is the third paragraph with additional context so the crawler records useful body text instead of only the RSS summary.</p>
				</article>
			</body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	sinkDir := t.TempDir()
	out, err := fetchAndEmit(context.Background(), "rss", server.URL+"/feed.xml", sinkDir)
	if err != nil {
		t.Fatalf("fetchAndEmit failed: %v", err)
	}
	if !strings.Contains(out, "fetched 1 items") {
		t.Fatalf("unexpected output: %s", out)
	}
	if !sawBrowserUA {
		t.Fatal("article request did not use a browser-like user-agent")
	}
	if !sawReferer {
		t.Fatal("article request did not send feed referer")
	}

	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatalf("decode structured payload: %v", err)
	}
	content, _ := payload.Data["content"].(string)
	if !strings.Contains(content, "full article body") || !strings.Contains(content, "third paragraph") {
		t.Fatalf("expected fetched article body, got: %q", content)
	}
	if status, _ := payload.Data["content_status"].(string); status != "article_fetched" {
		t.Fatalf("expected article_fetched status, got %q", status)
	}
}

func TestNormalizePublishedAtCanonicalizesRSSAndRejectsUndatedValues(t *testing.T) {
	if got := normalizePublishedAt("Tue, 28 Jul 2026 06:33:26 +1000"); got != "2026-07-27T20:33:26Z" {
		t.Fatalf("RSS date normalized to %q", got)
	}
	if got := normalizePublishedAt("2026-07-28T06:33:26Z"); got != "2026-07-28T06:33:26Z" {
		t.Fatalf("Atom date normalized to %q", got)
	}
	for raw, want := range map[string]string{
		"Wed, 23 Dec 26 12:00:00 +0000": "2026-12-23T12:00:00Z",
		"Mon, 23 Nov 26 16:30:00 -0500": "2026-11-23T21:30:00Z",
		"Wed, 2 Dec 26 12:00:00 GMT":    "2026-12-02T12:00:00Z",
	} {
		if got := normalizePublishedAt(raw); got != want {
			t.Fatalf("two-digit year %q normalized to %q, want %q", raw, got, want)
		}
	}
	if got := normalizePublishedAt("not a date"); got != "" {
		t.Fatalf("invalid date normalized to %q", got)
	}
}

func TestNormalizedSourceItemIDVersionsGUIDBackedItems(t *testing.T) {
	if got := normalizedSourceItemID("guid-1", "https://example.com/article", "title", "Tue, 28 Jul 2026 06:33:26 +1000"); got != "guid-1#published_at_v1" {
		t.Fatalf("normalized source id=%q", got)
	}
}

func TestFetchAndEmitRSSFallsBackToSummaryWhenArticleBlocked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed.xml":
			w.Header().Set("Content-Type", "application/rss+xml")
			_, _ = w.Write([]byte(`<rss version="2.0"><channel><item>
				<title>Blocked article</title>
				<link>` + "http://" + r.Host + `/blocked</link>
				<guid>item-2</guid>
				<description>Summary remains available.</description>
			</item></channel></rss>`))
		case "/blocked":
			http.Error(w, "blocked", http.StatusForbidden)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	sinkDir := t.TempDir()
	if _, err := fetchAndEmit(context.Background(), "rss", server.URL+"/feed.xml", sinkDir); err != nil {
		t.Fatalf("fetchAndEmit failed: %v", err)
	}

	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatalf("decode structured payload: %v", err)
	}
	if content, _ := payload.Data["content"].(string); content != "Summary remains available." {
		t.Fatalf("expected summary fallback, got %q", content)
	}
	if status, _ := payload.Data["content_status"].(string); status != "feed_content" {
		t.Fatalf("expected feed_content status, got %q", status)
	}
}

func TestEmitRSSHonorsTaskFetchBudget(t *testing.T) {
	var articleRequests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/article" {
			articleRequests++
		}
		_, _ = w.Write([]byte("unexpected article fetch"))
	}))
	defer server.Close()

	raw := []byte(`<rss version="2.0"><channel>
		<item><title>one</title><link>` + server.URL + `/article</link><guid>one</guid><description>one</description></item>
		<item><title>two</title><link>` + server.URL + `/article</link><guid>two</guid><description>two</description></item>
	</channel></rss>`)
	sinkDir := t.TempDir()
	count, err := emitRSS(context.Background(), raw, server.URL+"/feed.xml", sinkDir, sourceFetchOptions{
		MaxItems:           1,
		FetchArticleBodies: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d, want 1", count)
	}
	if articleRequests != 0 {
		t.Fatalf("article requests=%d, want 0", articleRequests)
	}
}

func TestEmitRSSCarriesCatalogSourceMetadata(t *testing.T) {
	raw := []byte(`<rss version="2.0"><channel><item>
		<title>Tech item</title><link>https://example.com/tech</link><guid>tech-1</guid><description>Summary.</description>
	</item></channel></rss>`)
	sinkDir := t.TempDir()
	count, err := emitRSS(context.Background(), raw, "https://example.com/feed.xml", sinkDir, sourceFetchOptions{
		FetchArticleBodies: false,
		SourceMetadata: map[string]any{
			"source_id":       "vendor-blog",
			"source_name":     "Vendor Blog",
			"source_category": "technology",
			"source_tags":     []any{"ai", "company-update"},
			"source_catalog":  map[string]any{"id": "news-brief-global", "version": "v2", "source_id": "vendor-blog"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d, want 1", count)
	}
	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data["source_id"] != "vendor-blog" || payload.Data["source_category"] != "technology" {
		t.Fatalf("source metadata not carried into item: %#v", payload.Data)
	}
	if _, ok := payload.Data["source_catalog"].(map[string]any); !ok {
		t.Fatalf("source_catalog missing from item: %#v", payload.Data["source_catalog"])
	}
}

func TestEmitAtomPrefersPublishedTimeOverUpdatedTime(t *testing.T) {
	raw := []byte(`<feed xmlns="http://www.w3.org/2005/Atom"><entry>
		<title>Atom article</title><id>atom-1</id><link href="https://example.com/atom"/>
		<published>2026-07-28T01:02:03Z</published><updated>2026-07-28T05:06:07Z</updated>
		<summary>Summary.</summary></entry></feed>`)
	sinkDir := t.TempDir()
	count, err := emitRSS(context.Background(), raw, "https://example.com/feed", sinkDir, sourceFetchOptions{FetchArticleBodies: false})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d, want 1", count)
	}
	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatal(err)
	}
	if got := payload.Data["published_at"]; got != "2026-07-28T01:02:03Z" {
		t.Fatalf("published_at=%v, want Atom published time", got)
	}
}

func TestFetchAndEmitPageCrawlsArticleLinks(t *testing.T) {
	var sawReferer bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/news":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><body>
				<nav><a href="/about">About us</a></nav>
				<main>
					<a href="/news/2026/07/product-launch">Important product launch</a>
				</main>
			</body></html>`))
		case "/news/2026/07/product-launch":
			sawReferer = strings.Contains(r.Referer(), "/news")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<!doctype html><html><head>
				<meta property="og:title" content="Official product launch">
				<meta name="description" content="A concise launch summary.">
				<meta property="article:published_time" content="2026-07-30T08:00:00Z">
			</head><body><article>
				<p>This official announcement includes enough detail about the product launch for the page crawler to keep it as evidence text.</p>
				<p>The second paragraph adds rollout timing, platform context, customer impact, and other useful content that should survive extraction.</p>
				<p>The third paragraph gives more specific detail so the extracted article body passes the minimum useful length threshold.</p>
			</article></body></html>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	sinkDir := t.TempDir()
	out, err := fetchAndEmit(context.Background(), "page", server.URL+"/news", sinkDir)
	if err != nil {
		t.Fatalf("fetchAndEmit page failed: %v", err)
	}
	if !strings.Contains(out, "fetched 1 items") {
		t.Fatalf("unexpected output: %s", out)
	}
	if !sawReferer {
		t.Fatal("article request did not send page referer")
	}

	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatalf("decode structured payload: %v", err)
	}
	if title, _ := payload.Data["title"].(string); title != "Official product launch" {
		t.Fatalf("unexpected title %q", title)
	}
	if publishedAt, _ := payload.Data["published_at"].(string); publishedAt != "2026-07-30T08:00:00Z" {
		t.Fatalf("unexpected published_at %q", publishedAt)
	}
	if status, _ := payload.Data["content_status"].(string); status != "article_fetched" {
		t.Fatalf("expected article_fetched status, got %q", status)
	}
	content, _ := payload.Data["content"].(string)
	if !strings.Contains(content, "third paragraph") {
		t.Fatalf("expected article body, got %q", content)
	}
}

func TestEmitJSONAPIUsesRecordPathAndNormalizesEvidenceFields(t *testing.T) {
	raw := []byte(`{
		"vulnerabilities": [
			{
				"cveID": "CVE-2026-0001",
				"vulnerabilityName": "Example product vulnerability",
				"shortDescription": "A vendor product has a known exploited vulnerability.",
				"dateAdded": "2026-07-30"
			}
		]
	}`)
	sinkDir := t.TempDir()
	count, err := emitJSONAPI(raw, "https://example.com/kev.json", sinkDir, sourceFetchOptions{JSONRecordPath: "vulnerabilities"})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("count=%d, want 1", count)
	}
	event := readFirstSinkEvent(t, filepath.Join(sinkDir, "events.jsonl"))
	var payload struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(event.Data, &payload); err != nil {
		t.Fatalf("decode structured payload: %v", err)
	}
	if title, _ := payload.Data["title"].(string); title != "Example product vulnerability" {
		t.Fatalf("unexpected title %q", title)
	}
	if publishedAt, _ := payload.Data["published_at"].(string); publishedAt != "2026-07-30" {
		t.Fatalf("unexpected published_at %q", publishedAt)
	}
	if id, _ := payload.Data["id"].(string); id != "CVE-2026-0001" {
		t.Fatalf("unexpected id %q", id)
	}
}

func TestSourceFetchUsesConditionalRequestAndPersistsValidators(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Header.Get("If-None-Match") == `"feed-v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"feed-v1"`)
		w.Header().Set("Last-Modified", "Sun, 26 Jul 2026 00:00:00 GMT")
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><item><title>Cached item</title><guid>cached-1</guid><description>Summary.</description></item></channel></rss>`))
	}))
	defer server.Close()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "executor.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&store.SourceFetchState{}); err != nil {
		t.Fatal(err)
	}
	app := &App{db: db, log: zap.NewNop()}
	if _, err := app.fetchAndEmitSource(context.Background(), "rss", server.URL, t.TempDir(), "task-cached", defaultSourceFetchOptions()); err != nil {
		t.Fatal(err)
	}
	out, err := app.fetchAndEmitSource(context.Background(), "rss", server.URL, t.TempDir(), "task-cached", defaultSourceFetchOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "source not modified (conditional request)" {
		t.Fatalf("unexpected conditional result: %q", out)
	}
	if requests != 2 {
		t.Fatalf("requests=%d, want 2", requests)
	}
	var state store.SourceFetchState
	if err := db.First(&state, "task_id = ?", "task-cached").Error; err != nil {
		t.Fatal(err)
	}
	if state.ETag != `"feed-v1"` || state.ConsecutiveFailures != 0 || state.LastStatus != http.StatusNotModified {
		t.Fatalf("unexpected source state: %#v", state)
	}
}

func TestSourceFetchReplacesSinkOnSuccessfulRetry(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><item><title>Refresh ` + string(rune('0'+requests)) + `</title><guid>refresh-` + string(rune('0'+requests)) + `</guid></item></channel></rss>`))
	}))
	defer server.Close()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "executor.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&store.SourceFetchState{}); err != nil {
		t.Fatal(err)
	}
	app := &App{db: db, log: zap.NewNop()}
	sinkDir := t.TempDir()
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := app.fetchAndEmitSource(context.Background(), "rss", server.URL, sinkDir, "task-refresh", defaultSourceFetchOptions()); err != nil {
			t.Fatalf("fetch attempt %d: %v", attempt+1, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(sinkDir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(strings.TrimSpace(string(raw)), "\n") + 1; lines != 1 {
		t.Fatalf("sink lines after retry = %d, want 1", lines)
	}
	if requests != 2 {
		t.Fatalf("requests=%d, want 2", requests)
	}
}

func readFirstSinkEvent(t *testing.T, path string) sinkEnvelope {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open sink file: %v", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		t.Fatalf("missing sink event: %v", scanner.Err())
	}
	var event sinkEnvelope
	if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
		t.Fatalf("decode sink event: %v", err)
	}
	return event
}
