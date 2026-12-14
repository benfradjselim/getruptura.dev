package incidents

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestPGStore runs against a real PostgreSQL when TEST_DATABASE_URL is set.
func TestPGStore(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	store, err := NewPGStore(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.pool.Exec(ctx, `TRUNCATE incident_responses`); err != nil {
		t.Fatal(err)
	}
	r, errs := Parse(validForm())
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	withEmail := r
	withEmail.WantsResults, withEmail.Email = true, "Me@Example.org"

	first, err := store.Insert(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(ctx, withEmail); err != nil {
		t.Fatal(err)
	}

	n, err := store.CountSince(ctx, time.Now().Add(-time.Minute))
	if err != nil || n != 2 {
		t.Fatalf("count %d, %v", n, err)
	}
	all, err := store.All(ctx)
	if err != nil || len(all) != 2 || all[0].Ref != "linkedin" || len(all[0].Platforms) != 2 || all[1].Email != "Me@Example.org" {
		t.Fatalf("all %+v, %v", all, err)
	}
	deleted, err := store.Delete(ctx, []int64{first}, "me@example.org")
	if err != nil || deleted != 2 {
		t.Fatalf("deleted %d, %v", deleted, err)
	}
}
