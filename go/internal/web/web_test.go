package web_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"yieldcast/internal/store"
	"yieldcast/internal/web"
)

const fixtureRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
<title>Example Cast</title>
<item><title>First Episode</title><guid>ep-1</guid><enclosure url="https://example.com/ep1.mp3" type="audio/mpeg"/></item>
<item><title>Second Episode</title><guid>ep-2</guid><enclosure url="https://example.com/ep2.mp3" type="audio/mpeg"/></item>
</channel></rss>`

func TestImportFeedAndRender(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	feed, err := st.CreateFeed("https://example.com/feed.xml", "Example Cast")
	if err != nil {
		t.Fatal(err)
	}
	n, err := web.ImportFeed(st, feed.ID, fixtureRSS)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected 2 episodes imported, got %d", n)
	}
	// Re-import is idempotent: no duplicates.
	n, err = web.ImportFeed(st, feed.ID, fixtureRSS)
	if err != nil || n != 2 {
		t.Fatalf("re-import: n=%d err=%v", n, err)
	}
	episodes, _ := st.ListEpisodes()
	if len(episodes) != 2 {
		t.Fatalf("expected 2 stored episodes, got %d", len(episodes))
	}

	srv := &web.Server{Store: st}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("index status %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "First Episode") || !strings.Contains(body, "Example Cast") {
		t.Fatal("index should render the feed and its episodes")
	}

	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/episodes/99999", nil))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "episode_not_found") {
		t.Fatalf("missing episode should return the standard error format, got %d %s", rec.Code, rec.Body.String())
	}
}
