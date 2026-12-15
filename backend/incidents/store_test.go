package incidents

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	store, err := OpenSQLite(context.Background(), filepath.Join(t.TempDir(), "responses.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestSQLiteStore(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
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
	if _, ok, _ := store.InsertUnderLimit(ctx, r, time.Now().Add(time.Minute), 2); !ok {
		t.Error("answers older than the window still counted")
	}

	all, err := store.All(ctx)
	if err != nil || len(all) != 3 || all[0].Ref != "linkedin" || len(all[0].Platforms) != 2 || all[1].Email != "Me@Example.org" || !all[1].WantsResults {
		t.Fatalf("all %+v, %v", all, err)
	}
	if time.Since(all[0].CreatedAt) > time.Minute {
		t.Errorf("created_at %v", all[0].CreatedAt)
	}
	deleted, err := store.Delete(ctx, []int64{first}, "me@example.org")
	if err != nil || deleted != 2 {
		t.Fatalf("deleted %d, %v", deleted, err)
	}
	if n, _ := store.Delete(ctx, nil, ""); n != 0 {
		t.Errorf("empty delete removed %d", n)
	}
}

func TestSQLiteLimitUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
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

func TestSQLiteBackup(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
	r, _ := Parse(validForm())
	if _, _, err := store.InsertUnderLimit(ctx, r, time.Now(), 10); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "copy.db")

	if err := store.Backup(ctx, path); err != nil {
		t.Fatal(err)
	}

	copied, err := OpenSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if all, err := copied.All(ctx); err != nil || len(all) != 1 {
		t.Errorf("backup holds %d answers, %v", len(all), err)
	}
}
