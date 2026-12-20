package pipeline_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"yieldcast/internal/pipeline"
	"yieldcast/internal/store"
)

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func seedEpisode(t *testing.T, st *store.Store) store.Episode {
	t.Helper()
	feed, err := st.CreateFeed("https://example.com/feed.xml", "Example Cast")
	if err != nil {
		t.Fatal(err)
	}
	ep, err := st.UpsertEpisode(feed.ID, "ep-1", "First Episode", "https://example.com/ep1.mp3")
	if err != nil {
		t.Fatal(err)
	}
	return ep
}

func TestFullPipelineProducesSummary(t *testing.T) {
	st := newStore(t)
	ep := seedEpisode(t, st)
	w := &pipeline.Worker{Store: st, Transcriber: pipeline.FixtureTranscriber{}, Summariser: pipeline.ExtractiveSummariser{}}
	if _, err := st.EnqueueJob(ep.ID, "transcribe"); err != nil {
		t.Fatal(err)
	}
	if err := w.Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetEpisode(ep.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Transcript == "" {
		t.Fatal("transcript not stored")
	}
	if got.Summary == "" {
		t.Fatal("summary not stored")
	}
}

type failingTranscriber struct{}

func (failingTranscriber) Transcribe(context.Context, string) (string, error) {
	return "", errors.New("provider down")
}

func TestFailureIsRecordedNotSwallowed(t *testing.T) {
	st := newStore(t)
	ep := seedEpisode(t, st)
	w := &pipeline.Worker{Store: st, Transcriber: failingTranscriber{}, Summariser: pipeline.ExtractiveSummariser{}}
	job, err := st.EnqueueJob(ep.ID, "transcribe")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Drain(context.Background()); err == nil {
		t.Fatal("expected drain to surface the stage error")
	}
	got, err := st.GetJob(job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "failed" || got.Error == "" {
		t.Fatalf("job should be failed with a recorded error, got %+v", got)
	}
	// Deliberate retry path: requeue, swap in a working transcriber, drain.
	if err := st.RequeueJob(job.ID); err != nil {
		t.Fatal(err)
	}
	w.Transcriber = pipeline.FixtureTranscriber{}
	if err := w.Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	ep2, _ := st.GetEpisode(ep.ID)
	if ep2.Summary == "" {
		t.Fatal("retry should complete the pipeline")
	}
}

func TestRecoverRunningJobs(t *testing.T) {
	st := newStore(t)
	ep := seedEpisode(t, st)
	job, _ := st.EnqueueJob(ep.ID, "transcribe")
	claimed, ok, err := st.ClaimNextJob()
	if err != nil || !ok || claimed.ID != job.ID {
		t.Fatalf("claim failed: ok=%v err=%v", ok, err)
	}
	n, err := st.RecoverRunningJobs()
	if err != nil || n != 1 {
		t.Fatalf("expected 1 recovered job, got %d, err %v", n, err)
	}
	got, _ := st.GetJob(job.ID)
	if got.Status != "queued" {
		t.Fatalf("recovered job should be queued, got %s", got.Status)
	}
}
