package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"skillpath/internal/agent"
	"skillpath/internal/catalog"
	"skillpath/internal/envfile"
	"skillpath/internal/graph"
	"skillpath/internal/profile"
	"skillpath/internal/web"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := envfile.Load(".env"); err != nil {
		logger.Error("env file", "err", err)
		os.Exit(1)
	}
	skills, err := graph.Load(getenv("SKILLS_FILE", "skills.json"))
	if err != nil {
		logger.Error("load skills", "err", err)
		os.Exit(1)
	}
	if err := catalog.Validate(skills); err != nil {
		logger.Error("goal catalog", "err", err)
		os.Exit(1)
	}
	store := profile.NewStore(getenv("DATA_FILE", filepath.Join("data", "profile.json")))
	srv, err := web.New(logger, skills, store, agent.FromEnv())
	if err != nil {
		logger.Error("setup failed", "err", err)
		os.Exit(1)
	}

	addr := getenv("ADDR", ":8080")
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info("listening", "addr", addr)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
