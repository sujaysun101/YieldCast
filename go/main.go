// YieldCast: local-first podcast pipeline (stack spec 4.26).
// One Go binary, mode-switched: `serve` runs the HTTP UI plus the
// worker loop; `drain` processes the queue once and exits.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"yieldcast/internal/pipeline"
	"yieldcast/internal/store"
	"yieldcast/internal/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dbPath := os.Getenv("YIELDCAST_DB")
	if dbPath == "" {
		dbPath = "./yieldcast.db"
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Error("open store", "error", err)
		os.Exit(1)
	}
	if n, err := st.RecoverRunningJobs(); err != nil {
		log.Error("recover jobs", "error", err)
		os.Exit(1)
	} else if n > 0 {
		log.Info("recovered interrupted jobs", "count", n)
	}
	worker := &pipeline.Worker{
		Store:       st,
		Transcriber: pipeline.FixtureTranscriber{},
		Summariser:  pipeline.ExtractiveSummariser{},
		Log:         log,
	}
	mode := "serve"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "drain":
		if err := worker.Drain(context.Background()); err != nil {
			log.Error("drain", "error", err)
			os.Exit(1)
		}
	case "serve":
		go func() {
			for {
				ran, err := worker.ProcessNext(context.Background())
				if err != nil {
					log.Error("worker", "error", err)
				}
				if !ran {
					time.Sleep(2 * time.Second)
				}
			}
		}()
		addr := os.Getenv("YIELDCAST_ADDR")
		if addr == "" {
			addr = ":8080"
		}
		srv := &web.Server{Store: st, Log: log}
		log.Info("serving", "addr", addr, "db", dbPath)
		if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode %q (want serve or drain)\n", mode)
		os.Exit(2)
	}
}
