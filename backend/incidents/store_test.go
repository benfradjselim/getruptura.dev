package incidents

import (
	"context"
	"os"
	"sync"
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

	since := time.Now().Add(-time.Minute)
	first, ok, err := store.InsertUnderLimit(ctx, r, since, 2)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, ok, err := store.InsertUnderLimit(ctx, withEmail, since, 2); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, ok, err := store.InsertUnderLimit(ctx, r, since, 2); err != nil || ok {
		t.Fatalf("third answer over a limit of 2: accepted %v, %v", ok, err)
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

// TestPGStoreLimitUnderConcurrency sends more answers at once than the limit
// allows: exactly the limit must be stored.
func TestPGStoreLimitUnderConcurrency(t *testing.T) {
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
	r, _ := Parse(validForm())
	since := time.Now().Add(-time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 15; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := store.InsertUnderLimit(ctx, r, since, 5); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	all, err := store.All(ctx)
	if err != nil || len(all) != 5 {
		t.Errorf("stored %d answers with a limit of 5, %v", len(all), err)
	}
}
