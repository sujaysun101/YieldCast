// Package store is YieldCast's SQLite persistence layer (stack spec 4.26:
// local-first worker pipeline, SQLite store, embedded migrations).
package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB *sql.DB
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS feeds (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT NOT NULL UNIQUE,
		title TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	);`,
	`CREATE TABLE IF NOT EXISTS episodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		feed_id INTEGER NOT NULL REFERENCES feeds(id),
		guid TEXT NOT NULL UNIQUE,
		title TEXT NOT NULL,
		audio_url TEXT NOT NULL DEFAULT '',
		transcript TEXT NOT NULL DEFAULT '',
		summary TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	);`,
	`CREATE TABLE IF NOT EXISTS jobs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		episode_id INTEGER NOT NULL REFERENCES episodes(id),
		stage TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'queued',
		attempts INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`,
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: one writer at a time, no lock surprises.
	s := &Store{DB: db}
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return nil, fmt.Errorf("migration failed: %w", err)
		}
	}
	return s, nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

type Feed struct {
	ID    int64
	URL   string
	Title string
}

type Episode struct {
	ID        int64
	FeedID    int64
	GUID      string
	Title     string
	AudioURL  string
	Transcript string
	Summary   string
}

type Job struct {
	ID       int64
	EpisodeID int64
	Stage    string
	Status   string
	Attempts int
	Error    string
}

func (s *Store) CreateFeed(url, title string) (Feed, error) {
	res, err := s.DB.Exec(`INSERT INTO feeds(url, title, created_at) VALUES(?,?,?)`, url, title, now())
	if err != nil {
		return Feed{}, err
	}
	id, _ := res.LastInsertId()
	return Feed{ID: id, URL: url, Title: title}, nil
}

func (s *Store) ListFeeds() ([]Feed, error) {
	rows, err := s.DB.Query(`SELECT id, url, title FROM feeds ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.URL, &f.Title); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) UpsertEpisode(feedID int64, guid, title, audioURL string) (Episode, error) {
	_, err := s.DB.Exec(
		`INSERT INTO episodes(feed_id, guid, title, audio_url, created_at) VALUES(?,?,?,?,?)
		 ON CONFLICT(guid) DO UPDATE SET title=excluded.title, audio_url=excluded.audio_url`,
		feedID, guid, title, audioURL, now())
	if err != nil {
		return Episode{}, err
	}
	return s.GetEpisodeByGUID(guid)
}

func (s *Store) GetEpisodeByGUID(guid string) (Episode, error) {
	var e Episode
	err := s.DB.QueryRow(
		`SELECT id, feed_id, guid, title, audio_url, transcript, summary FROM episodes WHERE guid=?`, guid).
		Scan(&e.ID, &e.FeedID, &e.GUID, &e.Title, &e.AudioURL, &e.Transcript, &e.Summary)
	return e, err
}

func (s *Store) GetEpisode(id int64) (Episode, error) {
	var e Episode
	err := s.DB.QueryRow(
		`SELECT id, feed_id, guid, title, audio_url, transcript, summary FROM episodes WHERE id=?`, id).
		Scan(&e.ID, &e.FeedID, &e.GUID, &e.Title, &e.AudioURL, &e.Transcript, &e.Summary)
	return e, err
}

func (s *Store) ListEpisodes() ([]Episode, error) {
	rows, err := s.DB.Query(`SELECT id, feed_id, guid, title, audio_url, transcript, summary FROM episodes ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Episode
	for rows.Next() {
		var e Episode
		if err := rows.Scan(&e.ID, &e.FeedID, &e.GUID, &e.Title, &e.AudioURL, &e.Transcript, &e.Summary); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) SetTranscript(episodeID int64, transcript string) error {
	_, err := s.DB.Exec(`UPDATE episodes SET transcript=? WHERE id=?`, transcript, episodeID)
	return err
}

func (s *Store) SetSummary(episodeID int64, summary string) error {
	_, err := s.DB.Exec(`UPDATE episodes SET summary=? WHERE id=?`, summary, episodeID)
	return err
}

func (s *Store) EnqueueJob(episodeID int64, stage string) (Job, error) {
	res, err := s.DB.Exec(
		`INSERT INTO jobs(episode_id, stage, status, created_at, updated_at) VALUES(?,?,'queued',?,?)`,
		episodeID, stage, now(), now())
	if err != nil {
		return Job{}, err
	}
	id, _ := res.LastInsertId()
	return Job{ID: id, EpisodeID: episodeID, Stage: stage, Status: "queued"}, nil
}

// ClaimNextJob atomically takes the oldest queued job and marks it running.
// A single-process worker pool plus SQLite's single writer make the
// read-then-update safe here; the status guard keeps it correct if a
// second claimant ever appears.
func (s *Store) ClaimNextJob() (Job, bool, error) {
	var j Job
	err := s.DB.QueryRow(
		`SELECT id, episode_id, stage, status, attempts, error FROM jobs WHERE status='queued' ORDER BY id LIMIT 1`).
		Scan(&j.ID, &j.EpisodeID, &j.Stage, &j.Status, &j.Attempts, &j.Error)
	if err == sql.ErrNoRows {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	res, err := s.DB.Exec(
		`UPDATE jobs SET status='running', attempts=attempts+1, updated_at=? WHERE id=? AND status='queued'`,
		now(), j.ID)
	if err != nil {
		return Job{}, false, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Job{}, false, nil
	}
	j.Status = "running"
	j.Attempts++
	return j, true, nil
}

func (s *Store) CompleteJob(id int64) error {
	_, err := s.DB.Exec(`UPDATE jobs SET status='completed', error='', updated_at=? WHERE id=?`, now(), id)
	return err
}

func (s *Store) FailJob(id int64, errText string) error {
	_, err := s.DB.Exec(`UPDATE jobs SET status='failed', error=?, updated_at=? WHERE id=?`, errText, now(), id)
	return err
}

// RequeueJob returns a failed job to the queue for a deliberate retry.
// Retries are explicit operator actions, never silent loops.
func (s *Store) RequeueJob(id int64) error {
	_, err := s.DB.Exec(`UPDATE jobs SET status='queued', error='', updated_at=? WHERE id=? AND status='failed'`, now(), id)
	return err
}

// RecoverRunningJobs makes a restarted process safe: jobs left 'running'
// by a crash go back to 'queued' so work resumes instead of vanishing.
func (s *Store) RecoverRunningJobs() (int64, error) {
	res, err := s.DB.Exec(`UPDATE jobs SET status='queued', updated_at=? WHERE status='running'`, now())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) GetJob(id int64) (Job, error) {
	var j Job
	err := s.DB.QueryRow(
		`SELECT id, episode_id, stage, status, attempts, error FROM jobs WHERE id=?`, id).
		Scan(&j.ID, &j.EpisodeID, &j.Stage, &j.Status, &j.Attempts, &j.Error)
	return j, err
}
