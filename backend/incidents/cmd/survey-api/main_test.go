package main

import (
	"context"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/benfradjselim/getruptura.dev/backend/incidents"
)

func answer(t *testing.T, email string) incidents.Response {
	t.Helper()
	r, errs := incidents.Parse(url.Values{"lang": {"en"}, "sector": {"bank"}, "country": {"FR"}, "platform": {"openshift"},
		"clusters": {"1-5"}, "incident": {"x"}, "scope": {"pod"}, "discovered": {"customer"}, "detect_delay": {"lt5m"},
		"resolve_delay": {"lt30m"}, "wants_results": {"on"}, "email": {email}})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return r
}

func TestBackupAndPurge(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := incidents.OpenSQLite(ctx, filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, email := range []string{"gone@example.org", "stays@example.org"} {
		if _, _, err := store.InsertUnderLimit(ctx, answer(t, email), time.Now(), 10); err != nil {
			t.Fatal(err)
		}
	}
	backups := filepath.Join(dir, "backups")
	if err := backup(ctx, store, backups); err != nil {
		t.Fatal(err)
	}

	if err := purge(ctx, store, "Gone@Example.org", backups); err != nil {
		t.Fatal(err)
	}

	live, _ := store.All(ctx)
	copies, _ := filepath.Glob(filepath.Join(backups, "responses-*.db"))
	if len(live) != 1 || live[0].Email != "stays@example.org" || len(copies) != 1 {
		t.Fatalf("live %d answers, %d copies", len(live), len(copies))
	}
	copyStore, err := incidents.OpenSQLite(ctx, copies[0])
	if err != nil {
		t.Fatal(err)
	}
	defer copyStore.Close()
	if left, _ := copyStore.All(ctx); len(left) != 1 || left[0].Email != "stays@example.org" {
		t.Errorf("backup still holds %d answers", len(left))
	}
}
