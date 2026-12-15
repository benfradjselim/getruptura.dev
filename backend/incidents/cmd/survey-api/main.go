// Command survey-api serves the incident survey endpoints behind Caddy.
//
//	survey-api                  serve on LISTEN_ADDR (default 127.0.0.1:8081)
//	survey-api -backup DIR      write a dated copy of the database to DIR and exit
//	survey-api -purge-email ADDR -backup DIR
//	                            delete every answer with this e-mail from the
//	                            database and from each copy in DIR (RGPD request)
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
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/benfradjselim/getruptura.dev/backend/incidents"
)

const keepBackups = 30

func main() {
	backupDir := flag.String("backup", "", "write a dated copy of the database to this directory and exit")
	purgeEmail := flag.String("purge-email", "", "delete the answers of this e-mail from the database and the copies in -backup, then exit")
	flag.Parse()
	cfg, err := incidents.ConfigFrom(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	store, err := incidents.OpenSQLite(ctx, cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	if *purgeEmail != "" {
		if err := purge(ctx, store, *purgeEmail, *backupDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *backupDir != "" {
		if err := backup(ctx, store, *backupDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := serve(ctx, cfg, store); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, cfg incidents.Config, store *incidents.SQLiteStore) error {
	handler := &incidents.Server{Store: store, Notifier: cfg.Notifier(), Origins: cfg.Origins, ExportToken: cfg.ExportToken,
		RateLimit: cfg.RateLimit, RateWindow: cfg.RateWindow, Now: time.Now}
	srv := &http.Server{Addr: cfg.Listen, Handler: handler, ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("listening on %s, database %s, notifications %T", cfg.Listen, cfg.DBPath, handler.Notifier)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// backup writes responses-YYYYMMDD-HHMMSS.db and keeps the newest copies.
func backup(ctx context.Context, store *incidents.SQLiteStore, dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("backup dir: %w", err)
	}
	path := filepath.Join(dir, "responses-"+time.Now().UTC().Format("20060102-150405")+".db")
	if err := store.Backup(ctx, path); err != nil {
		return err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("backup mode: %w", err)
	}
	old, err := filepath.Glob(filepath.Join(dir, "responses-*.db"))
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}
	sort.Strings(old)
	for len(old) > keepBackups {
		if err := os.Remove(old[0]); err != nil {
			return fmt.Errorf("prune backup: %w", err)
		}
		old = old[1:]
	}
	log.Printf("backup written to %s", path)
	return nil
}

// purge deletes one person's answers from the live database and from every
// local copy, so a deletion request does not survive in the nightly backups.
func purge(ctx context.Context, store *incidents.SQLiteStore, email, dir string) error {
	n, err := store.Delete(ctx, nil, email)
	if err != nil {
		return err
	}
	log.Printf("database: %d answers deleted", n)
	if dir == "" {
		return nil
	}
	copies, err := filepath.Glob(filepath.Join(dir, "responses-*.db"))
	if err != nil {
		return fmt.Errorf("list backups: %w", err)
	}
	for _, path := range copies {
		if err := purgeCopy(ctx, path, email); err != nil {
			return err
		}
	}
	return nil
}

func purgeCopy(ctx context.Context, path, email string) error {
	copyStore, err := incidents.OpenSQLite(ctx, path)
	if err != nil {
		return err
	}
	defer copyStore.Close()
	n, err := copyStore.Delete(ctx, nil, email)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if n > 0 {
		log.Printf("%s: %d answers deleted", filepath.Base(path), n)
	}
	return nil
}
