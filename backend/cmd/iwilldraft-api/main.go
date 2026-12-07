package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"iwilldraft/backend/internal/api"
	"iwilldraft/backend/internal/griddata"
)

func main() {
	defaultYearVal := 2026
	if raw := strings.TrimSpace(os.Getenv("DEFAULT_YEAR")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			defaultYearVal = parsed
		}
	}
	defaultPrefixVal := strings.TrimSpace(os.Getenv("DEFAULT_EVENT_PREFIX"))
	if defaultPrefixVal == "" {
		defaultPrefixVal = "LCS - Split"
	}
	defaultPortVal := strings.TrimSpace(os.Getenv("PORT"))
	if defaultPortVal == "" {
		defaultPortVal = "8080"
	}

	dataDir := flag.String("data", os.Getenv("STL_DATA_DIR"), "local GRID starter data root (defaults to STL_DATA_DIR)")
	port := flag.String("port", defaultPortVal, "HTTP listen port")
	eventPrefix := flag.String("event-prefix", defaultPrefixVal, "default ordered-draft cohort event prefix")
	year := flag.Int("year", defaultYearVal, "default ordered-draft cohort year")
	flag.Parse()

	if strings.TrimSpace(*dataDir) == "" {
		log.Fatal("STL_DATA_DIR or -data must point to a local GRID starter directory")
	}

	start := time.Now()
	idx, err := griddata.LoadIndex(*dataDir)
	if err != nil {
		log.Fatalf("load GRID index from %s: %v", *dataDir, err)
	}

	apiKey := strings.TrimSpace(os.Getenv("GRID_API_KEY"))
	srv, err := api.NewServer(api.Config{
		Index:              idx,
		APIKey:             apiKey,
		DefaultEventPrefix: *eventPrefix,
		DefaultYear:        *year,
	})
	if err != nil {
		log.Fatalf("init API server: %v", err)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv.WarmDefaultCohort(rootCtx)

	host := strings.TrimSpace(os.Getenv("HOST"))
	if host == "" {
		host = "127.0.0.1"
	}
	addr := fmt.Sprintf("%s:%s", host, strings.TrimSpace(*port))

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf(
		"iwilldraft-api listening on http://%s (indexed %d series, %d teams, %d champions in %s; liveApiConfigured=%t; warming %q %d)",
		addr,
		len(idx.Series),
		len(idx.Teams),
		len(idx.Champions),
		time.Since(start).Round(time.Millisecond),
		apiKey != "",
		*eventPrefix,
		*year,
	)

	go func() {
		<-rootCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}()

	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("HTTP server error: %v", err)
	}
}
