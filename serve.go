package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"time"
)

// This Mac only: whoever reaches this port can run scrapers.
const address = "127.0.0.1:4173"

// Enough to judge a page, and light enough for a browser to show.
const maxShown = 200_000

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var running sync.WaitGroup // Shutdown does not wait for a container to be removed
	s := &http.Server{Addr: address, Handler: handler(ctx, &running, runTrial), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		s.Close()
	}()
	fmt.Printf("http://%s (Ctrl-C to stop)\n", address)
	err := s.ListenAndServe()
	stop()
	running.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

type runner func(ctx context.Context, tool, input, site string, step func(string)) (trial, error)

func handler(stopped context.Context, running *sync.WaitGroup, run runner) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		// Built on each visit, so a reload shows the latest results and design.
		tmpl, err := os.ReadFile(filepath.Join("web", "index.html"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data, err := loadPage()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data.Live = true
		out, err := fill(tmpl, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(out)
	})

	var one sync.Mutex // the VM has 4 GB, a browser takes up to 2
	mux.HandleFunc("POST /try", func(w http.ResponseWriter, r *http.Request) {
		// Any site open in the browser can post to this port. Browsers always
		// say where a post comes from, so only our own page gets through.
		if r.Host != address || r.Header.Get("Origin") != "http://"+address {
			http.Error(w, "only the page served here can run a scraper", http.StatusForbidden)
			return
		}
		var in struct{ Tool, Input, Site string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10_000)).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !one.TryLock() {
			http.Error(w, "a scraper is already running", http.StatusConflict)
			return
		}
		defer one.Unlock()
		running.Add(1)
		defer running.Done()
		// Stopping in the page closes the request, which stops the container.
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		defer context.AfterFunc(stopped, cancel)()

		// One JSON object per line: {"step":...} while it works, then {"trial":...} or {"error":...}.
		w.Header().Set("Content-Type", "application/x-ndjson")
		send := func(v any) {
			_ = json.NewEncoder(w).Encode(v)
			_ = http.NewResponseController(w).Flush()
		}
		t, err := run(ctx, in.Tool, in.Input, in.Site, func(s string) { send(map[string]string{"step": s}) })
		if err != nil {
			send(map[string]string{"error": err.Error()})
			return
		}
		if text := []rune(t.Text); len(text) > maxShown {
			t.Text = string(text[:maxShown]) + "\n\n[cut here, the full text is longer]"
		}
		send(map[string]any{"trial": t, "says": t.says()})
	})
	return mux
}
