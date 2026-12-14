package incidents

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	setup   sync.Once
	server  *Server
	initErr error
)

// Handle is the Scaleway Serverless Functions entry point. Configuration
// comes from the environment; secrets are set as secret variables of the
// function, never in this repository.
func Handle(w http.ResponseWriter, r *http.Request) {
	setup.Do(func() { server, initErr = FromEnv(context.Background()) })
	if initErr != nil {
		log.Printf("setup: %v", initErr)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	server.ServeHTTP(w, r)
}

// FromEnv builds the server:
//   - DATABASE_URL (secret): PostgreSQL connection string.
//   - EXPORT_TOKEN (secret): bearer token for /export.csv and /delete.
//   - TEM_SECRET_KEY (secret), SCW_PROJECT_ID, NOTIFY_FROM, NOTIFY_TO: e-mail;
//     without TEM_SECRET_KEY notifications only go to the log.
//   - ALLOWED_ORIGINS: comma-separated sites allowed to post, default first.
//   - RATE_LIMIT, RATE_WINDOW: most answers accepted per window (20, 10m).
func FromEnv(ctx context.Context) (*Server, error) {
	store, err := NewPGStore(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	var notifier Notifier = LogNotifier{}
	if key := os.Getenv("TEM_SECRET_KEY"); key != "" {
		notifier = TEMNotifier{SecretKey: key, ProjectID: os.Getenv("SCW_PROJECT_ID"),
			From: env("NOTIFY_FROM", "survey@getruptura.dev"), To: env("NOTIFY_TO", "contact@getruptura.dev")}
	}
	limit, err := strconv.Atoi(env("RATE_LIMIT", "20"))
	if err != nil {
		return nil, err
	}
	window, err := time.ParseDuration(env("RATE_WINDOW", "10m"))
	if err != nil {
		return nil, err
	}
	return &Server{
		Store: store, Notifier: notifier,
		Origins:     strings.Split(env("ALLOWED_ORIGINS", "https://getruptura.dev"), ","),
		ExportToken: os.Getenv("EXPORT_TOKEN"),
		RateLimit:   limit, RateWindow: window, Now: time.Now,
	}, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
