// Package web serves YieldCast's HTMX operator UI and a small JSON API
// (stack spec 4.26: minimal server-rendered UI, no SPA).
package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"yieldcast/internal/feedsrc"
	"yieldcast/internal/store"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>YieldCast</title>
<script src="https://unpkg.com/htmx.org@2.0.4"></script></head>
<body>
<h1>YieldCast</h1>
<p>Podcast pipeline: feeds in, transcripts and summaries out. Local-first, one binary.</p>
<h2>Feeds</h2>
<ul>{{range .Feeds}}<li>{{.Title}} &mdash; {{.URL}}</li>{{else}}<li>No feeds yet.</li>{{end}}</ul>
<form method="post" action="/feeds">
  <input name="title" placeholder="Feed title" required>
  <input name="url" placeholder="Feed URL" required size="40">
  <button type="submit">Add feed</button>
</form>
<h2>Episodes</h2>
<ul>{{range .Episodes}}<li><strong>{{.Title}}</strong>
{{if .Summary}}<br>{{.Summary}}{{else}}<br><em>not processed yet</em>
<form method="post" action="/episodes/{{.ID}}/process"><button type="submit">Process</button></form>{{end}}
</li>{{else}}<li>No episodes yet. Import a feed from the CLI to add episodes.</li>{{end}}</ul>
</body></html>`))

type Server struct {
	Store *store.Store
	Log   *slog.Logger
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("POST /feeds", s.addFeed)
	mux.HandleFunc("POST /episodes/{id}/process", s.processEpisode)
	mux.HandleFunc("GET /api/v1/episodes/{id}", s.episodeJSON)
	return mux
}

func (s *Server) index(w http.ResponseWriter, _ *http.Request) {
	feeds, err := s.Store.ListFeeds()
	if err != nil {
		s.fail(w, "list feeds", err)
		return
	}
	episodes, err := s.Store.ListEpisodes()
	if err != nil {
		s.fail(w, "list episodes", err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, map[string]any{"Feeds": feeds, "Episodes": episodes})
}

func (s *Server) addFeed(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.fail(w, "parse form", err)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	url := strings.TrimSpace(r.FormValue("url"))
	if title == "" || url == "" {
		http.Error(w, "title and url are required", http.StatusBadRequest)
		return
	}
	if _, err := s.Store.CreateFeed(url, title); err != nil {
		s.fail(w, "create feed", err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) processEpisode(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad episode id", http.StatusBadRequest)
		return
	}
	if _, err := s.Store.GetEpisode(id); err != nil {
		http.Error(w, "episode not found", http.StatusNotFound)
		return
	}
	if _, err := s.Store.EnqueueJob(id, "transcribe"); err != nil {
		s.fail(w, "enqueue job", err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) episodeJSON(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad episode id", http.StatusBadRequest)
		return
	}
	ep, err := s.Store.GetEpisode(id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":      map[string]any{"code": "episode_not_found", "message": fmt.Sprintf("Episode %d does not exist.", id), "details": map[string]any{}},
			"request_id": r.Header.Get("x-request-id"),
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": ep.ID, "title": ep.Title, "audio_url": ep.AudioURL,
		"transcript": ep.Transcript, "summary": ep.Summary,
	})
}

func (s *Server) fail(w http.ResponseWriter, what string, err error) {
	if s.Log != nil {
		s.Log.Error("request failed", "what", what, "error", err)
	}
	http.Error(w, what+" failed", http.StatusInternalServerError)
}

// ImportFeed parses an RSS document and upserts its episodes.
func ImportFeed(st *store.Store, feedID int64, doc string) (int, error) {
	parsed, err := feedsrc.Parse(strings.NewReader(doc))
	if err != nil {
		return 0, err
	}
	for _, item := range parsed.Items {
		if _, err := st.UpsertEpisode(feedID, item.GUID, item.Title, item.AudioURL); err != nil {
			return 0, err
		}
	}
	return len(parsed.Items), nil
}
