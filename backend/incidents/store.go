package incidents

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Stored is a response with the id and time the store gave it.
type Stored struct {
	ID        int64
	CreatedAt time.Time
	Response
}

// Store keeps the responses.
type Store interface {
	// InsertUnderLimit stores r unless limit answers or more arrived since
	// that time; the count and the insert are atomic.
	InsertUnderLimit(ctx context.Context, r Response, since time.Time, limit int) (id int64, accepted bool, err error)
	All(ctx context.Context) ([]Stored, error)
	// Delete removes the responses with these ids or this e-mail and returns
	// how many went.
	Delete(ctx context.Context, ids []int64, email string) (int64, error)
}

const schema = `CREATE TABLE IF NOT EXISTS incident_responses (
	id bigserial PRIMARY KEY,
	created_at timestamptz NOT NULL DEFAULT now(),
	lang text NOT NULL, ref text NOT NULL, sector text NOT NULL, country text NOT NULL,
	platforms text NOT NULL, clusters text NOT NULL, incident text NOT NULL, scope text NOT NULL,
	discovered text NOT NULL, detect_delay text NOT NULL, resolve_delay text NOT NULL,
	resolution text NOT NULL, warning_signs text NOT NULL, warning_detail text NOT NULL,
	helped text NOT NULL, wants_results boolean NOT NULL, wants_call boolean NOT NULL, email text NOT NULL)`

const columns = `lang, ref, sector, country, platforms, clusters, incident, scope, discovered,
	detect_delay, resolve_delay, resolution, warning_signs, warning_detail, helped, wants_results, wants_call, email`

// PGStore keeps the responses in PostgreSQL.
type PGStore struct{ pool *pgxpool.Pool }

// NewPGStore connects and creates the table if it is missing.
func NewPGStore(ctx context.Context, url string) (*PGStore, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}
	return &PGStore{pool: pool}, nil
}

// rateLockKey serialises the count and the insert of concurrent answers.
const rateLockKey = 7406150001

func (s *PGStore) InsertUnderLimit(ctx context.Context, r Response, since time.Time, limit int) (int64, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, rateLockKey); err != nil {
		return 0, false, fmt.Errorf("lock: %w", err)
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM incident_responses WHERE created_at >= $1`, since).Scan(&n); err != nil {
		return 0, false, fmt.Errorf("count: %w", err)
	}
	if n >= limit {
		return 0, false, nil
	}
	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO incident_responses (`+columns+`)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18) RETURNING id`,
		r.Lang, r.Ref, r.Sector, r.Country, strings.Join(r.Platforms, ","), r.Clusters, r.Incident, r.Scope, r.Discovered,
		r.DetectDelay, r.ResolveDelay, r.Resolution, r.WarningSigns, r.WarningDetail, r.Helped, r.WantsResults, r.WantsCall, r.Email,
	).Scan(&id)
	if err != nil {
		return 0, false, fmt.Errorf("insert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, false, fmt.Errorf("commit: %w", err)
	}
	return id, true, nil
}

func (s *PGStore) All(ctx context.Context) ([]Stored, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, created_at, `+columns+` FROM incident_responses ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("select: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Stored, error) {
		var st Stored
		var platforms string
		err := row.Scan(&st.ID, &st.CreatedAt, &st.Lang, &st.Ref, &st.Sector, &st.Country, &platforms, &st.Clusters,
			&st.Incident, &st.Scope, &st.Discovered, &st.DetectDelay, &st.ResolveDelay, &st.Resolution,
			&st.WarningSigns, &st.WarningDetail, &st.Helped, &st.WantsResults, &st.WantsCall, &st.Email)
		if platforms != "" {
			st.Platforms = strings.Split(platforms, ",")
		}
		return st, err
	})
}

func (s *PGStore) Delete(ctx context.Context, ids []int64, email string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM incident_responses WHERE id = ANY($1) OR ($2 <> '' AND lower(email) = lower($2))`, ids, email)
	if err != nil {
		return 0, fmt.Errorf("delete: %w", err)
	}
	return tag.RowsAffected(), nil
}
