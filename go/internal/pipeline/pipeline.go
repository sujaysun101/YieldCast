// Package pipeline is YieldCast's durable worker pipeline (stack spec
// 4.26): fetch, transcribe, summarise stages recorded in a SQLite job
// table, resumable after restart, with per-stage failures recorded on
// the job. Transcription and summarisation sit behind interfaces so the
// provider chosen at kickoff can be swapped without touching the worker.
package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"yieldcast/internal/store"
)

type Transcriber interface {
	Transcribe(ctx context.Context, audioURL string) (string, error)
}

type Summariser interface {
	Summarise(ctx context.Context, title, transcript string) (string, error)
}

// FixtureTranscriber is the local stand-in until a real speech-to-text
// provider is chosen. It is deliberately obvious about being a fixture:
// the transcript it returns says so, so fixture output can never be
// mistaken for a real transcription.
type FixtureTranscriber struct{}

func (FixtureTranscriber) Transcribe(_ context.Context, audioURL string) (string, error) {
	if audioURL == "" {
		return "", fmt.Errorf("episode has no audio URL")
	}
	return "Fixture transcript for " + audioURL + ". A real transcription provider is not wired yet.", nil
}

// ExtractiveSummariser is a deterministic local summariser: the first
// two sentences of the transcript. Honest about what it is; an LLM
// summariser can replace it behind this interface.
type ExtractiveSummariser struct{}

func (ExtractiveSummariser) Summarise(_ context.Context, title, transcript string) (string, error) {
	text := strings.TrimSpace(transcript)
	if text == "" {
		return "", fmt.Errorf("cannot summarise an empty transcript")
	}
	sentences := strings.Split(text, ". ")
	if len(sentences) > 2 {
		sentences = sentences[:2]
	}
	return strings.Join(sentences, ". "), nil
}

type Worker struct {
	Store       *store.Store
	Transcriber Transcriber
	Summariser  Summariser
	Log         *slog.Logger
}

// RunStage executes one pipeline stage for an episode and chains the
// next stage as a new job, so a crash between stages loses nothing.
func (w *Worker) RunStage(ctx context.Context, job store.Job) error {
	ep, err := w.Store.GetEpisode(job.EpisodeID)
	if err != nil {
		return fmt.Errorf("load episode: %w", err)
	}
	switch job.Stage {
	case "transcribe":
		transcript, err := w.Transcriber.Transcribe(ctx, ep.AudioURL)
		if err != nil {
			return err
		}
		if err := w.Store.SetTranscript(ep.ID, transcript); err != nil {
			return err
		}
		_, err = w.Store.EnqueueJob(ep.ID, "summarise")
		return err
	case "summarise":
		summary, err := w.Summariser.Summarise(ctx, ep.Title, ep.Transcript)
		if err != nil {
			return err
		}
		return w.Store.SetSummary(ep.ID, summary)
	default:
		return fmt.Errorf("unknown stage %q", job.Stage)
	}
}

// ProcessNext claims and runs one queued job. It returns false when the
// queue is empty. Failures are recorded on the job and returned, never
// swallowed.
func (w *Worker) ProcessNext(ctx context.Context) (bool, error) {
	job, ok, err := w.Store.ClaimNextJob()
	if err != nil {
		return false, err
	}
	if !ok {
		return false, nil
	}
	if err := w.RunStage(ctx, job); err != nil {
		_ = w.Store.FailJob(job.ID, err.Error())
		if w.Log != nil {
			w.Log.Error("job failed", "job_id", job.ID, "stage", job.Stage, "error", err)
		}
		return true, err
	}
	if err := w.Store.CompleteJob(job.ID); err != nil {
		return true, err
	}
	if w.Log != nil {
		w.Log.Info("job completed", "job_id", job.ID, "stage", job.Stage)
	}
	return true, nil
}

// Drain runs the queue to empty. Used by the CLI mode and tests.
func (w *Worker) Drain(ctx context.Context) error {
	for {
		ran, err := w.ProcessNext(ctx)
		if err != nil {
			return err
		}
		if !ran {
			return nil
		}
	}
}
