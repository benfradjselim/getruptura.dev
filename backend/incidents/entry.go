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

// setupTimeout bounds the database connection at start-up, which can be slow
// while a serverless database wakes up.
const setupTimeout = 15 * time.Second

var (
	setupMu sync.Mutex
	server  *Server
)

// current returns the server, building it on first use. A failed setup is
// not kept: the next request tries again.
func current(ctx context.Context) (*Server, error) {
	setupMu.Lock()
	defer setupMu.Unlock()
	if server != nil {
		return server, nil
	}
	ctx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	s, err := FromEnv(ctx)
	if err != nil {
		return nil, err
	}
	server = s
	return server, nil
}

// Handle is the Scaleway Serverless Functions entry point. Configuration
// comes from the environment; secrets are set as secret variables of the
// function, never in this repository.
func Handle(w http.ResponseWriter, r *http.Request) {
	s, err := current(r.Context())
	if err != nil {
		log.Printf("setup: %v", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	s.ServeHTTP(w, r)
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
