# YieldCast Go pipeline (in go/)

First slice of the YieldCast rewrite to the stack assigned in the Dec 18, 2026 stack audit (section 4.26): one Go binary with a durable worker pipeline and a small HTMX operator page, replacing the TypeScript full-stack app for the podcast processing core. The Next.js app stays in place until the new core covers the flow end to end. The Neon Postgres project recorded for the old app is retired by the audit spec: SQLite is the store now, and that replacement is deliberate.

## What this slice does

Feeds and episodes live in SQLite. Processing an episode runs a durable job pipeline: a transcribe job writes the transcript and chains a summarise job, which writes the summary. Jobs sit in a SQLite table with explicit states, so a crash or restart loses nothing: jobs left mid-flight are recovered to the queue on startup, a failed stage is recorded on the job with its error, and a retry is a deliberate requeue, not a silent loop.

Transcription and summarisation sit behind interfaces. The transcriber in this slice is a fixture that says so in its own output, so fixture text can never be mistaken for a real transcription. The summariser is a small deterministic extractive one. A real provider drops in behind the same interfaces when it is chosen.

## Run it

```
cd go
go build -o yieldcast .
YIELDCAST_DB=./yieldcast.db ./yieldcast serve
```

Open http://localhost:8080 for the operator page. `./yieldcast drain` processes the queue once and exits.

## Tests

```
cd go
go test ./...
```

Tests cover the full pipeline to a stored summary, failure recording and the requeue retry path, interrupted-job recovery, RSS import with idempotent re-import, and the standard error format on the JSON API.

## Honest limits of this slice

- No real transcription or AI summarisation yet; the fixture transcriber and extractive summariser are labelled stand-ins behind the real interfaces.
- Feed fetching over HTTP is not in this slice; import parses an RSS document, and the fetch stage joins the pipeline next.
- Single-operator local tool, matching the v1 spec. No accounts, no multi-tenancy.
